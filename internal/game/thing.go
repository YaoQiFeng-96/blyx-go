package game

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"sort"
	"time"

	"google.golang.org/protobuf/proto"

	pb "github.com/YaoQiFeng-96/blyx-go/gen/pb"
	"github.com/YaoQiFeng-96/blyx-go/internal/bizerr"
	"github.com/YaoQiFeng-96/blyx-go/internal/design"
	"github.com/YaoQiFeng-96/blyx-go/internal/eventbus"
	"github.com/YaoQiFeng-96/blyx-go/internal/store"
)

// NoticeType values (org.gaming.prefab.thing.NoticeType).
const (
	NoticeNo     int32 = 0 // 不做推送
	NoticeSilent int32 = 1 // 静默更新
	NoticeNormal int32 = 2 // 弹窗展示
	NoticeTips   int32 = 3 // 飘字展示
)

// thingDetail is one line of a reward/cost receipt (Java RewardReceipt.RewardDetail).
type thingDetail struct {
	ThingID int32
	Num     int64
	Extra   []byte // proto-encoded extra (e.g. PbHero for hero rewards)
}

type thingReceipt struct {
	details []thingDetail
}

// thingStorer ports org.gaming.prefab.thing.ThingStorer. Storers are looked up
// by the item's kind (ItemType.getType()).
type thingStorer interface {
	kind() int32
	lackCode() int32
	getCount(ctx context.Context, s *Service, pid int64, thingID int32) (int64, error)
	doAdd(ctx context.Context, s *Service, pid int64, items []design.Item, cause int32, remark string) ([]thingDetail, error)
	doCost(ctx context.Context, s *Service, pid int64, items []design.Item) ([]thingDetail, error)
}

// registerStorers wires the storers ported so far. Kinds whose modules are
// not migrated yet have no storer and fail with an explicit error.
func (s *Service) registerStorers() {
	s.storers = map[int32]thingStorer{}
	for _, st := range []thingStorer{
		goldStorer{},
		diamondStorer{},
		expStorer{},
		vipExpStorer{},
		homeResourceStorer{itemKind: design.ItemKindWood, lack: bizerr.WoodLack, thingID: 4, field: homeWood, limit: func(c *design.HomeStoreHouseRow) int64 { return c.Wood }},
		homeResourceStorer{itemKind: design.ItemKindMeat, lack: bizerr.MeatLack, thingID: 5, field: homeMeat, limit: func(c *design.HomeStoreHouseRow) int64 { return c.Meat }},
		homeResourceStorer{itemKind: design.ItemKindMine, lack: bizerr.MineLack, thingID: 6, field: homeMine, limit: func(c *design.HomeStoreHouseRow) int64 { return c.Mine }},
		dayPointStorer{},
		weekPointStorer{},
		achievementPointStorer{},
		recruitPointStorer{},
		villagePointStorer{},
		purgatoryPointStorer{},
		heroStorer{},
		itemStorer{},
		equipStorer{},
		evilCatalogStorer{},
		autoUseGiftStorer{},
		evilSpeedUpStorer{},
		zhanLingExpStorer{},
	} {
		s.storers[st.kind()] = st
	}
}

func (s *Service) storer(kind int32) thingStorer {
	if s.storers == nil {
		return nil
	}
	return s.storers[kind]
}

// mergeItems ports ThingUtil.mergeReward/mergeCost: merge by item id,
// preserving first-seen order.
func mergeItems(items []design.Item) []design.Item {
	out := make([]design.Item, 0, len(items))
	idx := map[int32]int{}
	for _, it := range items {
		if i, ok := idx[it.Item]; ok {
			out[i].Num += it.Num
			continue
		}
		idx[it.Item] = len(out)
		out = append(out, it)
	}
	return out
}

func detailsFromItems(items []design.Item) []thingDetail {
	out := make([]thingDetail, 0, len(items))
	for _, it := range items {
		out = append(out, thingDetail{ThingID: it.Item, Num: it.Num})
	}
	return out
}

