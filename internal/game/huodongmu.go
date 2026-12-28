package game

import (
	"context"
	"log/slog"

	"google.golang.org/protobuf/proto"

	pb "github.com/YaoQiFeng-96/blyx-go/gen/pb"
	"github.com/YaoQiFeng-96/blyx-go/internal/bizerr"
	"github.com/YaoQiFeng-96/blyx-go/internal/design"
	"github.com/YaoQiFeng-96/blyx-go/internal/store"
)

// ---------- p1010 HuoDongMuBiao (活动目标) ----------

func activityRewardsView(cfg *design.ActivityRewardsRow) taskConfigView {
	params := make([]int64, 0, len(cfg.TaskParams))
	for _, p := range cfg.TaskParams {
		params = append(params, int64(p))
	}
	return taskConfigView{TaskType: cfg.TaskType, TaskParams: params, TaskTargetNum: cfg.TaskTargetNum}
}

// getHuoDongMuBiaoEntity ports HuoDongMuBiaoService.getEntity: lazy insert with
// the active template name, then reset turns/reward_round=1/tasks when the
// promotion control turns changed.
func (s *Service) getHuoDongMuBiaoEntity(ctx context.Context, pid int64, typeID int32) (*store.HuoDongMuBiaoEntity, error) {
	row, err := s.huoDongMuBiao.GetByKeys(ctx, pid, typeID)
	if err != nil {
		return nil, err
	}
	if row == nil {
		tmpl := s.tables.ActiveTemplate.Get(typeID)
		if tmpl == nil {
			return nil, bizerr.New(bizerr.DesignNotFound)
		}
		row = &store.HuoDongMuBiaoEntity{
			Pid:       pid,
			TypeID:    typeID,
			TypeName:  tmpl.Name,
			TasksJSON: "[]",
		}
		if err := s.huoDongMuBiao.Insert(ctx, row); err != nil {
			if !store.IsDuplicateKey(err) {
				return nil, err
			}
			row, err = s.huoDongMuBiao.GetByKeys(ctx, pid, typeID)
			if err != nil {
				return nil, err
			}
			if row == nil {
				return nil, bizerr.New(bizerr.RequestFailed)
			}
		}
	}
	control, err := s.promotionControls.GetByServerType(ctx, int32(s.cfg.GameServerID), typeID)
	if err != nil {
		return nil, err
	}
	if control == nil {
		return nil, bizerr.New(bizerr.RequestFailed)
	}
	if row.Turns != control.Turns {
		row.Turns = control.Turns
		row.RewardRound = 1
		cfgs := s.tables.ActivityRewards.GetInTemplateIdCollector(typeID)
		if cfgs == nil {
			return nil, bizerr.New(bizerr.DesignNotFound)
		}
		tasks := make([]taskData, 0, len(cfgs))
		for _, cfg := range cfgs {
			tasks = append(tasks, taskData{ID: cfg.ID})
		}
		row.TasksJSON = encodeTaskList(tasks)
		if err := s.huoDongMuBiao.Update(ctx, row); err != nil {
			return nil, err
		}
	}
	return row, nil
}

// HuoDongMuBiaoInfo ports HuoDongMuBiaoHandler.info (2101001).
func (s *Service) HuoDongMuBiaoInfo(ctx context.Context, pid int64, typeID int32) (*pb.HuoDongMuBiaoInfoResponse, error) {
	if _, err := s.checkPromotionTemplateLogic(typeID, PromotionLogicHuoDong); err != nil {
		return nil, err
	}
	row, err := s.getHuoDongMuBiaoEntity(ctx, pid, typeID)
	if err != nil {
		return nil, err
	}
	resp := &pb.HuoDongMuBiaoInfoResponse{TypeId: row.TypeID}
	for _, t := range parseTaskList(row.TasksJSON) {
		resp.Tasks = append(resp.Tasks, buildPbTask(t))
	}
	return resp, nil
}

