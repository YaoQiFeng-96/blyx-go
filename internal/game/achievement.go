package game

import (
	"context"
	"fmt"
	"log/slog"
	"sort"

	"google.golang.org/protobuf/proto"

	pb "github.com/YaoQiFeng-96/blyx-go/gen/pb"
	"github.com/YaoQiFeng-96/blyx-go/internal/bizerr"
	"github.com/YaoQiFeng-96/blyx-go/internal/design"
	"github.com/YaoQiFeng-96/blyx-go/internal/store"
)

// GameCauseAchievementTask / GameCauseAchievementPoint are defined in
// gamecause.go (3700001 / 3700002).

// achievementTaskView maps an AchievementTask config onto the task processor
// config view (Java AchievementTaskConfig implements ITaskConfig:
// identity=taskType, needConditions=taskParams, targetNum=taskTargetNum).
func achievementTaskView(cfg *design.AchievementTaskRow) taskConfigView {
	return taskConfigView{TaskType: cfg.TaskType, TaskParams: cfg.TaskParams, TaskTargetNum: cfg.TaskTargetNum}
}

// ---------- entity access (AchievementService) ----------

// checkAchievementTask ports AchievementService.checkTask: add a fresh Task for
// every AchievementTask config that is neither claimed (overTasks) nor already
// in taskMap. It reports whether anything was added.
func (s *Service) checkAchievementTask(tasks map[int32]*taskData, over []int32) bool {
	all := s.tables.AchievementTask.All()
	if len(all) == len(tasks)+len(over) {
		return false
	}
	for _, cfg := range all {
		if containsInt32(over, cfg.ID) {
			continue
		}
		if _, ok := tasks[cfg.ID]; ok {
			continue
		}
		tasks[cfg.ID] = &taskData{ID: cfg.ID}
	}
	return true
}

// getAchievementEntity ports AchievementService.getEntity (OneToOneService):
// createWhenNull builds an entity with every AchievementTask config as a fresh
// task and inserts it; onGet runs checkTask and persists when new configs were
// added. Returns the row, the task map and the claimed task id list.
func (s *Service) getAchievementEntity(ctx context.Context, pid int64) (*store.Achievement, map[int32]*taskData, []int32, error) {
	row, err := s.achievements.Get(ctx, pid)
	if err != nil {
		return nil, nil, nil, err
	}
	if row == nil {
		tasks := map[int32]*taskData{}
		s.checkAchievementTask(tasks, nil)
		row = &store.Achievement{
			Pid:           pid,
			TaskMapJSON:   encodeJSON(tasks, "{}"),
			OverTasksJSON: "[]",
		}
		if err := s.achievements.Insert(ctx, row); err != nil {
			if !store.IsDuplicateKey(err) {
				return nil, nil, nil, err
			}
			if row, err = s.achievements.Get(ctx, pid); err != nil {
				return nil, nil, nil, err
			}
			if row == nil {
				return nil, nil, nil, fmt.Errorf("achievement row missing after duplicate insert")
			}
		}
	}
	tasks := parseTaskMap(row.TaskMapJSON)
	over := parseInt32List(jsonOr(row.OverTasksJSON, "[]"))
	if over == nil {
		over = []int32{}
	}
	if s.checkAchievementTask(tasks, over) {
		row.TaskMapJSON = encodeJSON(tasks, "{}")
		if err := s.achievements.Update(ctx, row); err != nil {
			return nil, nil, nil, err
		}
	}
	return row, tasks, over, nil
}

// ---------- AchievementTaskSystem (task system 7) ----------