type thingGroup struct {
	st    thingStorer
	items []design.Item
}

// groupThings ports AbstractThingService.groupingThingByType.
func (s *Service) groupThings(items []design.Item) ([]*thingGroup, error) {
	var groups []*thingGroup
	byKind := map[int32]*thingGroup{}
	for _, it := range items {
		row := s.tables.Item.Get(it.Item)
		if row == nil {
			return nil, bizerr.New(bizerr.DesignNotFound)
		}
		st := s.storer(row.Kind)
		if st == nil {
			return nil, fmt.Errorf("storer for item kind %d (item %d) is not migrated yet", row.Kind, it.Item)
		}
		g := byKind[row.Kind]
		if g == nil {
			g = &thingGroup{st: st}
			byKind[row.Kind] = g
			groups = append(groups, g)
		}
		g.items = append(g.items, it)
	}
	return groups, nil
}

// ThingAdd ports ThingService.add: grants items/resources to a player and
// pushes ThingChangeMessage when noticeType != NO.
func (s *Service) ThingAdd(ctx context.Context, pid int64, items []design.Item, notice int32) (*thingReceipt, error) {
	return s.ThingAddCause(ctx, pid, items, notice, 0, "")
}

// ThingAddCause ports ThingService.add with an explicit GameCause/remark (used
// by storers that write audit logs, e.g. EquipStorer → equip_log).
func (s *Service) ThingAddCause(ctx context.Context, pid int64, items []design.Item, notice int32, cause int32, remark string) (*thingReceipt, error) {
	if len(items) == 0 {
		return &thingReceipt{}, nil
	}
	merged := mergeItems(items)
	for _, it := range merged {
		if it.Num <= 0 {
			return nil, fmt.Errorf("物品数量必须大于0，实际：%d", it.Num)
		}
	}
	groups, err := s.groupThings(merged)
	if err != nil {
		return nil, err
	}
	receipt := &thingReceipt{}
	for _, g := range groups {
		details, err := g.st.doAdd(ctx, s, pid, g.items, cause, remark)
		if err != nil {
			return nil, err
		}
		receipt.details = append(receipt.details, details...)
	}
	// addFinished: ThingChangeMessage(500002) 推送
	if notice != NoticeNo && len(receipt.details) > 0 {
		msg := &pb.ThingChangeMessage{ShowType: notice}
		for _, d := range receipt.details {
			msg.Things = append(msg.Things, &pb.PbThing{Identity: d.ThingID, Num: d.Num, Data: d.Extra})
		}
		s.pushToPlayer(pid, msg)
	}
	return receipt, nil
}

// thingTryAdder is implemented by storers that override ThingStorer.tryAdd
// (Java EquipStorer.tryAdd); the default for other storers is "accept".
type thingTryAdder interface {
	tryAdd(ctx context.Context, s *Service, pid int64, items []design.Item) (bool, error)
}

// ThingTryAdd ports ThingService.tryAdd: merges and groups the items, validates
// positive counts (prepareAdd) and asks each group's storer whether it can
// accept them. Storers without a tryAdd override always accept.
func (s *Service) ThingTryAdd(ctx context.Context, pid int64, items []design.Item) (bool, error) {
	if len(items) == 0 {
		return true, nil
	}
	merged := mergeItems(items)
	for _, it := range merged {
		if it.Num <= 0 {
			return false, fmt.Errorf("物品数量必须大于0，实际：%d", it.Num)
		}
	}
	groups, err := s.groupThings(merged)
	if err != nil {
		return false, err
	}
	for _, g := range groups {
		if ta, ok := g.st.(thingTryAdder); ok {
			accept, err := ta.tryAdd(ctx, s, pid, g.items)
			if err != nil {
				return false, err
			}
			if !accept {
				return false, nil
			}
		}
	}
	return true, nil
}

// thingCauseCoster is implemented by storers that write audit logs needing the
// GameCause/remark of the cost (Java NumberThingStorer.afterCost).
type thingCauseCoster interface {
	doCostCause(ctx context.Context, s *Service, pid int64, items []design.Item, cause int32, remark string) ([]thingDetail, error)
}

