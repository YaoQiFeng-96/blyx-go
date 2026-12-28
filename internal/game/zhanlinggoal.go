package game

import (
	"context"
	"encoding/json"
	"log/slog"
	"sort"
	"strconv"
	"strings"

	"google.golang.org/protobuf/proto"

	pb "github.com/YaoQiFeng-96/blyx-go/gen/pb"
	"github.com/YaoQiFeng-96/blyx-go/internal/bizerr"
	"github.com/YaoQiFeng-96/blyx-go/internal/design"
	"github.com/YaoQiFeng-96/blyx-go/internal/store"
)

func encodeTaskList(tasks []taskData) string {
	if tasks == nil {
		return "[]"
	}
	b, err := json.Marshal(tasks)
	if err != nil {
		return "[]"
	}
	return string(b)
}

func encodePremiumTaskSet(set map[int32]bool) string {
	if len(set) == 0 {
		return "[]"
	}
	ids := make([]int32, 0, len(set))
	for id := range set {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	b, _ := json.Marshal(ids)
	return string(b)
}

func zhanLingGoalView(cfg *design.ZhanLingGoalRow) taskConfigView {
	params := make([]int64, 0, len(cfg.TaskParams))
	for _, p := range cfg.TaskParams {
		params = append(params, int64(p))
	}
	return taskConfigView{TaskType: cfg.TaskType, TaskParams: params, TaskTargetNum: cfg.TaskTargetNum}
}

// getZhanLingGoalEntity ports ZhanLingGoalService.getEntity.
func (s *Service) getZhanLingGoalEntity(ctx context.Context, pid int64, typeID int32) (*store.ZhanLingGoalEntity, error) {
	row, err := s.zhanLingGoal.GetByKeys(ctx, pid, typeID)
	if err != nil {
		return nil, err
	}
	if row == nil {
		tmpl := s.tables.ActiveTemplate.Get(typeID)
		if tmpl == nil {
			return nil, bizerr.New(bizerr.DesignNotFound)
		}
		row = &store.ZhanLingGoalEntity{
			Pid:              pid,
			TypeID:           typeID,
			TypeName:         tmpl.Name,
			TasksJSON:        "[]",
			PremiumTasksJSON: "[]",
		}
		if err := s.zhanLingGoal.Insert(ctx, row); err != nil {
			if !store.IsDuplicateKey(err) {
				return nil, err
			}
			row, err = s.zhanLingGoal.GetByKeys(ctx, pid, typeID)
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
		row.BuyPremium = false
		tasks := make([]taskData, 0)
		for _, cfg := range s.tables.ZhanLingGoal.GetInActivityIdCollector(typeID) {
			tasks = append(tasks, taskData{ID: cfg.ID})
		}
		row.TasksJSON = encodeTaskList(tasks)
		row.PremiumTasksJSON = "[]"
		if err := s.zhanLingGoal.Update(ctx, row); err != nil {
			return nil, err
		}
	}
	return row, nil
}

// ZhanLingGoalInfo ports ZhanLingGoalHandler.info (2100201).
func (s *Service) ZhanLingGoalInfo(ctx context.Context, pid int64, typeID int32) (*pb.ZhanLingGoalInfoResponse, error) {
	if _, err := s.checkPromotionTemplateLogic(typeID, PromotionLogicZhanLingGoal); err != nil {
		return nil, err
	}
	row, err := s.getZhanLingGoalEntity(ctx, pid, typeID)
	if err != nil {
		return nil, err
	}
	resp := &pb.ZhanLingGoalInfoResponse{
		TypeId:       row.TypeID,
		BuyPremium:   row.BuyPremium,
		PremiumTasks: parseTaskIDSet(row.PremiumTasksJSON),
	}
	for _, t := range parseTaskList(row.TasksJSON) {
		resp.Tasks = append(resp.Tasks, buildPbTask(t))
	}
	return resp, nil
}

func parseTaskIDSet(raw string) []int32 {
	ids := parseInt32List(jsonOr(raw, "[]"))
	if len(ids) == 0 {
		return nil
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids
}

// ZhanLingGoalReward ports ZhanLingGoalHandler.reward (2100202).
func (s *Service) ZhanLingGoalReward(ctx context.Context, pid int64, typeID int32) (*pb.ZhanLingGoalRewardResponse, error) {
	if _, err := s.checkPromotionTemplateLogic(typeID, PromotionLogicZhanLingGoal); err != nil {
		return nil, err
	}
	row, err := s.getZhanLingGoalEntity(ctx, pid, typeID)
	if err != nil {
		return nil, err
	}
	tasks := parseTaskList(row.TasksJSON)
	premiumSet := map[int32]bool{}
	for _, id := range parseInt32List(jsonOr(row.PremiumTasksJSON, "[]")) {
		premiumSet[id] = true
	}
	var rewardList []design.Item
	var changeTaskIdx []int
	var premiumRewards []int32
	for i := range tasks {
		t := &tasks[i]
		if t.Status == taskDone {
			cfg := s.tables.ZhanLingGoal.Get(t.ID)
			if cfg == nil {
				return nil, bizerr.New(bizerr.DesignNotFound)
			}
			rewardList = append(rewardList, cfg.FreeReward...)
			t.Status = taskEmpty
			changeTaskIdx = append(changeTaskIdx, i)
		}
		if t.Status == taskDone || t.Status == taskEmpty {
			cfg := s.tables.ZhanLingGoal.Get(t.ID)
			if cfg == nil {
				return nil, bizerr.New(bizerr.DesignNotFound)
			}
			if row.BuyPremium && !premiumSet[t.ID] {
				rewardList = append(rewardList, cfg.PremiumReward...)
				premiumSet[t.ID] = true
				premiumRewards = append(premiumRewards, t.ID)
			}
		}
	}
	if len(rewardList) == 0 {
		return nil, bizerr.New(bizerr.ZLNoReward)
	}
	row.TasksJSON = encodeTaskList(tasks)
	row.PremiumTasksJSON = encodePremiumTaskSet(premiumSet)
	if err := s.zhanLingGoal.Update(ctx, row); err != nil {
		return nil, err
	}
	if _, err := s.ThingAddCause(ctx, pid, rewardList, NoticeNormal, GameCauseZLGoalReward, ""); err != nil {
		return nil, err
	}
	resp := &pb.ZhanLingGoalRewardResponse{TypeId: row.TypeID, PremiumTasks: premiumRewards}
	for _, i := range changeTaskIdx {
		resp.Tasks = append(resp.Tasks, buildPbTask(tasks[i]))
	}
	return resp, nil
}

// ZhanLingGoalCfg ports ZhanLingGoalHandler.cfg (2100203).
func (s *Service) ZhanLingGoalCfg(ctx context.Context, typeID int32) (*pb.ZhanLingGoalCfgResponse, error) {
	if _, err := s.checkPromotionTemplateLogic(typeID, PromotionLogicZhanLingGoal); err != nil {
		return nil, err
	}
	resp := &pb.ZhanLingGoalCfgResponse{TypeId: typeID}
	for _, cfg := range s.tables.ZhanLingGoal.GetInActivityIdCollector(typeID) {
		resp.Cfgs = append(resp.Cfgs, &pb.PbZhanLingGoalCfg{
			Id:            cfg.ID,
			TaskType:      cfg.TaskType,
			TaskParams:    cfg.TaskParams,
			TaskTargetNum: cfg.TaskTargetNum,
			FreeReward:    buildPbItemList(cfg.FreeReward),
			PremiumReward: buildPbItemList(cfg.PremiumReward),
			SortIndex:     cfg.SortIndex,
		})
	}
	return resp, nil
}

// applyZhanLingGoalTaskChanges ports ZhanLingGoalTaskService (task system 6):
// every running ZHAN_LING_GOAL activity is a PlayerTaskSystem container whose
// configs are ZhanLingGoal rows; changed containers persist and push
// PlayerTaskChangeMessage(1300001) with taskSystemType=6.
func (s *Service) applyZhanLingGoalTaskChanges(ctx context.Context, pid int64, changes []taskChange) []proto.Message {
	if len(changes) == 0 {
		return nil
	}
	var out []proto.Message
	for _, tmpl := range s.tables.ActiveTemplate.All() {
		if tmpl.LogicType != PromotionLogicZhanLingGoal {
			continue
		}
		running, err := s.promotionIsRunning(ctx, int32(s.cfg.GameServerID), tmpl.ID)
		if err != nil {
			slog.Error("check zhan ling goal running failed", "playerID", pid, "typeId", tmpl.ID, "err", err)
			continue
		}
		if !running {
			continue
		}
		row, err := s.getZhanLingGoalEntity(ctx, pid, tmpl.ID)
		if err != nil {
			slog.Error("load zhan ling goal failed", "playerID", pid, "typeId", tmpl.ID, "err", err)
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
			cfg := s.tables.ZhanLingGoal.Get(t.ID)
			if cfg == nil {
				slog.Error("zhan ling goal task config not found", "playerID", pid, "taskID", t.ID)
				continue
			}
			for _, ch := range changes {
				if cfg.TaskType == ch.Type {
					byType[ch.Type] = append(byType[ch.Type], wrapper{idx: i, cfg: zhanLingGoalView(cfg)})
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
		if err := s.zhanLingGoal.Update(ctx, row); err != nil {
			slog.Error("save zhan ling goal failed", "playerID", pid, "typeId", tmpl.ID, "err", err)
			continue
		}
		msg := &pb.PlayerTaskChangeMessage{TaskSystemType: taskSystemZhanLingGoal}
		for _, t := range changed {
			msg.Tasks = append(msg.Tasks, buildPbTask(*t))
		}
		out = append(out, msg)
	}
	return out
}

// zhanLingGoalPromotionService ports ZhanLingGoalPromotionService (logic 1002).
type zhanLingGoalPromotionService struct{}

func (zhanLingGoalPromotionService) promotionLogicType() int32 { return PromotionLogicZhanLingGoal }
func (zhanLingGoalPromotionService) whenStart(_ context.Context, _ *Service, _ *store.PromotionControl) error {
	return nil
}
func (zhanLingGoalPromotionService) whenStill(_ context.Context, _ *Service, _ *store.PromotionControl) error {
	return nil
}
func (zhanLingGoalPromotionService) whenEnd(_ context.Context, _ *Service, _ *store.PromotionControl) error {
	return nil
}
func (zhanLingGoalPromotionService) handlePromotionEnd(_ context.Context, _ *Service, _ int64, _ *store.PromotionControl) error {
	return nil
}
func (zhanLingGoalPromotionService) showLoginRedPoint(ctx context.Context, s *Service, pid int64, typeID int32) (bool, error) {
	row, err := s.getZhanLingGoalEntity(ctx, pid, typeID)
	if err != nil {
		return false, err
	}
	premiumSet := map[int32]bool{}
	for _, id := range parseInt32List(jsonOr(row.PremiumTasksJSON, "[]")) {
		premiumSet[id] = true
	}
	for _, t := range parseTaskList(row.TasksJSON) {
		if t.Status == taskDone {
			return true, nil
		}
		if t.Status == taskEmpty && row.BuyPremium && !premiumSet[t.ID] {
			return true, nil
		}
	}
	return false, nil
}

// rechargeZhanLingGoalOrdering ports ZhanLingGoalRechargeService (productType 14).
type rechargeZhanLingGoalOrdering struct{}

func (rechargeZhanLingGoalOrdering) productType() int32 { return RechargeProductTypeZhanLingGoal }

func (rechargeZhanLingGoalOrdering) checkOrdering(ctx context.Context, s *Service, pid int64, cfg *design.RechargeProductRow, productData string) error {
	activityID, err := strconv.Atoi(strings.TrimSpace(cfg.ProductParam))
	if err != nil {
		return bizerr.New(bizerr.RequestFailed)
	}
	if err := s.assertPromotionRunning(ctx, int32(s.cfg.GameServerID), int32(activityID)); err != nil {
		return err
	}
	row, err := s.getZhanLingGoalEntity(ctx, pid, int32(activityID))
	if err != nil {
		return err
	}
	if row.BuyPremium {
		return bizerr.New(bizerr.ZLBuyHigh)
	}
	return nil
}

func (rechargeZhanLingGoalOrdering) buySuccess(ctx context.Context, s *Service, pid int64, recharge *store.Recharge, outRewards *[]design.Item) error {
	productCfg := s.tables.RechargeProduct.Get(recharge.ProductID)
	if productCfg == nil {
		return bizerr.New(bizerr.DesignNotFound)
	}
	activityID, err := strconv.Atoi(strings.TrimSpace(productCfg.ProductParam))
	if err != nil {
		return bizerr.New(bizerr.RequestFailed)
	}
	row, err := s.getZhanLingGoalEntity(ctx, pid, int32(activityID))
	if err != nil {
		return err
	}
	row.BuyPremium = true
	if err := s.zhanLingGoal.Update(ctx, row); err != nil {
		return err
	}
	s.pushToPlayer(pid, &pb.ZhanLingGoalRechargeMessage{TypeId: row.TypeID})
	return nil
}

func (rechargeZhanLingGoalOrdering) afterAnyBuySuccess(_ context.Context, _ *Service, _ int64, _ *store.Recharge) error {
	return nil
}
