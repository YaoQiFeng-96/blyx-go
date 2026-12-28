package game

import (
	"context"
	"fmt"
	"math"
	"strconv"

	pb "github.com/YaoQiFeng-96/blyx-go/gen/pb"
	"github.com/YaoQiFeng-96/blyx-go/internal/bizerr"
	"github.com/YaoQiFeng-96/blyx-go/internal/design"
)

// ---------- GiftGroupCache helpers ----------

// giftGroupRewardByGiftID ports GiftGroupCache.getRewardByGiftId(level, type,
// groupId): type must be 1, rows of (type, groupId) are scanned in file order
// and the last row with level <= player level wins (break on first higher
// level); result = fixationReward + optional randomIn10000Ratio pick.
func (s *Service) giftGroupRewardByGiftID(level, typeID, groupID int32) ([]design.Item, error) {
	if typeID != 1 {
		return nil, bizerr.New(bizerr.BagGiftConfigError)
	}
	rows, ok := s.tables.GiftGroup.InTypeGroupID(typeID, groupID)
	if !ok {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	var group *design.GiftGroupRow
	for _, g := range rows {
		if g.Level > level {
			break
		}
		group = g
	}
	if group == nil {
		return nil, bizerr.New(bizerr.BagGiftConfigError)
	}
	rewards := make([]design.Item, 0, len(group.FixationReward)+1)
	rewards = append(rewards, group.FixationReward...)
	if len(group.RandomReward) > 0 {
		if ri := randomPackItem(group.RandomReward); ri != nil {
			rewards = append(rewards, design.Item{Item: ri.Item, Num: ri.Num})
		}
	}
	return rewards, nil
}

func (s *Service) playerLevel(ctx context.Context, pid int64) (int32, error) {
	p, err := s.players.GetByID(ctx, pid)
	if err != nil {
		return 0, err
	}
	if p == nil {
		return 0, bizerr.New(bizerr.PlayerNotExist, fmt.Sprint(pid))
	}
	return p.Level, nil
}

// ---------- BagHandler.useItem (500003) ----------

// BagUseItem ports BagHandler.useItem: dispatches on Item.useType
// (1 RANDOM_ITEM, 2 OPTIONAL_ITEM); other types return BAG_ITEM_CANT_USE.
func (s *Service) BagUseItem(ctx context.Context, pid int64, itemID int32, num int64, option int32) (*pb.BagUseItemResponse, error) {
	cfg := s.tables.Item.Get(itemID)
	if cfg == nil {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	var err error
	switch cfg.UseType {
	case 1: // UseItemType.RANDOM_ITEM
		err = s.useRandomGift(ctx, pid, cfg, num)
	case 2: // UseItemType.OPTIONAL_ITEM
		err = s.useOptionalGift(ctx, pid, cfg, num, option)
	default:
		return nil, bizerr.New(bizerr.BagItemCantUse)
	}
	if err != nil {
		return nil, err
	}
	return &pb.BagUseItemResponse{}, nil
}

// useRandomGift ports RandomGiftService.use: giftId = parseInt(useData), build
// num rounds of GiftGroup rewards, cost the gift item, then ThingAdd rewards.
func (s *Service) useRandomGift(ctx context.Context, pid int64, cfg *design.ItemRow, num int64) error {
	giftID, err := strconv.Atoi(cfg.UseData)
	if err != nil {
		return fmt.Errorf("item %d useData %q invalid: %w", cfg.ID, cfg.UseData, err)
	}
	level, err := s.playerLevel(ctx, pid)
	if err != nil {
		return err
	}
	var rewards []design.Item
	for i := int64(0); i < num; i++ {
		list, err := s.giftGroupRewardByGiftID(level, cfg.UseType, int32(giftID))
		if err != nil {
			return err
		}
		rewards = append(rewards, list...)
	}
	if _, err := s.ThingCost(ctx, pid, []design.Item{{Item: cfg.ID, Num: num}}, NoticeSilent); err != nil {
		return err
	}
	_, err = s.ThingAddCause(ctx, pid, rewards, NoticeNormal, GameCauseBagRandomUse, "")
	return err
}

// useOptionalGift ports OptionalTypeService.use: useData = groupId, pick the
// last GiftGroup row of (useType, groupId) with level <= player level, find
// the optionReward entry matching option, multiply by num as int, cost and add.
func (s *Service) useOptionalGift(ctx context.Context, pid int64, cfg *design.ItemRow, num int64, option int32) error {
	groupID, err := strconv.Atoi(cfg.UseData)
	if err != nil {
		return fmt.Errorf("item %d useData %q invalid: %w", cfg.ID, cfg.UseData, err)
	}
	level, err := s.playerLevel(ctx, pid)
	if err != nil {
		return err
	}
	rows, ok := s.tables.GiftGroup.InTypeGroupID(cfg.UseType, int32(groupID))
	if !ok {
		return bizerr.New(bizerr.DesignNotFound)
	}
	var group *design.GiftGroupRow
	for _, g := range rows {
		if g.Level > level {
			break
		}
		group = g
	}
	if group == nil {
		return bizerr.New(bizerr.BagGiftConfigError)
	}
	var chosen *design.Item
	for i := range group.OptionReward {
		if group.OptionReward[i].Item == option {
			chosen = &group.OptionReward[i]
			break
		}
	}
	if chosen == nil {
		return bizerr.New(bizerr.BagGiftConfigError)
	}
	reward := design.Item{Item: chosen.Item, Num: multiplyRewardInt(chosen.Num, int64(int32(num)))}
	if _, err := s.ThingCost(ctx, pid, []design.Item{{Item: cfg.ID, Num: num}}, NoticeSilent); err != nil {
		return err
	}
	_, err = s.ThingAddCause(ctx, pid, []design.Item{reward}, NoticeNormal, GameCauseBagOption, "")
	return err
}

// ---------- BagHandler.quickBuying (500004) ----------

// BagQuickBuying ports BagHandler.quickBuying: multiple = ceil(num / cfg.Num)
// in float32, cost = cfg.cost * multiple, reward = cfg.Num * multiple.
func (s *Service) BagQuickBuying(ctx context.Context, pid int64, itemID int32, num int64) (*pb.QuickBuyingResponse, error) {
	if num <= 0 {
		return nil, bizerr.New(bizerr.ErrorParam)
	}
	cfg := s.tables.QuickBuying.Get(itemID)
	if cfg == nil {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	multiple := int64(math.Ceil(float64(float32(num) / float32(cfg.Num))))
	costs := make([]design.Item, 0, len(cfg.Cost))
	for _, c := range cfg.Cost {
		costs = append(costs, design.Item{Item: c.Item, Num: c.Num * multiple})
	}
	if _, err := s.ThingCost(ctx, pid, costs, NoticeSilent); err != nil {
		return nil, err
	}
	reward := design.Item{Item: itemID, Num: cfg.Num * multiple}
	if _, err := s.ThingAddCause(ctx, pid, []design.Item{reward}, NoticeNormal, GameCauseBagQuickBuy, ""); err != nil {
		return nil, err
	}
	return &pb.QuickBuyingResponse{}, nil
}

// ---------- AutoUseItemStorer (kind 500) ----------

// autoUseGiftStorer ports AutoUseItemStorer: granting a kind-500 item expands
// it via GiftGroup(type 1, kindParam) once per unit and adds the real rewards
// with NoticeType.NO and remark "来自道具：<id>#<num>|...". The nested receipt
// (actual reward items) is returned so the outer ThingAdd pushes real rewards.
type autoUseGiftStorer struct{}

func (autoUseGiftStorer) kind() int32     { return design.ItemKindAutoUseGift }
func (autoUseGiftStorer) lackCode() int32 { return bizerr.BagItemLack }
func (autoUseGiftStorer) getCount(context.Context, *Service, int64, int32) (int64, error) {
	return 0, nil
}
func (autoUseGiftStorer) doAdd(ctx context.Context, s *Service, pid int64, items []design.Item, cause int32, _ string) ([]thingDetail, error) {
	level, err := s.playerLevel(ctx, pid)
	if err != nil {
		return nil, err
	}
	var rewardList []design.Item
	giftGroupRemark := "来自道具："
	for _, it := range items {
		cfg := s.tables.Item.Get(it.Item)
		if cfg == nil {
			return nil, bizerr.New(bizerr.DesignNotFound)
		}
		for i := int64(0); i < it.Num; i++ {
			list, err := s.giftGroupRewardByGiftID(level, 1, cfg.KindParam)
			if err != nil {
				return nil, err
			}
			rewardList = append(rewardList, list...)
		}
		giftGroupRemark += fmt.Sprintf("%d#%d|", it.Item, it.Num)
	}
	// Java: afterAdd(giftGroupReceipt, cause, "") writes item_log (not migrated).
	receipt, err := s.ThingAddCause(ctx, pid, rewardList, NoticeNo, cause, giftGroupRemark)
	if err != nil {
		return nil, err
	}
	return receipt.details, nil
}
func (autoUseGiftStorer) doCost(context.Context, *Service, int64, []design.Item) ([]thingDetail, error) {
	return nil, fmt.Errorf("auto use gift cannot be cost")
}