// ThingCost ports ThingService.cost: checks every group has enough first
// (prepareCost), then deducts, pushing ThingChangeMessage (SLIENT).
func (s *Service) ThingCost(ctx context.Context, pid int64, items []design.Item, notice int32) (*thingReceipt, error) {
	return s.ThingCostCause(ctx, pid, items, notice, 0, "")
}

// ThingCostCause ports ThingService.cost(ownerId, costThings, cause, remark):
// storers that implement thingCauseCoster receive the cause/remark so their
// audit logs carry the game cause.
func (s *Service) ThingCostCause(ctx context.Context, pid int64, items []design.Item, notice int32, cause int32, remark string) (*thingReceipt, error) {
	if len(items) == 0 {
		return &thingReceipt{}, nil
	}
	merged := mergeItems(items)
	for _, it := range merged {
		if it.Num <= 0 {
			return nil, fmt.Errorf("物品数量必须大于0，实际：%d", it.Num)
		}
	}
	groups, err := s.groupThings(merged)
	if err != nil {
		return nil, err
	}
	// prepareCost
	for _, g := range groups {
		for _, it := range g.items {
			cnt, err := g.st.getCount(ctx, s, pid, it.Item)
			if err != nil {
				return nil, err
			}
			if cnt-it.Num < 0 {
				return nil, bizerr.New(g.st.lackCode())
			}
		}
	}
	receipt := &thingReceipt{}
	for _, g := range groups {
		var details []thingDetail
		var err error
		if cc, ok := g.st.(thingCauseCoster); ok {
			details, err = cc.doCostCause(ctx, s, pid, g.items, cause, remark)
		} else {
			details, err = g.st.doCost(ctx, s, pid, g.items)
		}
		if err != nil {
			return nil, err
		}
		receipt.details = append(receipt.details, details...)
	}
	if notice != NoticeNo && len(receipt.details) > 0 {
		msg := &pb.ThingChangeMessage{ShowType: notice}
		for _, d := range receipt.details {
			msg.Things = append(msg.Things, &pb.PbThing{Identity: d.ThingID, Num: -d.Num})
		}
		s.pushToPlayer(pid, msg)
	}
	return receipt, nil
}

// ThingEnough ports ThingService.isEnough: true when every item can be paid.
func (s *Service) ThingEnough(ctx context.Context, pid int64, items []design.Item) (bool, error) {
	if len(items) == 0 {
		return true, nil
	}
	merged := mergeItems(items)
	groups, err := s.groupThings(merged)
	if err != nil {
		return false, err
	}
	for _, g := range groups {
		for _, it := range g.items {
			cnt, err := g.st.getCount(ctx, s, pid, it.Item)
			if err != nil {
				return false, err
			}
			if cnt < it.Num {
				return false, nil
			}
		}
	}
	return true, nil
}

// ThingCount returns the current count of one item via its storer (Java
// thingService.getStorer(...).getCount).
func (s *Service) ThingCount(ctx context.Context, pid int64, itemID int32) (int64, error) {
	row := s.tables.Item.Get(itemID)
	if row == nil {
		return 0, bizerr.New(bizerr.DesignNotFound)
	}
	st := s.storer(row.Kind)
	if st == nil {
		return 0, fmt.Errorf("storer for item kind %d (item %d) is not migrated yet", row.Kind, itemID)
	}
	return st.getCount(ctx, s, pid, itemID)
}

// playerPushFunc delivers an async push to an online player (Java
// playerContextManager.push); wired by cmd/gameserver to the gateway.
type playerPushFunc func(playerID int64, msg proto.Message)

// SetPusher registers the async push hook.
func (s *Service) SetPusher(fn playerPushFunc) { s.outerPush = fn }

// pushToPlayer delivers an async push to an online player; no-op when the
// player is offline or no hook is installed.
func (s *Service) pushToPlayer(pid int64, msg proto.Message) {
	if s.outerPush != nil {
		s.outerPush(pid, msg)
	}
}

