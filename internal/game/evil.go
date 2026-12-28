package game

import (
	"context"
	"encoding/json"
	"log/slog"
	"math"
	"time"

	"google.golang.org/protobuf/proto"

	pb "github.com/YaoQiFeng-96/blyx-go/gen/pb"
	"github.com/YaoQiFeng-96/blyx-go/internal/bizerr"
	"github.com/YaoQiFeng-96/blyx-go/internal/design"
	"github.com/YaoQiFeng-96/blyx-go/internal/store"
)

const (
	evilHourMillis   int64 = 3600 * 1000
	evilMinuteMillis int64 = 60 * 1000
	// ItemType.EVIL_SPEED_UP.getThingId()
	evilSpeedUpItemID int32 = 2006005
)

// refineEvilData mirrors Java module.evil.struct.RefineEvilData (persisted as
// a JSON array in evil_furnace.refine_detail).
type refineEvilData struct {
	Identity  int32 `json:"identity"`
	StartTime int64 `json:"startTime"`
	EndTime   int64 `json:"endTime"`
}

// calculateLeftMinute ports RefineEvilData.calculateLeftMinute.
func (d *refineEvilData) calculateLeftMinute(now int64) int64 {
	if d.EndTime <= now {
		return 0
	}
	start := d.StartTime
	if start <= now {
		start = now
	}
	left := (d.EndTime - start) / evilMinuteMillis
	if (d.EndTime-start)%evilMinuteMillis != 0 {
		left++
	}
	return left
}

func parseRefineDetails(raw string) []*refineEvilData {
	if raw == "" {
		return nil
	}
	var list []*refineEvilData
	if err := json.Unmarshal([]byte(raw), &list); err != nil {
		return nil
	}
	return list
}

func encodeRefineDetails(list []*refineEvilData) string {
	if len(list) == 0 {
		return "[]"
	}
	b, err := json.Marshal(list)
	if err != nil {
		return "[]"
	}
	return string(b)
}

func buildPbRefineEvilDetail(d *refineEvilData, position int) *pb.PbRefineEvilDetail {
	return &pb.PbRefineEvilDetail{
		Position:   int32(position),
		EvilSoulId: d.Identity,
		StartTime:  d.StartTime,
		EndTime:    d.EndTime,
	}
}

func buildPbEvil(e *store.Evil) *pb.PbEvil {
	return &pb.PbEvil{Identity: e.Identity, Level: e.Level, Fragment: e.Fragment}
}

// getEvilFurnaceEntity ports EvilFurnaceService.getEntity/createWhenNull:
// loads the player's evil_furnace row, inserting a default one when missing.
func (s *Service) getEvilFurnaceEntity(ctx context.Context, pid int64) (*store.EvilFurnace, error) {
	f, err := s.evilFurnace.Get(ctx, pid)
	if err != nil {
		return nil, err
	}
	if f != nil {
		return f, nil
	}
	f = &store.EvilFurnace{Pid: pid, RefineDetailJSON: "[]"}
	if err := s.evilFurnace.Insert(ctx, f); err != nil {
		if store.IsDuplicateKey(err) {
			return s.evilFurnace.Get(ctx, pid)
		}
		return nil, err
	}
	return f, nil
}

// evilAttrSystem ports EvilAttrService (FightingScope.EVIL_CATALOG): owned evil
// level attrs + activated evil suit attrs contribute to troop attr.
type evilAttrSystem struct{}

func (evilAttrSystem) scope() fightingScope { return scopeEvilCatalog }

func (evilAttrSystem) calculateAttr(context.Context, *Service, *store.Hero, *pb.PbBattleAttr) {
}