// applyAchievementTaskChanges ports AchievementTaskSystem.listen
// (AbstractTaskSystem.listen): every unfinished task in the achievement task
// map whose config identity matches an event change is fed to the shared task
// processors; when anything changed AchievementTaskSystem.onChangeTask only
// updates the row (unlike PlayerTaskSystem it pushes no
// PlayerTaskChangeMessage).
func (s *Service) applyAchievementTaskChanges(ctx context.Context, pid int64, changes []taskChange) {
	if len(changes) == 0 {
		return
	}
	row, tasks, _, err := s.getAchievementEntity(ctx, pid)
	if err != nil {
		slog.Error("load achievement for task event failed", "playerID", pid, "err", err)
		return
	}
	ids := make([]int32, 0, len(tasks))
	for id := range tasks {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	type wrapper struct {
		task *taskData
		cfg  taskConfigView
	}
	byType := map[string][]wrapper{}
	for _, id := range ids {
		t := tasks[id]
		if t == nil || t.Status == taskDone || t.Status == taskEmpty {
			continue
		}
		cfg := s.tables.AchievementTask.Get(t.ID)
		if cfg == nil {
			slog.Error("achievement task config not found", "playerID", pid, "taskID", t.ID)
			continue
		}
		for _, ch := range changes {
			if cfg.TaskType == ch.Type {
				byType[ch.Type] = append(byType[ch.Type], wrapper{task: t, cfg: achievementTaskView(cfg)})
				break
			}
		}
	}
	changed := false
	for _, ch := range changes {
		for _, w := range byType[ch.Type] {
			if s.taskProcessorHandle(ctx, pid, w.task, ch, w.cfg) {
				changed = true
			}
		}
	}
	if !changed {
		return
	}
	row.TaskMapJSON = encodeJSON(tasks, "{}")
	if err := s.achievements.Update(ctx, row); err != nil {
		slog.Error("save achievement task changes failed", "playerID", pid, "err", err)
	}
}

// ---------- AchievementPointStorer (ItemType kind 13, thing id 103) ----------

// achievementPointStorer ports AchievementPointStorer (ItemType.
// ACHIEVEMENT_POINT, thing id 103): getCount returns achievement.point; doAdd
// adds the sum of the reward nums to achievement.point and updates the row.
// Like dayPointStorer/weekPointStorer the NumberThingStorer audit log
// (x1_4_log.achievement_point_log_YYYYMM) is not written yet.
type achievementPointStorer struct{}

func (achievementPointStorer) kind() int32     { return design.ItemKindAchievementPoint }
func (achievementPointStorer) lackCode() int32 { return bizerr.RequestFailed }
func (achievementPointStorer) getCount(ctx context.Context, s *Service, pid int64, _ int32) (int64, error) {
	row, _, _, err := s.getAchievementEntity(ctx, pid)
	if err != nil || row == nil {
		return 0, err
	}
	return row.Point, nil
}
func (achievementPointStorer) doAdd(ctx context.Context, s *Service, pid int64, items []design.Item, _ int32, _ string) ([]thingDetail, error) {
	var total int64
	for _, it := range items {
		total += it.Num
	}
	row, _, _, err := s.getAchievementEntity(ctx, pid)
	if err != nil {
		return nil, err
	}
	row.Point += total
	if err := s.achievements.Update(ctx, row); err != nil {
		return nil, err
	}
	return detailsFromItems(items), nil
}
func (achievementPointStorer) doCost(_ context.Context, _ *Service, _ int64, _ []design.Item) ([]thingDetail, error) {
	// Java: throw new UnsupportedOperationException("不应该被调用的函数")
	return nil, fmt.Errorf("achievement point can't be costed")
}

// ---------- AchievementHandler ----------

// PushAchievement ports AchievementHandler.pushInfo (DETAIL priority):
// AchievementInfoResponse(3700001). tasks holds one PbTask per taskType (the
// first config of the type's collector present in taskMap), over_tasks the
// claimed task ids.
func (s *Service) PushAchievement(ctx context.Context, playerID int64) (proto.Message, error) {
	row, tasks, over, err := s.getAchievementEntity(ctx, playerID)
	if err != nil {
		return nil, err
	}
	resp := &pb.AchievementInfoResponse{
		Point:         row.Point,
		PointRewardId: row.PointRewardID,
		OverTasks:     over,
	}
	for _, typ := range s.tables.AchievementTask.TaskTypes() {
		for _, cfg := range s.tables.AchievementTask.Collector(typ) {
			if t, ok := tasks[cfg.ID]; ok {
				resp.Tasks = append(resp.Tasks, buildPbTask(*t))
				break
			}
		}
	}
	return resp, nil
}

// AchievementTaskReward ports AchievementHandler.taskReward (3700002): claim a
// DONE achievement task; the task is marked received (status EMPTY), removed
// from task_map and added to over_tasks; the response carries the next task
// (the config whose preTask is the claimed id, when still in task_map).
func (s *Service) AchievementTaskReward(ctx context.Context, pid int64, taskID int32) (*pb.AchievementTaskRewardResponse, error) {
	row, tasks, over, err := s.getAchievementEntity(ctx, pid)
	if err != nil {
		return nil, err
	}
	if containsInt32(over, taskID) {
		return nil, bizerr.New(bizerr.AchievementTaskRewardTook)
	}
	task := tasks[taskID]
	if task == nil {
		return nil, bizerr.New(bizerr.AchievementTaskRewardTook)
	}
	if task.Status != taskDone {
		return nil, bizerr.New(bizerr.AchievementTaskUnDone)
	}
	cfg := s.tables.AchievementTask.Get(task.ID)
	if cfg == nil {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	task.Status = taskEmpty
	delete(tasks, task.ID)
	over = append(over, task.ID)
	row.TaskMapJSON = encodeJSON(tasks, "{}")
	row.OverTasksJSON = encodeJSON(over, "[]")
	if err := s.achievements.Update(ctx, row); err != nil {
		return nil, err
	}
	var nextTask *pb.PbTask
	if nextCfg := s.tables.AchievementTask.FindByPreTask(task.ID); nextCfg != nil {
		if nt, ok := tasks[nextCfg.ID]; ok && nt != nil {
			t := buildPbTask(*nt)
			nextTask = t
		}
	}
	if _, err := s.ThingAddCause(ctx, pid, cfg.Rewards, NoticeNormal, GameCauseAchievementTask, ""); err != nil {
		return nil, err
	}
	return &pb.AchievementTaskRewardResponse{TaskId: task.ID, NextTask: nextTask}, nil
}

// AchievementPointReward ports AchievementHandler.pointReward (3700003): claim
// the next AchievementPoints reward (id = point_reward_id + 1) when
// achievement.point >= needPoint.
func (s *Service) AchievementPointReward(ctx context.Context, pid int64) (*pb.AchievementPointRewardResponse, error) {
	row, _, _, err := s.getAchievementEntity(ctx, pid)
	if err != nil {
		return nil, err
	}
	cfg := s.tables.AchievementPoints.Get(row.PointRewardID + 1)
	if cfg == nil {
		return nil, bizerr.New(bizerr.AchievementPointNoMore)
	}
	if row.Point < int64(cfg.NeedPoint) {
		return nil, bizerr.New(bizerr.AchievementPointLack)
	}
	row.PointRewardID++
	if err := s.achievements.Update(ctx, row); err != nil {
		return nil, err
	}
	if _, err := s.ThingAddCause(ctx, pid, cfg.Rewards, NoticeNormal, GameCauseAchievementPoint, ""); err != nil {
		return nil, err
	}
	return &pb.AchievementPointRewardResponse{PointRewardId: row.PointRewardID}, nil
}