// ---------- numeric resource storers ----------

// goldStorer ports GoldStorer: adds gold with the VIP MAINLINE_GOLD_RATE boost
// ((long)(total * (1 + boostRate))); the receipt keeps the original unboosted
// reward items (Java RewardReceipt(rewardThings)).
type goldStorer struct{}

func (goldStorer) kind() int32     { return design.ItemKindGold }
func (goldStorer) lackCode() int32 { return bizerr.GoldLack }
func (goldStorer) getCount(ctx context.Context, s *Service, pid int64, _ int32) (int64, error) {
	p, err := s.players.GetByID(ctx, pid)
	if err != nil || p == nil {
		return 0, err
	}
	return p.Gold, nil
}
func (goldStorer) doAdd(ctx context.Context, s *Service, pid int64, items []design.Item, cause int32, _ string) ([]thingDetail, error) {
	var total int64
	for _, it := range items {
		total += it.Num
	}
	rate, err := s.vipBoostRate(ctx, pid, VipFuncMainlineGoldRate, cause)
	if err != nil {
		return nil, err
	}
	total = int64(float32(total) * (1 + rate))
	p, err := s.players.GetByID(ctx, pid)
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, bizerr.New(bizerr.PlayerNotExist, fmt.Sprint(pid))
	}
	p.Gold += total
	if err := s.players.Update(ctx, p); err != nil {
		return nil, err
	}
	s.reportPlayer(p)
	return detailsFromItems(items), nil
}
func (goldStorer) doCost(ctx context.Context, s *Service, pid int64, items []design.Item) ([]thingDetail, error) {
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
	p.Gold -= total
	if err := s.players.Update(ctx, p); err != nil {
		return nil, err
	}
	s.reportPlayer(p)
	// CostGoldEvent (XianShiLiBao GOLD listener)
	eventbus.Post(ctx, s.events, CostGoldEvent{PlayerID: pid})
	return detailsFromItems(items), nil
}

// diamondStorer ports DiamondStorer.
type diamondStorer struct{}

func (diamondStorer) kind() int32     { return design.ItemKindDiamond }
func (diamondStorer) lackCode() int32 { return bizerr.DiamondLack }
func (diamondStorer) getCount(ctx context.Context, s *Service, pid int64, _ int32) (int64, error) {
	p, err := s.players.GetByID(ctx, pid)
	if err != nil || p == nil {
		return 0, err
	}
	return p.Diamond, nil
}
func (diamondStorer) doAdd(ctx context.Context, s *Service, pid int64, items []design.Item, _ int32, _ string) ([]thingDetail, error) {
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
	p.Diamond += total
	if err := s.players.Update(ctx, p); err != nil {
		return nil, err
	}
	s.reportPlayer(p)
	return detailsFromItems(items), nil
}
func (diamondStorer) doCost(ctx context.Context, s *Service, pid int64, items []design.Item) ([]thingDetail, error) {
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
	p.Diamond -= total
	if err := s.players.Update(ctx, p); err != nil {
		return nil, err
	}
	s.reportPlayer(p)
	return detailsFromItems(items), nil
}

// expStorer ports PlayerExpStorer (ItemType.EXP, thing id 3): adds player exp
// with the VIP MAINLINE_EXP_RATE boost ((long)(total * (1 + boostRate))),
// levels up against PlayerLevel.csv, opens new functions and posts
// PlayerUpLevelEvent (task ROLE_LEVEL). The receipt reports the boosted total.
type expStorer struct{}

