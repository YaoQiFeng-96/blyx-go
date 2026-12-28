package game

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"

	pb "github.com/YaoQiFeng-96/blyx-go/gen/pb"
	"github.com/YaoQiFeng-96/blyx-go/internal/bizerr"
	"github.com/YaoQiFeng-96/blyx-go/internal/design"
	"github.com/YaoQiFeng-96/blyx-go/internal/store"
)

// buildPbItemList converts design items to protobuf PbItems preserving order.
func buildPbItemList(items []design.Item) []*pb.PbItem {
	if len(items) == 0 {
		return nil
	}
	out := make([]*pb.PbItem, 0, len(items))
	for _, it := range items {
		out = append(out, &pb.PbItem{Item: it.Item, Num: it.Num})
	}
	return out
}

// checkPromotionTemplateLogic ports activeTemplateCache.getOrThrow(typeId) +
// the `logicType == expected` Asserts.isTrue(..., ERROR_PARAM) check.
func (s *Service) checkPromotionTemplateLogic(typeID, logicType int32) (*design.ActiveTemplateRow, error) {
	tmpl := s.tables.ActiveTemplate.Get(typeID)
	if tmpl == nil {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	if tmpl.LogicType != logicType {
		return nil, bizerr.New(bizerr.ErrorParam)
	}
	return tmpl, nil
}

// getZhanLingExpEntity ports ZhanLingExpService.getEntity.
func (s *Service) getZhanLingExpEntity(ctx context.Context, pid int64, typeID int32) (*store.ZhanLingExpEntity, error) {
	row, err := s.zhanLingExp.GetByKeys(ctx, pid, typeID)
	if err != nil {
		return nil, err
	}
	if row == nil {
		tmpl := s.tables.ActiveTemplate.Get(typeID)
		if tmpl == nil {
			return nil, bizerr.New(bizerr.DesignNotFound)
		}
		row = &store.ZhanLingExpEntity{
			Pid:      pid,
			TypeID:   typeID,
			TypeName: tmpl.Name,
		}
		if err := s.zhanLingExp.Insert(ctx, row); err != nil {
			if !store.IsDuplicateKey(err) {
				return nil, err
			}
			row, err = s.zhanLingExp.GetByKeys(ctx, pid, typeID)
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
		row.Level = 0
		row.Exp = 0
		row.FreeRewardLv = 0
		row.PremiumRewardLv = 0
		row.BuyPremium = false
		if err := s.zhanLingExp.Update(ctx, row); err != nil {
			return nil, err
		}
	}
	return row, nil
}

// takeZhanLingExpRewardsAndMark ports ZhanLingExpService.takeRewardsAndMark.
func (s *Service) takeZhanLingExpRewardsAndMark(row *store.ZhanLingExpEntity) []design.Item {
	var rewardList []design.Item
	for i := row.FreeRewardLv + 1; i <= row.Level; i++ {
		cfg := s.tables.ZhanLingExp.FindInActivityIdLevelIndex(row.TypeID, i)
		if cfg == nil {
			continue
		}
		rewardList = append(rewardList, cfg.FreeReward...)
	}
	row.FreeRewardLv = row.Level
	if row.BuyPremium {
		for i := row.PremiumRewardLv + 1; i <= row.Level; i++ {
			cfg := s.tables.ZhanLingExp.FindInActivityIdLevelIndex(row.TypeID, i)
			if cfg == nil {
				continue
			}
			rewardList = append(rewardList, cfg.PremiumReward...)
		}
		row.PremiumRewardLv = row.Level
	}
	return rewardList
}

// addZhanLingExp ports ZhanLingExpService.addExp: daily/weekly activity points
// feed every running exp battle pass and push a red point on level up.
func (s *Service) addZhanLingExp(ctx context.Context, pid int64, exp int64) {
	rows, err := s.zhanLingExp.ListByPid(ctx, pid)
	if err != nil {
		slog.Error("load zhan ling exp entities failed", "playerID", pid, "err", err)
		return
	}
	for _, row := range rows {
		running, err := s.promotionIsRunning(ctx, int32(s.cfg.GameServerID), row.TypeID)
		if err != nil {
			slog.Error("check zhan ling exp running failed", "playerID", pid, "typeId", row.TypeID, "err", err)
			continue
		}
		if !running {
			continue
		}
		row.Exp += exp
		levelUp := false
		cfg := s.tables.ZhanLingExp.FindInActivityIdLevelIndex(row.TypeID, row.Level+1)
		for cfg != nil && row.Exp >= cfg.NeedExp {
			row.Exp -= cfg.NeedExp
			row.Level++
			cfg = s.tables.ZhanLingExp.FindInActivityIdLevelIndex(row.TypeID, row.Level+1)
			levelUp = true
		}
		if err := s.zhanLingExp.Update(ctx, row); err != nil {
			slog.Error("save zhan ling exp failed", "playerID", pid, "typeId", row.TypeID, "err", err)
			continue
		}
		if levelUp {
			s.pushToPlayer(pid, &pb.PromotionRedPointMessage{TypeId: row.TypeID, RedPoint: true})
		}
	}
}

// ZhanLingExpInfo ports ZhanLingExpHandler.info (2100101).
func (s *Service) ZhanLingExpInfo(ctx context.Context, pid int64, typeID int32) (*pb.ZhanLingExpInfoResponse, error) {
	if _, err := s.checkPromotionTemplateLogic(typeID, PromotionLogicZhanLingExp); err != nil {
		return nil, err
	}
	row, err := s.getZhanLingExpEntity(ctx, pid, typeID)
	if err != nil {
		return nil, err
	}
	return &pb.ZhanLingExpInfoResponse{
		TypeId:          row.TypeID,
		Level:           row.Level,
		Exp:             row.Exp,
		FreeRewardLv:    row.FreeRewardLv,
		PremiumRewardLv: row.PremiumRewardLv,
		BuyPremium:      row.BuyPremium,
	}, nil
}

// ZhanLingExpReward ports ZhanLingExpHandler.reward (2100102).
func (s *Service) ZhanLingExpReward(ctx context.Context, pid int64, typeID int32) (*pb.ZhanLingExpRewardResponse, error) {
	if _, err := s.checkPromotionTemplateLogic(typeID, PromotionLogicZhanLingExp); err != nil {
		return nil, err
	}
	row, err := s.getZhanLingExpEntity(ctx, pid, typeID)
	if err != nil {
		return nil, err
	}
	rewardList := s.takeZhanLingExpRewardsAndMark(row)
	if len(rewardList) == 0 {
		return nil, bizerr.New(bizerr.ZLNoReward)
	}
	if err := s.zhanLingExp.Update(ctx, row); err != nil {
		return nil, err
	}
	if _, err := s.ThingAddCause(ctx, pid, rewardList, NoticeNormal, GameCauseZLEXPReward, ""); err != nil {
		return nil, err
	}
	return &pb.ZhanLingExpRewardResponse{
		TypeId:          row.TypeID,
		FreeRewardLv:    row.FreeRewardLv,
		PremiumRewardLv: row.PremiumRewardLv,
	}, nil
}

// ZhanLingExpBuyLevel ports ZhanLingExpHandler.buyLevel (2100103).
func (s *Service) ZhanLingExpBuyLevel(ctx context.Context, pid int64, typeID, buyLevel int32) (*pb.ZhanLingExpBuyLevelResponse, error) {
	if buyLevel <= 0 {
		return nil, bizerr.New(bizerr.ErrorParam)
	}
	if _, err := s.checkPromotionTemplateLogic(typeID, PromotionLogicZhanLingExp); err != nil {
		return nil, err
	}
	row, err := s.getZhanLingExpEntity(ctx, pid, typeID)
	if err != nil {
		return nil, err
	}
	var costList []design.Item
	var addLevel int32
	for i := int32(1); i <= buyLevel; i++ {
		level := row.Level + i
		cfg := s.tables.ZhanLingExp.FindInActivityIdLevelIndex(row.TypeID, level)
		if cfg == nil {
			break
		}
		costList = append(costList, cfg.BuyLevelCost...)
		addLevel = i
	}
	if addLevel == 0 || len(costList) == 0 {
		return nil, bizerr.New(bizerr.ZLMaxLevel)
	}
	if _, err := s.ThingCostCause(ctx, pid, costList, NoticeSilent, GameCauseZLEXPBuyLevel, ""); err != nil {
		return nil, err
	}
	row.Level += addLevel
	rewardList := s.takeZhanLingExpRewardsAndMark(row)
	if err := s.zhanLingExp.Update(ctx, row); err != nil {
		return nil, err
	}
	if _, err := s.ThingAddCause(ctx, pid, rewardList, NoticeNormal, GameCauseZLEXPBuyLevel, ""); err != nil {
		return nil, err
	}
	return &pb.ZhanLingExpBuyLevelResponse{
		TypeId:          row.TypeID,
		Level:           row.Level,
		FreeRewardLv:    row.FreeRewardLv,
		PremiumRewardLv: row.PremiumRewardLv,
	}, nil
}

// ZhanLingExpCfg ports ZhanLingExpHandler.cfg (2100104).
func (s *Service) ZhanLingExpCfg(ctx context.Context, typeID int32) (*pb.ZhanLingExpCfgResponse, error) {
	if _, err := s.checkPromotionTemplateLogic(typeID, PromotionLogicZhanLingExp); err != nil {
		return nil, err
	}
	resp := &pb.ZhanLingExpCfgResponse{TypeId: typeID}
	for _, cfg := range s.tables.ZhanLingExp.GetInActivityIdCollector(typeID) {
		data := &pb.PbZhanLingExpCfg{
			Level:         cfg.Level,
			NeedExp:       int32(cfg.NeedExp),
			FreeReward:    buildPbItemList(cfg.FreeReward),
			PremiumReward: buildPbItemList(cfg.PremiumReward),
		}
		if len(cfg.BuyLevelCost) > 0 {
			data.BuyLevelCost = &pb.PbItem{Item: cfg.BuyLevelCost[0].Item, Num: cfg.BuyLevelCost[0].Num}
		}
		resp.Cfgs = append(resp.Cfgs, data)
	}
	return resp, nil
}

// zhanLingExpStorer ports ZhanLingExpStorer (ItemType.ZHAN_LING_EXP kind 80).
type zhanLingExpStorer struct{}

func (zhanLingExpStorer) kind() int32     { return design.ItemKindZhanLingExp }
func (zhanLingExpStorer) lackCode() int32 { return bizerr.RequestFailed }
func (zhanLingExpStorer) getCount(ctx context.Context, s *Service, pid int64, thingID int32) (int64, error) {
	itemCfg := s.tables.Item.Get(thingID)
	if itemCfg == nil {
		return 0, bizerr.New(bizerr.DesignNotFound)
	}
	row, err := s.getZhanLingExpEntity(ctx, pid, itemCfg.KindParam)
	if err != nil {
		return 0, err
	}
	return row.Exp, nil
}
func (zhanLingExpStorer) doAdd(ctx context.Context, s *Service, pid int64, items []design.Item, _ int32, _ string) ([]thingDetail, error) {
	for _, it := range items {
		itemCfg := s.tables.Item.Get(it.Item)
		if itemCfg == nil {
			return nil, bizerr.New(bizerr.DesignNotFound)
		}
		running, err := s.promotionIsRunning(ctx, int32(s.cfg.GameServerID), itemCfg.KindParam)
		if err != nil {
			return nil, err
		}
		if !running {
			continue
		}
		row, err := s.getZhanLingExpEntity(ctx, pid, itemCfg.KindParam)
		if err != nil {
			return nil, err
		}
		row.Exp += it.Num
		cfg := s.tables.ZhanLingExp.FindInActivityIdLevelIndex(row.TypeID, row.Level+1)
		for cfg != nil && row.Exp >= cfg.NeedExp {
			row.Exp -= cfg.NeedExp
			row.Level++
			cfg = s.tables.ZhanLingExp.FindInActivityIdLevelIndex(row.TypeID, row.Level+1)
		}
		if err := s.zhanLingExp.Update(ctx, row); err != nil {
			return nil, err
		}
	}
	return detailsFromItems(items), nil
}
func (zhanLingExpStorer) doCost(_ context.Context, _ *Service, _ int64, _ []design.Item) ([]thingDetail, error) {
	return nil, fmt.Errorf("exp thing 战令经验 can't cost")
}

// zhanLingExpPromotionService ports ZhanLingExpPromotionService (logic 1001).
type zhanLingExpPromotionService struct{}

func (zhanLingExpPromotionService) promotionLogicType() int32 { return PromotionLogicZhanLingExp }
func (zhanLingExpPromotionService) whenStart(_ context.Context, _ *Service, _ *store.PromotionControl) error {
	return nil
}
func (zhanLingExpPromotionService) whenStill(_ context.Context, _ *Service, _ *store.PromotionControl) error {
	return nil
}
func (zhanLingExpPromotionService) whenEnd(_ context.Context, _ *Service, _ *store.PromotionControl) error {
	return nil
}
func (zhanLingExpPromotionService) handlePromotionEnd(_ context.Context, _ *Service, _ int64, _ *store.PromotionControl) error {
	return nil
}
func (zhanLingExpPromotionService) showLoginRedPoint(ctx context.Context, s *Service, pid int64, typeID int32) (bool, error) {
	row, err := s.getZhanLingExpEntity(ctx, pid, typeID)
	if err != nil {
		return false, err
	}
	if row.Level > row.FreeRewardLv {
		return true, nil
	}
	if row.BuyPremium && row.Level > row.PremiumRewardLv {
		return true, nil
	}
	return false, nil
}

// rechargeZhanLingExpOrdering ports ZhanLingExpRechargeService (productType 13).
type rechargeZhanLingExpOrdering struct{}

func (rechargeZhanLingExpOrdering) productType() int32 { return RechargeProductTypeZhanLingExp }

func (rechargeZhanLingExpOrdering) checkOrdering(ctx context.Context, s *Service, pid int64, cfg *design.RechargeProductRow, productData string) error {
	activityID, err := strconv.Atoi(strings.TrimSpace(cfg.ProductParam))
	if err != nil {
		return bizerr.New(bizerr.RequestFailed)
	}
	if err := s.assertPromotionRunning(ctx, int32(s.cfg.GameServerID), int32(activityID)); err != nil {
		return err
	}
	row, err := s.getZhanLingExpEntity(ctx, pid, int32(activityID))
	if err != nil {
		return err
	}
	if row.BuyPremium {
		return bizerr.New(bizerr.ZLBuyHigh)
	}
	return nil
}

func (rechargeZhanLingExpOrdering) buySuccess(ctx context.Context, s *Service, pid int64, recharge *store.Recharge, outRewards *[]design.Item) error {
	productCfg := s.tables.RechargeProduct.Get(recharge.ProductID)
	if productCfg == nil {
		return bizerr.New(bizerr.DesignNotFound)
	}
	activityID, err := strconv.Atoi(strings.TrimSpace(productCfg.ProductParam))
	if err != nil {
		return bizerr.New(bizerr.RequestFailed)
	}
	tmpl := s.tables.ActiveTemplate.Get(int32(activityID))
	if tmpl == nil {
		return bizerr.New(bizerr.DesignNotFound)
	}
	if len(tmpl.OpenParams) < 2 {
		return errors.New("active template openParams length < 2")
	}
	upLevel := tmpl.OpenParams[1]
	row, err := s.getZhanLingExpEntity(ctx, pid, int32(activityID))
	if err != nil {
		return err
	}
	var addLevel int32
	for i := int32(1); i <= upLevel; i++ {
		cfg := s.tables.ZhanLingExp.FindInActivityIdLevelIndex(int32(activityID), row.Level+i)
		if cfg == nil {
			break
		}
		addLevel = i
	}
	row.Level += addLevel
	row.BuyPremium = true
	rewardList := s.takeZhanLingExpRewardsAndMark(row)
	if outRewards != nil {
		*outRewards = append(*outRewards, rewardList...)
	}
	if err := s.zhanLingExp.Update(ctx, row); err != nil {
		return err
	}
	s.pushToPlayer(pid, &pb.ZhanLingExpRechargeMessage{
		TypeId:          row.TypeID,
		Level:           row.Level,
		FreeRewardLv:    row.FreeRewardLv,
		PremiumRewardLv: row.PremiumRewardLv,
	})
	return nil
}

func (rechargeZhanLingExpOrdering) afterAnyBuySuccess(_ context.Context, _ *Service, _ int64, _ *store.Recharge) error {
	return nil
}
