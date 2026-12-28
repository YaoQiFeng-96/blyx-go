package game

import (
	"context"
	"log/slog"
	"sort"
	"strconv"
	"time"

	"google.golang.org/protobuf/proto"

	pb "github.com/YaoQiFeng-96/blyx-go/gen/pb"
	"github.com/YaoQiFeng-96/blyx-go/internal/bizerr"
	"github.com/YaoQiFeng-96/blyx-go/internal/design"
	"github.com/YaoQiFeng-96/blyx-go/internal/store"
)

// ---------- p1007 QiRiMuBiao (七日目标) ----------

func encodeQiRiMuBiaoTasks(m map[int32]*taskData) string {
	if m == nil {
		m = map[int32]*taskData{}
	}
	return encodeJSON(m, "{}")
}

func sortedQiRiMuBiaoTasks(m map[int32]*taskData) []taskData {
	ids := make([]int32, 0, len(m))
	for id, t := range m {
		if t != nil {
			ids = append(ids, id)
		}
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	out := make([]taskData, 0, len(ids))
	for _, id := range ids {
		out = append(out, *m[id])
	}
	return out
}

func qiRiMuBiaoTaskView(cfg *design.QiRiMuBiaoTaskRow) taskConfigView {
	params := make([]int64, 0, len(cfg.TaskParams))
	for _, p := range cfg.TaskParams {
		params = append(params, int64(p))
	}
	return taskConfigView{TaskType: cfg.TaskType, TaskParams: params, TaskTargetNum: cfg.TaskTargetNum}
}

// getQiRiMuBiaoEntity ports QiRiMuBiaoService.getEntity
// (PlayerOneToOneResetableService): createWhenNull day=1, opened=false,
// task_map all QiRiMuBiaoTask configs, end_time=now+qrmb_last_days; then
// daily reset (day++ when opened) and doSpecialReset (fill missing configs).
func (s *Service) getQiRiMuBiaoEntity(ctx context.Context, pid int64) (*store.QiRiMuBiaoEntity, error) {
	row, err := s.qiRiMuBiao.Get(ctx, pid)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	if row == nil {
		tasks := map[int32]*taskData{}
		for _, cfg := range s.tables.QiRiMuBiaoTask.All() {
			tasks[cfg.ID] = &taskData{ID: cfg.ID}
		}
		days := s.tables.BattleConst.Int("qrmb_last_days")
		row = &store.QiRiMuBiaoEntity{
			Pid:              pid,
			Opened:           false,
			Day:              1,
			DailyTime:        now,
			TasksJSON:        encodeQiRiMuBiaoTasks(tasks),
			EndTime:          now.AddDate(0, 0, int(days)),
			StageRewardsJSON: "[]",
		}
		if err := s.qiRiMuBiao.Insert(ctx, row); err != nil {
			if !store.IsDuplicateKey(err) {
				return nil, err
			}
			row, err = s.qiRiMuBiao.Get(ctx, pid)
			if err != nil {
				return nil, err
			}
			if row == nil {
				return nil, bizerr.New(bizerr.RequestFailed)
			}
		}
	}
	needUpdate := false
	resetNow := time.Now()
	if resetNow.After(row.DailyTime) {
		row.DailyTime = nextDayOTime(resetNow)
		if row.Opened {
			row.Day++
		}
		needUpdate = true
	}
	if s.qiRiMuBiaoSpecialReset(row) {
		needUpdate = true
	}
	if needUpdate {
		if err := s.qiRiMuBiao.Update(ctx, row); err != nil {
			return nil, err
		}
	}
	return row, nil
}

// qiRiMuBiaoSpecialReset ports doSpecialReset: when the map size equals the
// config count returns false, otherwise adds missing config tasks and returns
// true.
func (s *Service) qiRiMuBiaoSpecialReset(row *store.QiRiMuBiaoEntity) bool {
	tasks := parseTaskMap(jsonOr(row.TasksJSON, "{}"))
	all := s.tables.QiRiMuBiaoTask.All()
	if len(tasks) == len(all) {
		return false
	}
	changed := false
	for _, cfg := range all {
		if tasks[cfg.ID] != nil {
			continue
		}
		tasks[cfg.ID] = &taskData{ID: cfg.ID}
		changed = true
	}
	if changed {
		row.TasksJSON = encodeQiRiMuBiaoTasks(tasks)
	}
	return changed
}

func qiRiMuBiaoStageRewards(row *store.QiRiMuBiaoEntity) []int32 {
	ids := parseInt32List(jsonOr(row.StageRewardsJSON, "[]"))
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids
}

// qiRiMuBiaoInfoMessage builds the QiRiMuBiaoInfoResponse pushed on DETAIL.
func (s *Service) qiRiMuBiaoInfoMessage(ctx context.Context, pid int64) (*pb.QiRiMuBiaoInfoResponse, error) {
	row, err := s.getQiRiMuBiaoEntity(ctx, pid)
	if err != nil {
		return nil, err
	}
	resp := &pb.QiRiMuBiaoInfoResponse{
		Day:          row.Day,
		EndTime:      row.EndTime.UnixMilli(),
		StageRewards: qiRiMuBiaoStageRewards(row),
	}
	tasks := parseTaskMap(jsonOr(row.TasksJSON, "{}"))
	for _, t := range sortedQiRiMuBiaoTasks(tasks) {
		resp.Tasks = append(resp.Tasks, buildPbTask(t))
	}
	return resp, nil
}

// PushQiRiMuBiao ports QiRiMuBiaoHandler.pushInfo (DETAIL push 2100701).
func (s *Service) PushQiRiMuBiao(ctx context.Context, playerID int64) (proto.Message, error) {
	return s.qiRiMuBiaoInfoMessage(ctx, playerID)
}

// QRMBTakeTaskReward ports QiRiMuBiaoHandler.taskReward (2100702).
func (s *Service) QRMBTakeTaskReward(ctx context.Context, pid int64, taskID int32) (*pb.QRMBTakeTaskRewardResponse, error) {
	row, err := s.getQiRiMuBiaoEntity(ctx, pid)
	if err != nil {
		return nil, err
	}
	tasks := parseTaskMap(jsonOr(row.TasksJSON, "{}"))
	task := tasks[taskID]
	if task == nil {
		return nil, bizerr.New(bizerr.QRMBTaskNull, strconv.Itoa(int(taskID)))
	}
	if task.Status == taskEmpty {
		return nil, bizerr.New(bizerr.QRMBTaskRewardTook)
	}
	if task.Status != taskDone {
		return nil, bizerr.New(bizerr.QRMBTaskNotFin)
	}
	cfg := s.tables.QiRiMuBiaoTask.Get(taskID)
	if cfg == nil {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	task.Status = taskEmpty
	row.TasksJSON = encodeQiRiMuBiaoTasks(tasks)
	if err := s.qiRiMuBiao.Update(ctx, row); err != nil {
		return nil, err
	}
	if _, err := s.ThingAddCause(ctx, pid, cfg.Rewards, NoticeNormal, GameCauseQRMBTaskReward, ""); err != nil {
		return nil, err
	}
	return &pb.QRMBTakeTaskRewardResponse{Task: buildPbTask(*task)}, nil
}

// QRMBTakeFinalReward ports QiRiMuBiaoHandler.finalReward (2100703).
func (s *Service) QRMBTakeFinalReward(ctx context.Context, pid int64, stageID int32) (*pb.QRMBTakeFinalRewardResponse, error) {
	row, err := s.getQiRiMuBiaoEntity(ctx, pid)
	if err != nil {
		return nil, err
	}
	stageRewards := qiRiMuBiaoStageRewards(row)
	if containsInt32(stageRewards, stageID) {
		return nil, bizerr.New(bizerr.QRMBFinalRewardTook)
	}
	tasks := parseTaskMap(jsonOr(row.TasksJSON, "{}"))
	var taskNum int32
	for _, t := range tasks {
		if t != nil && t.Status == taskEmpty {
			taskNum++
		}
	}
	cfg := s.tables.QiRiMuBiaoStage.Get(stageID)
	if cfg == nil {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	if taskNum < cfg.Condition {
		return nil, bizerr.New(bizerr.QRMBFinalNotFin)
	}
	stageRewards = append(stageRewards, stageID)
	sort.Slice(stageRewards, func(i, j int) bool { return stageRewards[i] < stageRewards[j] })
	row.StageRewardsJSON = encodeJSON(stageRewards, "[]")
	if err := s.qiRiMuBiao.Update(ctx, row); err != nil {
		return nil, err
	}
	if _, err := s.ThingAddCause(ctx, pid, []design.Item{cfg.Reward}, NoticeNormal, GameCauseQRMBFinalReward, ""); err != nil {
		return nil, err
	}
	return &pb.QRMBTakeFinalRewardResponse{StageId: cfg.ID}, nil
}

// applyQiRiMuBiaoTaskChanges ports QiRiMuBiaoTaskService (task system 4):
// the player's QiRiMuBiao row is always a container whose configs are the
// QiRiMuBiaoTask rows. Changed containers persist and push
// PlayerTaskChangeMessage(1300001) with taskSystemType=4.
func (s *Service) applyQiRiMuBiaoTaskChanges(ctx context.Context, pid int64, changes []taskChange) []proto.Message {
	if len(changes) == 0 {
		return nil
	}
	row, err := s.getQiRiMuBiaoEntity(ctx, pid)
	if err != nil {
		slog.Error("load qi ri mu biao failed", "playerID", pid, "err", err)
		return nil
	}
	tasks := parseTaskMap(jsonOr(row.TasksJSON, "{}"))
	type wrapper struct {
		idx int32
		cfg taskConfigView
	}
	byType := map[string][]wrapper{}
	for id, t := range tasks {
		if t == nil || t.Status == taskDone || t.Status == taskEmpty {
			continue
		}
		cfg := s.tables.QiRiMuBiaoTask.Get(id)
		if cfg == nil {
			slog.Error("qi ri mu biao task config not found", "playerID", pid, "taskID", id)
			continue
		}
		for _, ch := range changes {
			if cfg.TaskType == ch.Type {
				byType[ch.Type] = append(byType[ch.Type], wrapper{idx: id, cfg: qiRiMuBiaoTaskView(cfg)})
				break
			}
		}
	}
	var changed []*taskData
	for _, ch := range changes {
		for _, w := range byType[ch.Type] {
			t := tasks[w.idx]
			if s.taskProcessorHandle(ctx, pid, t, ch, w.cfg) {
				changed = append(changed, t)
			}
		}
	}
	if len(changed) == 0 {
		return nil
	}
	row.TasksJSON = encodeQiRiMuBiaoTasks(tasks)
	if err := s.qiRiMuBiao.Update(ctx, row); err != nil {
		slog.Error("save qi ri mu biao failed", "playerID", pid, "err", err)
		return nil
	}
	msg := &pb.PlayerTaskChangeMessage{TaskSystemType: taskSystemQRMB}
	for _, t := range changed {
		msg.Tasks = append(msg.Tasks, buildPbTask(*t))
	}
	return []proto.Message{msg}
}

// openQiRiMuBiaoFunction ports QiRiMuBiaoOpenFunctionService (FunctionEnum
// SEVEN_DAY_GOAL 10054).
func (s *Service) openQiRiMuBiaoFunction(ctx context.Context, playerID int64) {
	row, err := s.getQiRiMuBiaoEntity(ctx, playerID)
	if err != nil {
		slog.Error("qi ri mu biao function open: load entity failed", "playerID", playerID, "err", err)
		return
	}
	if row.Opened {
		return
	}
	row.Opened = true
	days := s.tables.BattleConst.Int("qrmb_last_days")
	row.EndTime = time.Now().AddDate(0, 0, int(days))
	if err := s.qiRiMuBiao.Update(ctx, row); err != nil {
		slog.Error("qi ri mu biao function open: save entity failed", "playerID", playerID, "err", err)
	}
}