func (expStorer) kind() int32     { return design.ItemKindExp }
func (expStorer) lackCode() int32 { return bizerr.RequestFailed }
func (expStorer) getCount(ctx context.Context, s *Service, pid int64, _ int32) (int64, error) {
	p, err := s.players.GetByID(ctx, pid)
	if err != nil || p == nil {
		return 0, err
	}
	return p.Exp, nil
}
func (expStorer) doCost(ctx context.Context, s *Service, pid int64, items []design.Item) ([]thingDetail, error) {
	// Java: throw new UnsupportedOperationException("不应该被调用的函数")
	return nil, fmt.Errorf("exp cannot be cost")
}
func (expStorer) doAdd(ctx context.Context, s *Service, pid int64, items []design.Item, cause int32, _ string) ([]thingDetail, error) {
	var total int64
	for _, it := range items {
		total += it.Num
	}
	rate, err := s.vipBoostRate(ctx, pid, VipFuncMainlineExpRate, cause)
	if err != nil {
		return nil, err
	}
	total = int64(float32(total) * (1 + rate))
	p, err := s.players.GetByID(ctx, pid)
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, bizerr.New(bizerr.PlayerNotExist, fmt.Sprint(pid))
	}
	oldLevel := p.Level
	p.Exp += total
	levelUp := false
	for cfg := s.tables.PlayerLevel.Get(p.Level); cfg != nil && cfg.Exp > 0 && p.Exp >= cfg.Exp; cfg = s.tables.PlayerLevel.Get(p.Level) {
		p.Level++
		p.Exp -= cfg.Exp
		levelUp = true
	}
	if err := s.players.Update(ctx, p); err != nil {
		return nil, err
	}
	if !levelUp {
		return []thingDetail{{ThingID: 3, Num: total}}, nil
	}
	pbExp := &pb.PbPlayerExp{OldLevel: oldLevel, NewLevel: p.Level, CurrExp: p.Exp}
	if d, err := s.loadOpenFunction(ctx, pid); err == nil {
		if ids, err := s.checkAndGetNewFunctions(ctx, pid, d); err == nil {
			pbExp.OpenFunctions = s.filterFunctionByDevice(p.LoginDeviceType, ids)
		} else {
			slog.Error("exp levelup open function check failed", "playerID", pid, "err", err)
		}
	} else {
		slog.Error("exp levelup load open function failed", "playerID", pid, "err", err)
	}
	s.reportPlayer(p)
	// PlayerUpLevelEvent (ITaskEvent ROLE_LEVEL; XianShiLiBao LEVEL listener)
	eventbus.Post(ctx, s.events, PlayerUpLevelEvent{Player: p})
	extra, _ := proto.Marshal(pbExp)
	return []thingDetail{{ThingID: 3, Num: total, Extra: extra}}, nil
}

// homeResourceStorer ports WoodStorer / MeatStorer / MineStorer.
type homeResourceStorer struct {
	itemKind int32
	lack     int32
	thingID  int32
	field    func(h *store.Home) *int64
	limit    func(c *design.HomeStoreHouseRow) int64
}

func homeWood(h *store.Home) *int64 { return &h.Wood }
func homeMeat(h *store.Home) *int64 { return &h.Meat }
func homeMine(h *store.Home) *int64 { return &h.Mine }

