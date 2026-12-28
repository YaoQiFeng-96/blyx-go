package game

import (
	"context"
	"encoding/json"
	"fmt"

	"google.golang.org/protobuf/proto"

	pb "github.com/YaoQiFeng-96/blyx-go/gen/pb"
	"github.com/YaoQiFeng-96/blyx-go/internal/bizerr"
	"github.com/YaoQiFeng-96/blyx-go/internal/design"
	"github.com/YaoQiFeng-96/blyx-go/internal/eventbus"
	"github.com/YaoQiFeng-96/blyx-go/internal/store"
)

// VipFuncType values (Java module.vip.constant.VipFuncType).
const (
	VipFuncMainlineGoldRate int32 = 101 // 野外挂机杀怪金币加成
	VipFuncMainlineExpRate  int32 = 102 // 野外挂机杀怪经验加成
	VipFuncGoldPigTime      int32 = 103 // 黄金猪副本挑战次数
	VipFuncRecruitAllTime   int32 = 104 // 招募一键全抽
	VipFuncOfflineHangTime  int32 = 105 // 开启离线挂机
	VipFuncADFreeTime       int32 = 106 // 免广告特权
	VipFuncDungeonAutoTime  int32 = 107 // 挑战副本自动战斗
	VipFuncDungeonNextTime  int32 = 108 // 秘境连续挑战
	VipFuncArenaTime        int32 = 109 // 竞技场挑战次数
	VipFuncHomeWoodRate     int32 = 110 // 主城木场生产加成
	VipFuncHomeMineRate     int32 = 111 // 主城矿脉生产加成
	VipFuncHomeGoldRate     int32 = 112 // 主城钱庄生产加成
)

// vipItemDiamond is ItemType.DIAMOND.getThingId() (CostThing.of(ItemType.DIAMOND, ...)).
const vipItemDiamond int32 = 2

// getVipEntity ports VipService.getEntity (OneToOneService): load the
// privilege_boost row, inserting an empty one when missing (Java
// createWhenNull + insert).
func (s *Service) getVipEntity(ctx context.Context, pid int64) (*store.PrivilegeBoost, error) {
	row, err := s.privilegeBoosts.Get(ctx, pid)
	if err != nil {
		return nil, err
	}
	if row != nil {
		return row, nil
	}
	row = &store.PrivilegeBoost{Pid: pid, PrivilegeListJSON: "[]", VipGiftJSON: "[]"}
	if err := s.privilegeBoosts.Insert(ctx, row); err != nil {
		if !store.IsDuplicateKey(err) {
			return nil, err
		}
		return s.privilegeBoosts.Get(ctx, pid)
	}
	return row, nil
}

// decodeVipIntList decodes a List<Integer> JSON column ("[]", "[1,2]").
func decodeVipIntList(raw string) []int32 {
	out := []int32{}
	if raw == "" {
		return out
	}
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		return []int32{}
	}
	if out == nil {
		return []int32{}
	}
	return out
}

// PushVip ports VipHandler.pushInfo (DETAIL priority): VipInfoResponse with
// the opened privilege list, the bought level gifts, and boosts from the VIP
// level config privilege followed by every opened privilege config.
func (s *Service) PushVip(ctx context.Context, playerID int64) (proto.Message, error) {
	vip, err := s.getVipEntity(ctx, playerID)
	if err != nil {
		return nil, err
	}
	privilegeIDs := decodeVipIntList(vip.PrivilegeListJSON)
	resp := &pb.VipInfoResponse{
		PrivilegeId:  privilegeIDs,
		VipLevelGift: decodeVipIntList(vip.VipGiftJSON),
	}
	p, err := s.players.GetByID(ctx, playerID)
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, bizerr.New(bizerr.PlayerNotExist, fmt.Sprint(playerID))
	}
	vipCfg := s.tables.Vip.Get(p.VipLevel)
	if vipCfg == nil {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	for _, kv := range vipCfg.Privilege {
		resp.Boosts = append(resp.Boosts, &pb.PbKeyV{Key: kv.Key, Value: int32(kv.Value)})
	}
	for _, privilegeID := range privilegeIDs {
		cfg := s.tables.PrivilegeBoost.Get(privilegeID)
		if cfg == nil {
			return nil, bizerr.New(bizerr.DesignNotFound)
		}
		for _, kv := range cfg.Privilege {
			resp.Boosts = append(resp.Boosts, &pb.PbKeyV{Key: kv.Key, Value: int32(kv.Value)})
		}
	}
	return resp, nil
}

// VipBuyGift ports VipHandler.buyVipGift: level must be reached
// (VIP_LEVEL_NOT_ENOUGH), gift must not be bought yet (VIP_GIFT_ALREADY_BOUGHT),
// cost DIAMOND currentPrice (GameCause.VIP_BUY_LEVEL_GIFT, silent push), record
// the bought level then grant the rewards (NORMAL push).
func (s *Service) VipBuyGift(ctx context.Context, pid int64, level int32) (*pb.VipBuyGiftResponse, error) {
	p, err := s.players.GetByID(ctx, pid)
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, bizerr.New(bizerr.PlayerNotExist, fmt.Sprint(pid))
	}
	if p.VipLevel < level {
		return nil, bizerr.New(bizerr.VipLevelNotEnough)
	}
	vip, err := s.getVipEntity(ctx, pid)
	if err != nil {
		return nil, err
	}
	gift := decodeVipIntList(vip.VipGiftJSON)
	for _, g := range gift {
		if g == level {
			return nil, bizerr.New(bizerr.VipGiftAlreadyBought)
		}
	}
	cfg := s.tables.Vip.Get(level)
	if cfg == nil {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	if _, err := s.ThingCost(ctx, pid, []design.Item{{Item: vipItemDiamond, Num: int64(cfg.CurrentPrice)}}, NoticeSilent); err != nil {
		return nil, err
	}
	gift = append(gift, level)
	vip.VipGiftJSON = encodeJSON(gift, "[]")
	if err := s.privilegeBoosts.Update(ctx, vip); err != nil {
		return nil, err
	}
	if _, err := s.ThingAddCause(ctx, pid, cfg.Rewards, NoticeNormal, GameCauseVipBuyLevelGift, ""); err != nil {
		return nil, err
	}
	return &pb.VipBuyGiftResponse{VipLevel: level}, nil
}

