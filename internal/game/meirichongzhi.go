package game

import (
	"context"
	"log/slog"
	"strconv"
	"time"

	pb "github.com/YaoQiFeng-96/blyx-go/gen/pb"
	"github.com/YaoQiFeng-96/blyx-go/internal/bizerr"
	"github.com/YaoQiFeng-96/blyx-go/internal/design"
	"github.com/YaoQiFeng-96/blyx-go/internal/eventbus"
	"github.com/YaoQiFeng-96/blyx-go/internal/store"
)

// ---------- p1011 MeiRiChongZhi (每日充值) ----------

// getMeiRiChongZhiEntity ports MeiRiChongZhiService.getEntity: lazy insert with
// the active template name, reset on turns change, then daily reset when now >
// daily_time (advance to nextDayOTime, clear recharge_value/reward_settle).
func (s *Service) getMeiRiChongZhiEntity(ctx context.Context, pid int64, typeID int32) (*store.MeiRiChongZhiEntity, error) {
	row, err := s.meiRiChongZhi.GetByKeys(ctx, pid, typeID)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	if row == nil {
		tmpl := s.tables.ActiveTemplate.Get(typeID)
		if tmpl == nil {
			return nil, bizerr.New(bizerr.DesignNotFound)
		}
		row = &store.MeiRiChongZhiEntity{
			Pid:             pid,
			TypeID:          typeID,
			TypeName:        tmpl.Name,
			TakeRewardsJSON: "[]",
			DailyTime:       now,
		}
		if err := s.meiRiChongZhi.Insert(ctx, row); err != nil {
			if !store.IsDuplicateKey(err) {
				return nil, err
			}
			row, err = s.meiRiChongZhi.GetByKeys(ctx, pid, typeID)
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
	needUpdate := false
	if row.Turns != control.Turns {
		row.Turns = control.Turns
		row.RechargeValue = 0
		row.CanRewardID = 0
		row.TakeRewardsJSON = "[]"
		needUpdate = true
	}
	resetNow := time.Now()
	if resetNow.After(row.DailyTime) {
		row.DailyTime = nextDayOTime(resetNow)
		row.RechargeValue = 0
		row.RewardSettle = false
		needUpdate = true
	}
	if needUpdate {
		if err := s.meiRiChongZhi.Update(ctx, row); err != nil {
			return nil, err
		}
	}
	return row, nil
}

func meiRiTakeRewards(row *store.MeiRiChongZhiEntity) []int32 {
	return parseInt32List(jsonOr(row.TakeRewardsJSON, "[]"))
}

// buildMeiRiTask ports MeiRiChongZhiService.buildToTask.
func buildMeiRiTask(row *store.MeiRiChongZhiEntity, cfg *design.MeiRiChongZhiRow) *pb.PbTask {
	data := &pb.PbTask{Id: cfg.RewardID, Progress: int64(row.CanRewardID)}
	if row.CanRewardID >= cfg.RewardID {
		data.Status = taskDone
	}
	if containsInt32(meiRiTakeRewards(row), cfg.RewardID) {
		data.Status = taskEmpty
	}
	return data
}

// MeiRiChongZhiInfo ports MeiRiChongZhiHandler.info (2101101).
func (s *Service) MeiRiChongZhiInfo(ctx context.Context, pid int64, typeID int32) (*pb.MeiRiChongZhiInfoResponse, error) {
	if _, err := s.checkPromotionTemplateLogic(typeID, PromotionLogicMeiRi); err != nil {
		return nil, err
	}
	row, err := s.getMeiRiChongZhiEntity(ctx, pid, typeID)
	if err != nil {
		return nil, err
	}
	cfgs := s.tables.MeiRiChongZhi.FindInActivityIdCollector(row.TypeID)
	if cfgs == nil {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	resp := &pb.MeiRiChongZhiInfoResponse{TypeId: row.TypeID}
	for _, cfg := range cfgs {
		resp.Tasks = append(resp.Tasks, buildMeiRiTask(row, cfg))
	}
	return resp, nil
}

// MeiRiChongZhiTakeReward ports MeiRiChongZhiHandler.takeReward (2101102).
func (s *Service) MeiRiChongZhiTakeReward(ctx context.Context, pid int64, typeID, taskID, selectItem int32) (*pb.MeiRiChongZhiTakeRewardResponse, error) {
	if _, err := s.checkPromotionTemplateLogic(typeID, PromotionLogicMeiRi); err != nil {
		return nil, err
	}
	if err := s.assertPromotionRunning(ctx, int32(s.cfg.GameServerID), typeID); err != nil {
		return nil, err
	}
	row, err := s.getMeiRiChongZhiEntity(ctx, pid, typeID)
	if err != nil {
		return nil, err
	}
	if row.CanRewardID < taskID {
		return nil, bizerr.New(bizerr.MRCZRewardLock)
	}
	takeRewards := meiRiTakeRewards(row)
	if containsInt32(takeRewards, taskID) {
		return nil, bizerr.New(bizerr.MRCZRewardTook)
	}
	cfg := s.tables.MeiRiChongZhi.GetInActivityIdRewardIdIndex(row.TypeID, taskID)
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
	takeRewards = append(takeRewards, taskID)
	row.TakeRewardsJSON = encodeJSON(takeRewards, "[]")
	if err := s.meiRiChongZhi.Update(ctx, row); err != nil {
		return nil, err
	}
	if _, err := s.ThingAddCause(ctx, pid, rewardList, NoticeNormal, GameCauseMRCZReward, ""); err != nil {
		return nil, err
	}
	redPoint, err := s.meiRiChongZhiRedPoint(ctx, pid, typeID)
	if err != nil {
		return nil, err
	}
	s.pushToPlayer(pid, &pb.PromotionRedPointMessage{TypeId: typeID, RedPoint: redPoint})
	return &pb.MeiRiChongZhiTakeRewardResponse{TypeId: typeID, Tasks: buildMeiRiTask(row, cfg)}, nil
}

// MeiRiChongZhiCfg ports MeiRiChongZhiHandler.cfgs (2101103).
func (s *Service) MeiRiChongZhiCfg(ctx context.Context, pid int64, typeID int32) (*pb.MeiRiChongZhiCfgResponse, error) {
	cfgs := s.tables.MeiRiChongZhi.FindInActivityIdCollector(typeID)
	if cfgs == nil {
		return &pb.MeiRiChongZhiCfgResponse{}, nil
	}
	langType := ""
	if p, err := s.players.GetByID(ctx, pid); err == nil && p != nil {
		langType = p.LangType
	}
	resp := &pb.MeiRiChongZhiCfgResponse{TypeId: typeID}
	for _, cfg := range cfgs {
		resp.Cfgs = append(resp.Cfgs, &pb.PbMeiRiChongZhiCfg{
			Id:            cfg.RewardID,
			Index:         cfg.RewardID,
			TaskTargetNum: int64(cfg.RewardID),
			SelectRewards: buildPbItemList(cfg.SelectRewards),
			Rewards:       buildPbItemList(cfg.Rewards),
			Desc:          s.tables.LanguageAuto.GetLang(langType, "MeiRiChongZhi_Desc_"+strconv.Itoa(int(cfg.ID))),
		})
	}
	return resp, nil
}

func (s *Service) meiRiChongZhiRedPoint(ctx context.Context, pid int64, typeID int32) (bool, error) {
	row, err := s.getMeiRiChongZhiEntity(ctx, pid, typeID)
	if err != nil {
		return false, err
	}
	return row.CanRewardID > int32(len(meiRiTakeRewards(row))), nil
}

// registerMeiRiChongZhiEvents wires MeiRiChongZhiService.listen(RechargeEvent).
func (s *Service) registerMeiRiChongZhiEvents() {
	eventbus.Subscribe(s.events, func(ctx context.Context, e RechargeEvent) {
		for _, cfg := range s.tables.ActiveTemplate.All() {
			if cfg.LogicType != PromotionLogicMeiRi {
				continue
			}
			control, err := s.promotionControls.GetByServerType(ctx, int32(s.cfg.GameServerID), cfg.ID)
			if err != nil {
				slog.Error("mei ri chong zhi load control failed", "playerID", e.PlayerID, "typeId", cfg.ID, "err", err)
				continue
			}
			if control == nil || control.Stage != PromotionStageRUNNING {
				continue
			}
			row, err := s.getMeiRiChongZhiEntity(ctx, e.PlayerID, control.TypeID)
			if err != nil {
				slog.Error("mei ri chong zhi load entity failed", "playerID", e.PlayerID, "typeId", control.TypeID, "err", err)
				continue
			}
			row.RechargeValue += e.PayMoney()
			rewardCfg := s.tables.MeiRiChongZhi.FindInActivityIdRewardIdIndex(row.TypeID, row.CanRewardID+1)
			if !row.RewardSettle && rewardCfg != nil && row.RechargeValue >= rewardCfg.TargetNum {
				row.RewardSettle = true
				row.CanRewardID++
			}
			if err := s.meiRiChongZhi.Update(ctx, row); err != nil {
				slog.Error("mei ri chong zhi update failed", "playerID", e.PlayerID, "typeId", row.TypeID, "err", err)
				continue
			}
			if row.CanRewardID > int32(len(meiRiTakeRewards(row))) {
				s.pushToPlayer(row.Pid, &pb.PromotionRedPointMessage{TypeId: row.TypeID, RedPoint: true})
			}
			if rewardCfg == nil {
				continue
			}
			s.pushToPlayer(row.Pid, &pb.MeiRiChongZhiChangeMessage{TypeId: row.TypeID, Tasks: buildMeiRiTask(row, rewardCfg)})
		}
	})
}

// meiRiChongZhiPromotionService ports MeiRiChongZhiPromotionService (logic
// 1011).
type meiRiChongZhiPromotionService struct{}

func (meiRiChongZhiPromotionService) promotionLogicType() int32 { return PromotionLogicMeiRi }
func (meiRiChongZhiPromotionService) whenStart(_ context.Context, _ *Service, _ *store.PromotionControl) error {
	return nil
}
func (meiRiChongZhiPromotionService) whenStill(_ context.Context, _ *Service, _ *store.PromotionControl) error {
	return nil
}
func (meiRiChongZhiPromotionService) whenEnd(_ context.Context, _ *Service, _ *store.PromotionControl) error {
	return nil
}
func (meiRiChongZhiPromotionService) handlePromotionEnd(_ context.Context, _ *Service, _ int64, _ *store.PromotionControl) error {
	return nil
}
func (meiRiChongZhiPromotionService) showLoginRedPoint(ctx context.Context, s *Service, pid int64, typeID int32) (bool, error) {
	return s.meiRiChongZhiRedPoint(ctx, pid, typeID)
}