func (evilAttrSystem) calculateTroopAttr(ctx context.Context, s *Service, playerID int64, out *pb.PbBattleAttr) {
	evils, err := s.evils.ListByPid(ctx, playerID)
	if err != nil {
		slog.Error("evil troop attr: list evils failed", "playerID", playerID, "err", err)
		return
	}
	// calculateEvilAttrs: 每个妖傀当前阶级的属性
	for _, evil := range evils {
		cfg := s.tables.EvilCatalog.Get(evil.Identity, evil.Level)
		if cfg == nil {
			slog.Error("evil troop attr: catalog not found", "playerID", playerID, "identity", evil.Identity, "level", evil.Level)
			return
		}
		battleAttrAddKeyvs(out, cfg.Attr)
	}
	// calculateSuitEvilAttrs: 按系列统计拥有数量，取满足条件的最高一档套装属性
	counts := map[int32]int{}
	for _, evil := range evils {
		cfg := s.tables.EvilType.Get(evil.Identity)
		if cfg == nil {
			slog.Error("evil troop attr: type not found", "playerID", playerID, "identity", evil.Identity)
			return
		}
		counts[cfg.Series]++
	}
	for series, count := range counts {
		var tempAttrs []design.Keyv
		for _, suitCfg := range s.tables.EvilSuit.Collector(series) {
			if int(suitCfg.SuitNum) > count {
				break
			}
			tempAttrs = suitCfg.Attrs
		}
		if tempAttrs != nil {
			battleAttrAddKeyvs(out, tempAttrs)
		}
	}
	// 对基础属性进行结算
	settleBaseAttr(out)
}

func (s *Service) evilRefineNum() int32 {
	return int32(s.tables.BattleConst.Int("evil_refine_num"))
}

// PushEvil ports RefineEvilHandler.pushInfo: RefineEvilInfoResponse (2500001,
// DETAIL).
func (s *Service) PushEvil(ctx context.Context, playerID int64) (proto.Message, error) {
	furnace, err := s.getEvilFurnaceEntity(ctx, playerID)
	if err != nil {
		return nil, err
	}
	list := parseRefineDetails(furnace.RefineDetailJSON)
	resp := &pb.RefineEvilInfoResponse{SpeedUpTime: furnace.SpeedUpTime}
	for i, d := range list {
		resp.RefineEvilDetail = append(resp.RefineEvilDetail, buildPbRefineEvilDetail(d, i))
	}
	evils, err := s.evils.ListByPid(ctx, playerID)
	if err != nil {
		return nil, err
	}
	for _, e := range evils {
		resp.Evils = append(resp.Evils, buildPbEvil(e))
	}
	return resp, nil
}