func (st homeResourceStorer) kind() int32     { return st.itemKind }
func (st homeResourceStorer) lackCode() int32 { return st.lack }
func (st homeResourceStorer) getCount(ctx context.Context, s *Service, pid int64, _ int32) (int64, error) {
	h, err := s.getHomeEntity(ctx, pid)
	if err != nil || h == nil {
		return 0, err
	}
	return *st.field(h), nil
}
func (st homeResourceStorer) doAdd(ctx context.Context, s *Service, pid int64, items []design.Item, cause int32, _ string) ([]thingDetail, error) {
	h, err := s.getHomeEntity(ctx, pid)
	if err != nil {
		return nil, err
	}
	var total int64
	for _, it := range items {
		total += it.Num
	}
	cur := st.field(h)
	cfg := s.tables.HomeStoreHouse.Get(h.StoreLv)
	if cfg == nil {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	// 高级特权(露营)增加的存储上限
	var addStoreLimit int64
	if mp, err := s.loadMainlinePlayer(ctx, pid); err == nil {
		if mp.row.Camping && mp.row.CampAdvEndTime > time.Now().UnixMilli() {
			addStoreLimit = s.tables.BattleConst.Int("camp_adv_store_up")
		}
	}
	limit := st.limit(cfg)
	if *cur >= limit+addStoreLimit {
		return nil, nil // RewardReceipt.EMPTY
	}
	if total > limit-*cur {
		total = limit - *cur
		// 溢出部分舍弃（Java 记入 receipt.remark，不推送）
	}
	*cur += total
	if err := s.homes.Update(ctx, h); err != nil {
		return nil, err
	}
	s.emitHomeChanged(ctx, pid, st.itemKind, *cur)
	return []thingDetail{{ThingID: st.thingID, Num: total}}, nil
}
func (st homeResourceStorer) doCost(ctx context.Context, s *Service, pid int64, items []design.Item) ([]thingDetail, error) {
	h, err := s.getHomeEntity(ctx, pid)
	if err != nil {
		return nil, err
	}
	cur := st.field(h)
	for _, it := range items {
		*cur -= it.Num
	}
	if err := s.homes.Update(ctx, h); err != nil {
		return nil, err
	}
	s.emitHomeChanged(ctx, pid, st.itemKind, *cur)
	return detailsFromItems(items), nil
}

// emitHomeChanged ports MeatStorer/WoodStorer/MineStorer posting
// MeatChangeEvent/WoodChangeEvent/MineChangeEvent (task type HAVE_*).
func (s *Service) emitHomeChanged(ctx context.Context, pid int64, itemKind int32, value int64) {
	switch itemKind {
	case design.ItemKindWood:
		s.emitTaskChanges(ctx, pid, []taskChange{taskChangeOf(TaskHaveWood, nil, value)})
	case design.ItemKindMeat:
		s.emitTaskChanges(ctx, pid, []taskChange{taskChangeOf(TaskHaveMeat, nil, value)})
	case design.ItemKindMine:
		s.emitTaskChanges(ctx, pid, []taskChange{taskChangeOf(TaskHaveMine, nil, value)})
	}
}

// ---------- hero storer ----------

// heroStorer ports HeroStorer: granting a hero identity unlocks the hero (or
// adds fragments when already owned).
type heroStorer struct{}

func (heroStorer) kind() int32     { return design.ItemKindHero }
func (heroStorer) lackCode() int32 { return bizerr.HeroFragmentLack }
func (heroStorer) getCount(ctx context.Context, s *Service, pid int64, thingID int32) (int64, error) {
	h, err := s.heroes.GetByPidAndIdentity(ctx, pid, thingID)
	if err != nil || h == nil {
		return 0, err
	}
	return h.Fragment, nil
}
func (heroStorer) doAdd(ctx context.Context, s *Service, pid int64, items []design.Item, _ int32, _ string) ([]thingDetail, error) {
	heroes, err := s.heroes.ListByPid(ctx, pid)
	if err != nil {
		return nil, err
	}
	heroMap := make(map[int32]*store.Hero, len(heroes))
	for _, h := range heroes {
		heroMap[h.Identity] = h
	}
	var receipt []thingDetail
	var inserts, updates []*store.Hero
	for _, it := range items {
		cfg := s.tables.HeroType.Get(it.Item)
		if cfg == nil {
			return nil, bizerr.New(bizerr.DesignNotFound)
		}
		h := heroMap[cfg.ID]
		if h == nil {
			h = &store.Hero{Pid: pid, Identity: cfg.ID, Name: cfg.Name, Level: 1}
			s.calculateAndSetAttr(ctx, h)
			h.Fragment += it.Num
			h.HisFragment += it.Num
			inserts = append(inserts, h)
			heroMap[cfg.ID] = h
			extra, _ := proto.Marshal(buildPbHero(h, true))
			receipt = append(receipt, thingDetail{ThingID: it.Item, Num: it.Num, Extra: extra})
		} else {
			h.Fragment += it.Num
			h.HisFragment += it.Num
			updates = append(updates, h)
			extra, _ := proto.Marshal(buildPbHero(h, false))
			receipt = append(receipt, thingDetail{ThingID: it.Item, Num: it.Num, Extra: extra})
		}
	}
	for _, h := range inserts {
		if err := s.heroes.Insert(ctx, h); err != nil {
			return nil, err
		}
	}
	for _, h := range updates {
		if err := s.heroes.Update(ctx, h); err != nil {
			return nil, err
		}
	}
	// GetNewHeroEvent (XianShiLiBao HERO_LEVEL listener)
	if len(inserts) > 0 {
		eventbus.Post(ctx, s.events, GetNewHeroEvent{PlayerID: pid, Heroes: inserts})
	}
	return receipt, nil
}
func (heroStorer) doCost(ctx context.Context, s *Service, pid int64, items []design.Item) ([]thingDetail, error) {
	heroes, err := s.heroes.ListByPid(ctx, pid)
	if err != nil {
		return nil, err
	}
	heroMap := make(map[int32]*store.Hero, len(heroes))
	for _, h := range heroes {
		heroMap[h.Identity] = h
	}
	for _, it := range items {
		h := heroMap[it.Item]
		if h == nil {
			return nil, bizerr.New(bizerr.HeroFragmentLack)
		}
		h.Fragment -= it.Num
		if err := s.heroes.Update(ctx, h); err != nil {
			return nil, err
		}
	}
	return detailsFromItems(items), nil
}

// ---------- bag item storer ----------

// itemGrid mirrors Java module.bag.struct.ItemGrid (bag.id_grid_map values).
type itemGrid struct {
	ItemID int32 `json:"itemId"`
	Num    int64 `json:"num"`
}

// getBagEntity ports BagService.getEntity/createWhenNull.
func (s *Service) getBagEntity(ctx context.Context, pid int64) (*store.Bag, error) {
	b, err := s.bags.Get(ctx, pid)
	if err != nil {
		return nil, err
	}
	if b != nil {
		b.IDGridMapJSON = jsonOr(b.IDGridMapJSON, "{}")
		return b, nil
	}
	b = &store.Bag{Pid: pid, IDGridMapJSON: "{}"}
	if err := s.bags.Insert(ctx, b); err != nil {
		if store.IsDuplicateKey(err) {
			return s.bags.Get(ctx, pid)
		}
		return nil, err
	}
	return b, nil
}

// itemStorer ports ItemStorer.
type itemStorer struct{}

func (itemStorer) kind() int32     { return design.ItemKindItem }
func (itemStorer) lackCode() int32 { return bizerr.BagItemLack }
func (itemStorer) getCount(ctx context.Context, s *Service, pid int64, thingID int32) (int64, error) {
	b, err := s.getBagEntity(ctx, pid)
	if err != nil || b == nil {
		return 0, err
	}
	grids := map[int32]*itemGrid{}
	_ = json.Unmarshal([]byte(b.IDGridMapJSON), &grids)
	if g := grids[thingID]; g != nil {
		return g.Num, nil
	}
	return 0, nil
}
func (itemStorer) doAdd(ctx context.Context, s *Service, pid int64, items []design.Item, _ int32, _ string) ([]thingDetail, error) {
	b, err := s.getBagEntity(ctx, pid)
	if err != nil {
		return nil, err
	}
	grids := map[int32]*itemGrid{}
	_ = json.Unmarshal([]byte(b.IDGridMapJSON), &grids)
	for _, it := range items {
		g := grids[it.Item]
		if g == nil {
			g = &itemGrid{ItemID: it.Item}
			grids[it.Item] = g
		}
		g.Num += it.Num
	}
	b.IDGridMapJSON = encodeJSON(grids, "{}")
	if err := s.bags.Update(ctx, b); err != nil {
		return nil, err
	}
	return detailsFromItems(items), nil
}
func (itemStorer) doCost(ctx context.Context, s *Service, pid int64, items []design.Item) ([]thingDetail, error) {
	b, err := s.getBagEntity(ctx, pid)
	if err != nil {
		return nil, err
	}
	grids := map[int32]*itemGrid{}
	_ = json.Unmarshal([]byte(b.IDGridMapJSON), &grids)
	for _, it := range items {
		if g := grids[it.Item]; g != nil {
			g.Num -= it.Num
			if g.Num <= 0 {
				delete(grids, it.Item)
			}
		}
	}
	b.IDGridMapJSON = encodeJSON(grids, "{}")
	if err := s.bags.Update(ctx, b); err != nil {
		return nil, err
	}
	return detailsFromItems(items), nil
}

// ---------- BagInfoResponse (DETAIL push) ----------

// resourceType is a numeric ItemType shown in BagInfoResponse.resources
// (Java ItemType enum with itemClass == NUMBER, in declaration order).
type resourceType struct {
	kind    int32
	thingID int32
}

var bagResourceTypes = []resourceType{
	{design.ItemKindGold, 1},
	{design.ItemKindDiamond, 2},
	{design.ItemKindWood, 4},
	{design.ItemKindMeat, 5},
	{design.ItemKindMine, 6},
	{design.ItemKindVIP, 7},
	{design.ItemKindRecruitPoint, 8},
	{design.ItemKindVillagePoint, 9},
	{design.ItemKindPurgatoryPoints, 10},
	{design.ItemKindDayPoint, 101},
	{design.ItemKindWeekPoint, 102},
	{design.ItemKindAchievementPoint, 103},
}

// resourceCount returns the current amount of a numeric resource kind
// (each storer's getCount). Points tables are read directly until their
// modules are migrated.
func (s *Service) resourceCount(ctx context.Context, pid int64, kind int32) int64 {
	if st := s.storer(kind); st != nil {
		v, err := st.getCount(ctx, s, pid, 0)
		if err != nil {
			slog.Warn("resource count failed", "kind", kind, "playerID", pid, "err", err)
			return 0
		}
		return v
	}
	var table, column string
	switch kind {
	case design.ItemKindVIP:
		p, err := s.players.GetByID(ctx, pid)
		if err != nil || p == nil {
			return 0
		}
		return p.VipExp
	case design.ItemKindRecruitPoint:
		table, column = "recruit", "points"
	case design.ItemKindVillagePoint:
		table, column = "village", "point"
	case design.ItemKindPurgatoryPoints:
		table, column = "purgatory", "points"
	case design.ItemKindDayPoint:
		table, column = "daily_task", "day_points"
	case design.ItemKindWeekPoint:
		table, column = "weekly_task", "week_points"
	case design.ItemKindAchievementPoint:
		table, column = "achievement", "point"
	default:
		return 0
	}
	v, err := s.resources.IntField(ctx, table, column, pid)
	if err != nil {
		slog.Warn("resource count failed", "kind", kind, "table", table, "playerID", pid, "err", err)
		return 0
	}
	return v
}

// PushBag ports BagHandler.pushInfo: BagInfoResponse with bag grids, numeric
// resources and equips.
func (s *Service) PushBag(ctx context.Context, playerID int64) (proto.Message, error) {
	b, err := s.getBagEntity(ctx, playerID)
	if err != nil {
		return nil, err
	}
	grids := map[int32]*itemGrid{}
	_ = json.Unmarshal([]byte(b.IDGridMapJSON), &grids)
	resp := &pb.BagInfoResponse{}
	ids := make([]int32, 0, len(grids))
	for id := range grids {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	for _, id := range ids {
		if g := grids[id]; g != nil {
			resp.Grids = append(resp.Grids, &pb.PbItem{Item: g.ItemID, Num: g.Num})
		}
	}
	for _, rt := range bagResourceTypes {
		resp.Resources = append(resp.Resources, &pb.PbItem{Item: rt.thingID, Num: s.resourceCount(ctx, playerID, rt.kind)})
	}
	equips, err := s.listEquips(ctx, playerID)
	if err != nil {
		return nil, err
	}
	for _, e := range equips {
		resp.Equips = append(resp.Equips, buildPbEquip(e))
	}
	return resp, nil
}