// HuoDongMuBiaoTakeReward ports HuoDongMuBiaoHandler.takeReward (2101002).
func (s *Service) HuoDongMuBiaoTakeReward(ctx context.Context, pid int64, typeID, taskID, selectItem int32) (*pb.HuoDongMuBiaoTakeRewardResponse, error) {
	tmpl, err := s.checkPromotionTemplateLogic(typeID, PromotionLogicHuoDong)
	if err != nil {
		return nil, err
	}
	if err := s.assertPromotionOpening(ctx, int32(s.cfg.GameServerID), typeID); err != nil {
		return nil, err
	}
	row, err := s.getHuoDongMuBiaoEntity(ctx, pid, typeID)
	if err != nil {
		return nil, err
	}
	tasks := parseTaskList(row.TasksJSON)
	var target *taskData
	for i := range tasks {
		if tasks[i].ID == taskID {
			target = &tasks[i]
			break
		}
	}
	if target == nil {
		return nil, bizerr.New(bizerr.HDMBTaskError)
	}
	if target.Status != taskDone {
		return nil, bizerr.New(bizerr.HDMBTaskUnDone)
	}
	cfg := s.tables.ActivityRewards.Get(target.ID)
	if cfg == nil {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	rewardList := append([]design.Item{}, cfg.Rewards...)
	for _, sel := range cfg.SelectRewards {
		if sel.Item == selectItem {
			rewardList = append(rewardList, sel)
			break
		}
	}
	target.Status = taskEmpty
	allTake := true
	for i := range tasks {
		if tasks[i].Status != taskEmpty {
			allTake = false
			break
		}
	}
	if len(tmpl.OpenParams) < 2 {
		return nil, bizerr.New(bizerr.ErrorParam)
	}
	rewardRound := tmpl.OpenParams[1]
	addNewTask := false
	if allTake && row.RewardRound < rewardRound {
		row.RewardRound++
		cfgs := s.tables.ActivityRewards.GetInTemplateIdCollector(row.TypeID)
		if cfgs == nil {
			return nil, bizerr.New(bizerr.DesignNotFound)
		}
		tasks = make([]taskData, 0, len(cfgs))
		for _, c := range cfgs {
			tasks = append(tasks, taskData{ID: c.ID})
		}
		addNewTask = true
	}
	row.TasksJSON = encodeTaskList(tasks)
	if err := s.huoDongMuBiao.Update(ctx, row); err != nil {
		return nil, err
	}
	if _, err := s.ThingAddCause(ctx, pid, rewardList, NoticeNormal, GameCauseHDMBTaskReward, row.TypeName); err != nil {
		return nil, err
	}
	redPoint, err := s.huoDongMuBiaoRedPoint(ctx, pid, typeID)
	if err != nil {
		return nil, err
	}
	s.pushToPlayer(pid, &pb.PromotionRedPointMessage{TypeId: typeID, RedPoint: redPoint})
	resp := &pb.HuoDongMuBiaoTakeRewardResponse{TypeId: typeID, Tasks: buildPbTask(*target)}
	if addNewTask {
		for _, t := range tasks {
			resp.NewTasks = append(resp.NewTasks, buildPbTask(t))
		}
	}
	return resp, nil
}

// HuoDongMuBiaoCfg ports HuoDongMuBiaoHandler.cfg (2101003).
func (s *Service) HuoDongMuBiaoCfg(ctx context.Context, typeID int32) (*pb.HuoDongMuBiaoCfgResponse, error) {
	resp := &pb.HuoDongMuBiaoCfgResponse{TypeId: typeID}
	cfgs := s.tables.ActivityRewards.FindInTemplateIdCollector(typeID)
	if cfgs != nil {
		for _, cfg := range cfgs {
			resp.Cfgs = append(resp.Cfgs, &pb.PbHuoDongMuBiaoCfg{
				Id:            cfg.ID,
				Index:         cfg.Index,
				TaskTargetNum: cfg.TaskTargetNum,
				SelectRewards: buildPbItemList(cfg.SelectRewards),
				Rewards:       buildPbItemList(cfg.Rewards),
				Desc:          cfg.Desc,
			})
		}
	}
	return resp, nil
}

// applyHuoDongMuBiaoTaskChanges ports HuoDongMuBiaoTaskService (task system 5):
// every running HUO_DONG_MU_BIAO activity is a PlayerTaskSystem container;
// changed containers persist, push PlayerTaskChangeMessage(1300001) with
// taskSystemType=5 and then a PromotionRedPointMessage per newly done task's
// template.
func (s *Service) applyHuoDongMuBiaoTaskChanges(ctx context.Context, pid int64, changes []taskChange) []proto.Message {
	if len(changes) == 0 {
		return nil
	}
	var out []proto.Message
	for _, tmpl := range s.tables.ActiveTemplate.All() {
		if tmpl.LogicType != PromotionLogicHuoDong {
			continue
		}
		running, err := s.promotionIsRunning(ctx, int32(s.cfg.GameServerID), tmpl.ID)
		if err != nil {
			slog.Error("check huo dong mu biao running failed", "playerID", pid, "typeId", tmpl.ID, "err", err)
			continue
		}
		if !running {
			continue
		}
		row, err := s.getHuoDongMuBiaoEntity(ctx, pid, tmpl.ID)
		if err != nil {
			slog.Error("load huo dong mu biao failed", "playerID", pid, "typeId", tmpl.ID, "err", err)
			continue
		}
		tasks := parseTaskList(row.TasksJSON)
		type wrapper struct {
			idx int
			cfg taskConfigView
		}
		byType := map[string][]wrapper{}
		for i := range tasks {
			t := &tasks[i]
			if t.Status == taskDone || t.Status == taskEmpty {
				continue
			}
			cfg := s.tables.ActivityRewards.Get(t.ID)
			if cfg == nil {
				slog.Error("huo dong mu biao task config not found", "playerID", pid, "taskID", t.ID)
				continue
			}
			for _, ch := range changes {
				if cfg.TaskType == ch.Type {
					byType[ch.Type] = append(byType[ch.Type], wrapper{idx: i, cfg: activityRewardsView(cfg)})
					break
				}
			}
		}
		var changed []*taskData
		for _, ch := range changes {
			for _, w := range byType[ch.Type] {
				if s.taskProcessorHandle(ctx, pid, &tasks[w.idx], ch, w.cfg) {
					changed = append(changed, &tasks[w.idx])
				}
			}
		}
		if len(changed) == 0 {
			continue
		}
		row.TasksJSON = encodeTaskList(tasks)
		if err := s.huoDongMuBiao.Update(ctx, row); err != nil {
			slog.Error("save huo dong mu biao failed", "playerID", pid, "typeId", tmpl.ID, "err", err)
			continue
		}
		msg := &pb.PlayerTaskChangeMessage{TaskSystemType: taskSystemHDMB}
		for _, t := range changed {
			msg.Tasks = append(msg.Tasks, buildPbTask(*t))
		}
		out = append(out, msg)
		pushed := map[int32]bool{}
		for _, t := range changed {
			if t.Status != taskDone {
				continue
			}
			cfg := s.tables.ActivityRewards.Get(t.ID)
			if cfg == nil {
				slog.Error("huo dong mu biao task config not found", "playerID", pid, "taskID", t.ID)
				continue
			}
			if pushed[cfg.TemplateID] {
				continue
			}
			pushed[cfg.TemplateID] = true
			out = append(out, &pb.PromotionRedPointMessage{TypeId: cfg.TemplateID, RedPoint: true})
		}
	}
	return out
}

func (s *Service) huoDongMuBiaoRedPoint(ctx context.Context, pid int64, typeID int32) (bool, error) {
	row, err := s.getHuoDongMuBiaoEntity(ctx, pid, typeID)
	if err != nil {
		return false, err
	}
	for _, t := range parseTaskList(row.TasksJSON) {
		if t.Status == taskDone {
			return true, nil
		}
	}
	return false, nil
}

// huoDongMuBiaoPromotionService ports HuoDongMuBiaoPromotionService (logic
// 1010).
type huoDongMuBiaoPromotionService struct{}

func (huoDongMuBiaoPromotionService) promotionLogicType() int32 { return PromotionLogicHuoDong }
func (huoDongMuBiaoPromotionService) whenStart(_ context.Context, _ *Service, _ *store.PromotionControl) error {
	return nil
}
func (huoDongMuBiaoPromotionService) whenStill(_ context.Context, _ *Service, _ *store.PromotionControl) error {
	return nil
}
func (huoDongMuBiaoPromotionService) whenEnd(_ context.Context, _ *Service, _ *store.PromotionControl) error {
	return nil
}
func (huoDongMuBiaoPromotionService) handlePromotionEnd(_ context.Context, _ *Service, _ int64, _ *store.PromotionControl) error {
	return nil
}
func (huoDongMuBiaoPromotionService) showLoginRedPoint(ctx context.Context, s *Service, pid int64, typeID int32) (bool, error) {
	return s.huoDongMuBiaoRedPoint(ctx, pid, typeID)
}