// vipBoostRate ports VipService.boostRate: returns the boost ratio (sum of
// matching Keyv values / 10000) for a VipFuncType from the player's VIP level
// config privilege plus every opened privilege config. When the boost type
// config has a non-empty path and does not contain causeCode the rate is 0
// (checked before loading the player/VIP configs, like Java).
func (s *Service) vipBoostRate(ctx context.Context, pid int64, funcType int32, causeCode int32) (float32, error) {
	typeCfg := s.tables.PrivilegeBoostType.Get(funcType)
	if typeCfg == nil {
		return 0, nil
	}
	if len(typeCfg.Path) > 0 && !contains32(typeCfg.Path, causeCode) {
		return 0, nil
	}
	boost, err := s.vipBoostSum(ctx, pid, funcType)
	if err != nil {
		return 0, err
	}
	return float32(boost) / 10000.0, nil
}

// vipBoostTimes ports VipService.boostTimes: sum of matching Keyv values
// (used as a count, no path filter).
func (s *Service) vipBoostTimes(ctx context.Context, pid int64, funcType int32) (int32, error) {
	boost, err := s.vipBoostSum(ctx, pid, funcType)
	if err != nil {
		return 0, err
	}
	return int32(boost), nil
}

// vipBoostSum is the shared Keyv summation of boostRate/boostTimes: VIP level
// config privilege + every opened privilege config. Missing Vip or
// PrivilegeBoost rows fail with DESIGN_NOT_FOUND like Java getOrThrow.
func (s *Service) vipBoostSum(ctx context.Context, pid int64, funcType int32) (int64, error) {
	p, err := s.players.GetByID(ctx, pid)
	if err != nil {
		return 0, err
	}
	if p == nil {
		return 0, bizerr.New(bizerr.PlayerNotExist, fmt.Sprint(pid))
	}
	vipCfg := s.tables.Vip.Get(p.VipLevel)
	if vipCfg == nil {
		return 0, bizerr.New(bizerr.DesignNotFound)
	}
	var boost int64
	for _, kv := range vipCfg.Privilege {
		if kv.Key == funcType {
			boost += kv.Value
		}
	}
	vip, err := s.getVipEntity(ctx, pid)
	if err != nil {
		return 0, err
	}
	for _, privilegeID := range decodeVipIntList(vip.PrivilegeListJSON) {
		cfg := s.tables.PrivilegeBoost.Get(privilegeID)
		if cfg == nil {
			return 0, bizerr.New(bizerr.DesignNotFound)
		}
		for _, kv := range cfg.Privilege {
			if kv.Key == funcType {
				boost += kv.Value
			}
		}
	}
	return boost, nil
}

// vipExpStorer ports PlayerVipExpStorer (ItemType.VIP, thing id 7): adds VIP
// exp to player.vip_exp, levels up against Vip.csv (level 0 needExp 60, ...),
// posts PlayerVipUpLevelEvent (XianShiLiBao ALL listener). The player_exp_log
// audit row is not migrated (like the other exp log).
type vipExpStorer struct{}

func (vipExpStorer) kind() int32     { return design.ItemKindVIP }
func (vipExpStorer) lackCode() int32 { return bizerr.RequestFailed }
func (vipExpStorer) getCount(ctx context.Context, s *Service, pid int64, _ int32) (int64, error) {
	p, err := s.players.GetByID(ctx, pid)
	if err != nil || p == nil {
		return 0, err
	}
	return p.VipExp, nil
}
func (vipExpStorer) doCost(ctx context.Context, s *Service, pid int64, items []design.Item) ([]thingDetail, error) {
	// Java: throw new UnsupportedOperationException("exp thing VIP经验 can't cost")
	return nil, fmt.Errorf("vip exp cannot be cost")
}
func (vipExpStorer) doAdd(ctx context.Context, s *Service, pid int64, items []design.Item, _ int32, _ string) ([]thingDetail, error) {
	var total int64
	for _, it := range items {
		total += it.Num
	}
	p, err := s.players.GetByID(ctx, pid)
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, bizerr.New(bizerr.PlayerNotExist, fmt.Sprint(pid))
	}
	oldLevel := p.VipLevel
	p.VipExp += total
	levelUp := false
	for cfg := s.tables.Vip.Get(p.VipLevel); cfg != nil && cfg.NeedExp > 0 && p.VipExp >= cfg.NeedExp; cfg = s.tables.Vip.Get(p.VipLevel) {
		p.VipLevel++
		p.VipExp -= cfg.NeedExp
		levelUp = true
	}
	if err := s.players.Update(ctx, p); err != nil {
		return nil, err
	}
	if !levelUp {
		return []thingDetail{{ThingID: 7, Num: total}}, nil
	}
	pbVipExp := &pb.PbPlayerVipExp{OldLevel: oldLevel, NewLevel: p.VipLevel, CurrExp: p.VipExp}
	eventbus.Post(ctx, s.events, PlayerVipUpLevelEvent{Player: p})
	extra, _ := proto.Marshal(pbVipExp)
	return []thingDetail{{ThingID: 7, Num: total, Extra: extra}}, nil
}