// EvilAddSoul ports RefineEvilHandler.addSoul (2500002): costs one evil soul
// item and appends it to the refine queue.
func (s *Service) EvilAddSoul(ctx context.Context, pid int64, soulID int32) (*pb.RefineEvilSoulResponse, error) {
	furnace, err := s.getEvilFurnaceEntity(ctx, pid)
	if err != nil {
		return nil, err
	}
	list := parseRefineDetails(furnace.RefineDetailJSON)
	if len(list) >= int(s.evilRefineNum()) {
		return nil, bizerr.New(bizerr.EviFurnaceEnough)
	}
	if _, err := s.ThingCost(ctx, pid, []design.Item{{Item: soulID, Num: 1}}, NoticeSilent); err != nil {
		return nil, err
	}
	cfg := s.tables.EvilSoul.Get(soulID)
	if cfg == nil {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	d := &refineEvilData{Identity: soulID}
	now := time.Now().UnixMilli()
	if len(list) == 0 {
		d.StartTime = now
	} else if pre := list[len(list)-1]; pre.EndTime > now {
		d.StartTime = pre.EndTime
	} else {
		d.StartTime = now
	}
	d.EndTime = d.StartTime + int64(cfg.RefineTime)*evilHourMillis
	list = append(list, d)
	furnace.RefineDetailJSON = encodeRefineDetails(list)
	if err := s.evilFurnace.Update(ctx, furnace); err != nil {
		return nil, err
	}
	return &pb.RefineEvilSoulResponse{
		RefineEvilDetail: buildPbRefineEvilDetail(d, len(list)-1),
	}, nil
}

// randomDropWeighted ports DropUtil.randomDrop(List<RandomItem>): weighted pick
// over 1..totalRate, skipping entries whose itemId <= 0.
func randomDropWeighted(items []design.RandomItem) *design.RandomItem {
	if len(items) == 0 {
		return nil
	}
	var total int32
	for _, it := range items {
		total += it.Rate
	}
	pick := closeClose(1, total)
	var acc int32
	for i := range items {
		acc += items[i].Rate
		if pick <= acc {
			if items[i].Item > 0 {
				return &items[i]
			}
			break
		}
	}
	return nil
}

// EvilReward ports RefineEvilHandler.reward (2500003): claims the rewards of a
// finished refine position, removes it from the queue and returns the receipt.
func (s *Service) EvilReward(ctx context.Context, pid int64, position int32) (*pb.RefineEvilRewardResponse, error) {
	furnace, err := s.getEvilFurnaceEntity(ctx, pid)
	if err != nil {
		return nil, err
	}
	list := parseRefineDetails(furnace.RefineDetailJSON)
	if len(list) <= int(position) {
		return nil, bizerr.New(bizerr.EviPosError)
	}
	d := list[position]
	if !(d.EndTime < time.Now().UnixMilli()) {
		return nil, bizerr.New(bizerr.EviFurnaceUndone)
	}
	cfg := s.tables.EvilSoul.Get(d.Identity)
	if cfg == nil {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	rewardItems := append([]design.Item(nil), cfg.Reward...)
	if weightItem := randomDropWeighted(cfg.WeightReward); weightItem != nil {
		rewardItems = append(rewardItems, design.Item{Item: weightItem.Item, Num: weightItem.Num})
	}
	// DropUtil.randomIn10000Ratio(randomReward)
	if randomItem := randomPackItem(cfg.RandomReward); randomItem != nil {
		rewardItems = append(rewardItems, design.Item{Item: randomItem.Item, Num: randomItem.Num})
	}
	list = append(list[:position], list[position+1:]...)
	furnace.RefineDetailJSON = encodeRefineDetails(list)
	if err := s.evilFurnace.Update(ctx, furnace); err != nil {
		return nil, err
	}
	receipt, err := s.ThingAddCause(ctx, pid, rewardItems, NoticeSilent, GameCauseEvilSoulRefineReward, "")
	if err != nil {
		return nil, err
	}
	resp := &pb.RefineEvilRewardResponse{Receipt: buildPbThingReceipt(receipt)}
	for i, item := range list {
		resp.RefineEvilDetail = append(resp.RefineEvilDetail, buildPbRefineEvilDetail(item, i))
	}
	return resp, nil
}

// EvilOnclick ports RefineEvilHandler.onclick (2500004): fills the free furnace
// slots with the highest-quality evil soul items in the bag.
func (s *Service) EvilOnclick(ctx context.Context, pid int64) (*pb.RefineEvilOnclickResponse, error) {
	furnace, err := s.getEvilFurnaceEntity(ctx, pid)
	if err != nil {
		return nil, err
	}
	list := parseRefineDetails(furnace.RefineDetailJSON)
	if len(list) >= int(s.evilRefineNum()) {
		return nil, bizerr.New(bizerr.EviFurnaceEnough)
	}
	bag, err := s.getBagEntity(ctx, pid)
	if err != nil {
		return nil, err
	}
	grids := map[int32]*itemGrid{}
	_ = json.Unmarshal([]byte(bag.IDGridMapJSON), &grids)

	left := int(s.evilRefineNum()) - len(list)
	var soulItems []int32
	for _, cfg := range s.tables.EvilSoul.AllSorted() {
		g := grids[cfg.ID]
		if g == nil {
			continue
		}
		for i := int64(0); i < g.Num && len(soulItems) < left; i++ {
			soulItems = append(soulItems, g.ItemID)
		}
		if len(soulItems) >= left {
			break
		}
	}

	now := time.Now().UnixMilli()
	nextStart := now
	if len(list) > 0 {
		if last := list[len(list)-1]; last.EndTime > now {
			nextStart = last.EndTime
		}
	}
	var costThings []design.Item
	var added []*refineEvilData
	for _, itemID := range soulItems {
		costThings = append(costThings, design.Item{Item: itemID, Num: 1})
		cfg := s.tables.EvilSoul.Get(itemID)
		if cfg == nil {
			return nil, bizerr.New(bizerr.DesignNotFound)
		}
		d := &refineEvilData{Identity: itemID, StartTime: nextStart}
		d.EndTime = d.StartTime + int64(cfg.RefineTime)*evilHourMillis
		added = append(added, d)
		nextStart = d.EndTime
	}
	if _, err := s.ThingCost(ctx, pid, costThings, NoticeSilent); err != nil {
		return nil, err
	}
	list = append(list, added...)
	furnace.RefineDetailJSON = encodeRefineDetails(list)
	if err := s.evilFurnace.Update(ctx, furnace); err != nil {
		return nil, err
	}
	resp := &pb.RefineEvilOnclickResponse{}
	for i, d := range list {
		resp.RefineEvilDetail = append(resp.RefineEvilDetail, buildPbRefineEvilDetail(d, i))
	}
	return resp, nil
}

// EvilUpLevel ports RefineEvilHandler.uplevel (2500005): costs evil body
// fragments and raises the evil level by one, then recalculates hero attrs.
func (s *Service) EvilUpLevel(ctx context.Context, pid int64, identity int32) (*pb.RefineEvilUpLevelResponse, error) {
	evil, err := s.evils.GetByPidAndIdentity(ctx, pid, identity)
	if err != nil {
		return nil, err
	}
	if evil == nil {
		return nil, bizerr.New(bizerr.EviIdentityWrong)
	}
	cfg := s.tables.EvilCatalog.Get(evil.Identity, evil.Level)
	if cfg == nil {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	if cfg.CostBody == 0 {
		return nil, bizerr.New(bizerr.EviMaxLevel)
	}
	if _, err := s.ThingCost(ctx, pid, []design.Item{{Item: cfg.Identity, Num: int64(cfg.CostBody)}}, NoticeSilent); err != nil {
		return nil, err
	}
	// ThingCost 通过独立读取的 Evil 实体扣减碎片；同步最新碎片数，避免 update 覆盖
	if fresh, err := s.evils.GetByPidAndIdentity(ctx, pid, identity); err == nil && fresh != nil {
		evil.Fragment = fresh.Fragment
	}
	evil.Level++
	if err := s.evils.Update(ctx, evil); err != nil {
		return nil, err
	}
	if err := s.calculateAllHeroAttr(ctx, pid, GameCauseEvilLevelUp); err != nil {
		return nil, err
	}
	return &pb.RefineEvilUpLevelResponse{Evil: buildPbEvil(evil)}, nil
}

type evilSpeedUpCost struct {
	costMinute int64
	costList   []design.Item
}

// calculateEvilSpeedCost ports RefineEvilHandler.calculateSpeedCost.
func (s *Service) calculateEvilSpeedCost(hasSpeedMinute, needCostMinute int64, buyTime bool) evilSpeedUpCost {
	var result evilSpeedUpCost
	if hasSpeedMinute >= needCostMinute {
		result.costList = append(result.costList, design.Item{Item: evilSpeedUpItemID, Num: needCostMinute})
	} else if buyTime {
		if hasSpeedMinute > 0 {
			result.costList = append(result.costList, design.Item{Item: evilSpeedUpItemID, Num: hasSpeedMinute})
		}
		var speedCost design.Item
		if items := s.tables.BattleConst.Items("evil_speed_cost"); len(items) > 0 {
			speedCost = items[0]
		}
		// Java: (int) Math.ceil((needCostMinute - hasSpeedMinute) / 60.0f)
		num := int64(math.Ceil(float64(float32(needCostMinute-hasSpeedMinute) / float32(60.0))))
		result.costList = append(result.costList, design.Item{Item: speedCost.Item, Num: speedCost.Num * num})
	} else if hasSpeedMinute > 0 {
		needCostMinute = hasSpeedMinute
		result.costMinute = hasSpeedMinute
		result.costList = append(result.costList, design.Item{Item: evilSpeedUpItemID, Num: needCostMinute})
	}
	result.costMinute = needCostMinute
	return result
}

// EvilSpeedUp ports RefineEvilHandler.speedUp (2500006): accelerates the
// current (type 0) or all (otherwise) refining souls, using speed-up minutes
// and optionally buying the missing time with diamonds.
func (s *Service) EvilSpeedUp(ctx context.Context, pid int64, typ int32, buyTime bool) (*pb.RefineEvilSpeedUpResponse, error) {
	furnace, err := s.getEvilFurnaceEntity(ctx, pid)
	if err != nil {
		return nil, err
	}
	list := parseRefineDetails(furnace.RefineDetailJSON)
	if len(list) == 0 {
		return nil, bizerr.New(bizerr.EviFurnaceEmpty)
	}
	now := time.Now().UnixMilli()
	if typ == 0 {
		runningIndex := -1
		for i, d := range list {
			if d.EndTime <= now {
				continue
			}
			if d.StartTime <= now && now <= d.EndTime {
				runningIndex = i
				break
			}
		}
		if runningIndex < 0 {
			return nil, bizerr.New(bizerr.EviNoRunning)
		}
		curr := list[runningIndex]
		costMinute := curr.calculateLeftMinute(now)
		costResult := s.calculateEvilSpeedCost(furnace.SpeedUpTime, costMinute, buyTime)
		if len(costResult.costList) == 0 {
			return nil, bizerr.New(bizerr.EviSpeedupTimeLack)
		}
		if _, err := s.ThingCost(ctx, pid, costResult.costList, NoticeSilent); err != nil {
			return nil, err
		}
		// 同步加速卡消耗的 speed_up_time（ThingCost 通过独立实体更新）
		if fresh, err := s.evilFurnace.Get(ctx, pid); err == nil && fresh != nil {
			furnace.SpeedUpTime = fresh.SpeedUpTime
		}
		curr.EndTime -= costResult.costMinute * evilMinuteMillis
		if curr.EndTime < now {
			curr.EndTime = now
		}
		for i := runningIndex + 1; i < len(list); i++ {
			nextData := list[i]
			preNextData := list[i-1]
			cfg := s.tables.EvilSoul.Get(nextData.Identity)
			if cfg == nil {
				return nil, bizerr.New(bizerr.DesignNotFound)
			}
			nextData.StartTime = preNextData.EndTime
			nextData.EndTime = nextData.StartTime + int64(cfg.RefineTime)*evilHourMillis
		}
	} else {
		var needMinute int64
		for _, d := range list {
			needMinute += d.calculateLeftMinute(now)
		}
		if needMinute <= 0 {
			return nil, bizerr.New(bizerr.EviFurnaceEmpty)
		}
		costResult := s.calculateEvilSpeedCost(furnace.SpeedUpTime, needMinute, buyTime)
		if len(costResult.costList) == 0 {
			return nil, bizerr.New(bizerr.EviSpeedupTimeLack)
		}
		if _, err := s.ThingCost(ctx, pid, costResult.costList, NoticeSilent); err != nil {
			return nil, err
		}
		if fresh, err := s.evilFurnace.Get(ctx, pid); err == nil && fresh != nil {
			furnace.SpeedUpTime = fresh.SpeedUpTime
		}
		leftMinute := costResult.costMinute
		for i := 0; i < len(list) && leftMinute > 0; i++ {
			d := list[i]
			currNeedMinute := d.calculateLeftMinute(now)
			if currNeedMinute <= 0 {
				continue
			}
			if leftMinute >= currNeedMinute {
				d.EndTime = now
			} else if i > 0 {
				preData := list[i-1]
				endTime := d.EndTime - d.StartTime - leftMinute*evilMinuteMillis
				d.StartTime = preData.EndTime
				d.EndTime = d.StartTime + endTime
			} else {
				d.EndTime -= leftMinute * evilMinuteMillis
			}
			leftMinute -= currNeedMinute
		}
	}
	furnace.RefineDetailJSON = encodeRefineDetails(list)
	if err := s.evilFurnace.Update(ctx, furnace); err != nil {
		return nil, err
	}
	resp := &pb.RefineEvilSpeedUpResponse{}
	for i, d := range list {
		resp.RefineEvilDetail = append(resp.RefineEvilDetail, buildPbRefineEvilDetail(d, i))
	}
	return resp, nil
}

// ---------- storers ----------

// evilCatalogStorer ports EvilStorer (ItemType.EVIL_CATALOG, kind 400): evil
// body fragments; first acquisition inserts level 1 with fragment = num - 1.
type evilCatalogStorer struct{}

func (evilCatalogStorer) kind() int32     { return design.ItemKindEvilCatalog }
func (evilCatalogStorer) lackCode() int32 { return bizerr.EviFragmentLack }
func (evilCatalogStorer) getCount(ctx context.Context, s *Service, pid int64, thingID int32) (int64, error) {
	e, err := s.evils.GetByPidAndIdentity(ctx, pid, thingID)
	if err != nil || e == nil {
		return 0, err
	}
	return e.Fragment, nil
}
func (evilCatalogStorer) doAdd(ctx context.Context, s *Service, pid int64, items []design.Item, cause int32, _ string) ([]thingDetail, error) {
	evils, err := s.evils.ListByPid(ctx, pid)
	if err != nil {
		return nil, err
	}
	evilMap := make(map[int32]*store.Evil, len(evils))
	for _, e := range evils {
		evilMap[e.Identity] = e
	}
	var inserts, updates []*store.Evil
	var receipt []thingDetail
	for _, it := range items {
		e := evilMap[it.Item]
		if e == nil {
			e = &store.Evil{Pid: pid, Identity: it.Item, Level: 1, Fragment: it.Num - 1}
			inserts = append(inserts, e)
			evilMap[it.Item] = e
		} else {
			e.Fragment += it.Num
			updates = append(updates, e)
		}
		extra, _ := proto.Marshal(buildPbEvil(e))
		receipt = append(receipt, thingDetail{ThingID: it.Item, Num: it.Num, Extra: extra})
	}
	for _, e := range updates {
		if err := s.evils.Update(ctx, e); err != nil {
			return nil, err
		}
	}
	if len(inserts) > 0 {
		for _, e := range inserts {
			if err := s.evils.Insert(ctx, e); err != nil {
				return nil, err
			}
		}
		if err := s.calculateAllHeroAttr(ctx, pid, cause); err != nil {
			return nil, err
		}
	}
	return receipt, nil
}
func (evilCatalogStorer) doCost(ctx context.Context, s *Service, pid int64, items []design.Item) ([]thingDetail, error) {
	evils, err := s.evils.ListByPid(ctx, pid)
	if err != nil {
		return nil, err
	}
	evilMap := make(map[int32]*store.Evil, len(evils))
	for _, e := range evils {
		evilMap[e.Identity] = e
	}
	var updates []*store.Evil
	for _, it := range items {
		e := evilMap[it.Item]
		if e == nil {
			return nil, bizerr.New(bizerr.EviFragmentLack)
		}
		e.Fragment -= it.Num
		updates = append(updates, e)
	}
	for _, e := range updates {
		if err := s.evils.Update(ctx, e); err != nil {
			return nil, err
		}
	}
	return detailsFromItems(items), nil
}

// evilSpeedUpStorer ports EvilSpeedUpStorer (ItemType.EVIL_SPEED_UP, kind 600):
// stored speed-up minutes on evil_furnace.speed_up_time, item kindParam = minutes
// per item.
type evilSpeedUpStorer struct{}

func (evilSpeedUpStorer) kind() int32     { return design.ItemKindEvilSpeedUp }
func (evilSpeedUpStorer) lackCode() int32 { return bizerr.EviSpeedupTimeLack }
func (evilSpeedUpStorer) getCount(ctx context.Context, s *Service, pid int64, _ int32) (int64, error) {
	f, err := s.getEvilFurnaceEntity(ctx, pid)
	if err != nil || f == nil {
		return 0, err
	}
	return f.SpeedUpTime, nil
}
func (evilSpeedUpStorer) doAdd(ctx context.Context, s *Service, pid int64, items []design.Item, _ int32, _ string) ([]thingDetail, error) {
	var total int64
	for _, it := range items {
		cfg := s.tables.Item.Get(it.Item)
		if cfg == nil {
			return nil, bizerr.New(bizerr.DesignNotFound)
		}
		total += int64(cfg.KindParam) * it.Num
	}
	f, err := s.getEvilFurnaceEntity(ctx, pid)
	if err != nil {
		return nil, err
	}
	f.SpeedUpTime += total
	if err := s.evilFurnace.Update(ctx, f); err != nil {
		return nil, err
	}
	return detailsFromItems(items), nil
}
func (evilSpeedUpStorer) doCost(ctx context.Context, s *Service, pid int64, items []design.Item) ([]thingDetail, error) {
	var total int64
	for _, it := range items {
		cfg := s.tables.Item.Get(it.Item)
		if cfg == nil {
			return nil, bizerr.New(bizerr.DesignNotFound)
		}
		total += int64(cfg.KindParam) * it.Num
	}
	f, err := s.getEvilFurnaceEntity(ctx, pid)
	if err != nil {
		return nil, err
	}
	f.SpeedUpTime -= total
	if err := s.evilFurnace.Update(ctx, f); err != nil {
		return nil, err
	}
	return detailsFromItems(items), nil
}
