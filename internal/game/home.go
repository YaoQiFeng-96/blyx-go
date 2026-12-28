package game

import (
	"context"
	"encoding/json"
	"math"
	"sort"
	"strconv"
	"time"

	"google.golang.org/protobuf/proto"

	pb "github.com/YaoQiFeng-96/blyx-go/gen/pb"
	"github.com/YaoQiFeng-96/blyx-go/internal/bizerr"
	"github.com/YaoQiFeng-96/blyx-go/internal/design"
	"github.com/YaoQiFeng-96/blyx-go/internal/store"
)

// homeProducer mirrors Java module.home.struct.HomeProducer (camelCase JSON).
type homeProducer struct {
	ID        int32 `json:"id"`
	Level     int32 `json:"level"`
	StartTime int64 `json:"startTime"`
	Produce   int64 `json:"produce"`
}

// buildingData mirrors Java module.home.struct.BuildingData.
type buildingData struct {
	ID      int32        `json:"id"`
	Active  bool         `json:"active"`
	Opening sceneOpening `json:"opening"`
}

func encodeJSON(v any, fallback string) string {
	b, err := json.Marshal(v)
	if err != nil {
		return fallback
	}
	return string(b)
}

// getHomeEntity ports HomeService.getEntity/createWhenNull: load the home row
// or insert an empty one.
func (s *Service) getHomeEntity(ctx context.Context, playerID int64) (*store.Home, error) {
	h, err := s.homes.Get(ctx, playerID)
	if err != nil {
		return nil, err
	}
	if h != nil {
		h.ProducersJSON = jsonOr(h.ProducersJSON, "{}")
		h.BuildingOpeningJSON = jsonOr(h.BuildingOpeningJSON, "{}")
		return h, nil
	}
	h = &store.Home{Pid: playerID, ProducersJSON: "{}", BuildingOpeningJSON: "{}"}
	if err := s.homes.Insert(ctx, h); err != nil {
		if store.IsDuplicateKey(err) {
			return s.homes.Get(ctx, playerID)
		}
		return nil, err
	}
	return h, nil
}

// calculateHomeOutput ports HomeService.calculateOutput.
func calculateHomeOutput(p *homeProducer, cfg *design.HomeProducePoolRow, nowMillis int64) {
	if cfg == nil || p.Produce >= cfg.MaxStore {
		return
	}
	produceGap := int64(cfg.ProduceGap) * 1000
	if produceGap <= 0 {
		return
	}
	startTime := p.StartTime
	outputTimes := (nowMillis - startTime) / produceGap
	if outputTimes < 0 {
		outputTimes = 0
	}
	total := p.Produce + outputTimes*cfg.Produce
	if total > cfg.MaxStore {
		total = cfg.MaxStore
	}
	p.Produce = total
	if p.Produce >= cfg.MaxStore {
		p.StartTime = nowMillis
	} else {
		p.StartTime = startTime + outputTimes*produceGap
	}
}

func buildPbHomeProducer(p *homeProducer) *pb.PbHomeProducer {
	return &pb.PbHomeProducer{Id: p.ID, Level: p.Level, StartTime: p.StartTime, Produce: p.Produce}
}

func buildPbHomeBuilding(b *buildingData) *pb.PbHomeBuilding {
	return &pb.PbHomeBuilding{
		Id:      b.ID,
		Active:  b.Active,
		Opening: buildPbSceneOpening(&b.Opening),
	}
}

// PushHome ports HomeHandler.pushInfo: settles producer output and pushes
// HomeInfoResponse.
func (s *Service) PushHome(ctx context.Context, playerID int64) (proto.Message, error) {
	h, err := s.getHomeEntity(ctx, playerID)
	if err != nil {
		return nil, err
	}
	producers := parseHomeProducers(h.ProducersJSON)
	now := time.Now().UnixMilli()
	needUpdate := false
	for id, p := range producers {
		if p == nil {
			continue
		}
		oldProduce := p.Produce
		calculateHomeOutput(p, s.tables.HomeProducePool.Get(id, p.Level), now)
		if oldProduce != p.Produce {
			needUpdate = true
		}
	}
	if needUpdate {
		h.ProducersJSON = encodeJSON(producers, "{}")
		if err := s.homes.Update(ctx, h); err != nil {
			return nil, err
		}
	}
	buildings := parseHomeBuildings(h.BuildingOpeningJSON)

	resp := &pb.HomeInfoResponse{StoreLv: h.StoreLv}
	bids := make([]int32, 0, len(buildings))
	for id := range buildings {
		bids = append(bids, id)
	}
	sort.Slice(bids, func(i, j int) bool { return bids[i] < bids[j] })
	for _, id := range bids {
		if b := buildings[id]; b != nil {
			resp.Buildings = append(resp.Buildings, buildPbHomeBuilding(b))
		}
	}
	pids := make([]int32, 0, len(producers))
	for id := range producers {
		pids = append(pids, id)
	}
	sort.Slice(pids, func(i, j int) bool { return pids[i] < pids[j] })
	for _, id := range pids {
		if p := producers[id]; p != nil {
			resp.Producers = append(resp.Producers, buildPbHomeProducer(p))
		}
	}
	return resp, nil
}

func parseHomeProducers(raw string) map[int32]*homeProducer {
	out := map[int32]*homeProducer{}
	if raw == "" {
		return out
	}
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		return map[int32]*homeProducer{}
	}
	return out
}

func parseHomeBuildings(raw string) map[int32]*buildingData {
	out := map[int32]*buildingData{}
	if raw == "" {
		return out
	}
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		return map[int32]*buildingData{}
	}
	for _, b := range out {
		if b != nil && b.Opening.PayProgess == nil {
			b.Opening.PayProgess = map[string]int64{}
		}
	}
	return out
}

// homeBuildingTypeValueOf ports BuildingType.valueOf: only ids in the Java
// enum are accepted by HomeHandler.activate.
func homeBuildingTypeValueOf(id int32) bool {
	switch id {
	case 100, 110, 120, 200, 201, 202, 301, 302, 303, 401, 500, 600, 700, 800:
		return true
	}
	return false
}

// checkSceneOpening ports MainlinePlayerService.checkSceneOpening: pays the
// scene opening cost as far as possible (partial payments are accumulated in
// opening.payProgess) and reports whether the opening is fully paid.
func (s *Service) checkSceneOpening(ctx context.Context, pid int64, opening *sceneOpening, costs []design.Item) (bool, error) {
	if opening.PayProgess == nil {
		opening.PayProgess = map[string]int64{}
	}
	var need []design.Item
	for _, cost := range costs {
		hasPay := opening.PayProgess[strconv.Itoa(int(cost.Item))]
		if hasPay < cost.Num {
			need = append(need, design.Item{Item: cost.Item, Num: cost.Num - hasPay})
		}
	}
	if len(need) > 0 {
		enough, err := s.ThingEnough(ctx, pid, need)
		if err != nil {
			return false, err
		}
		var pay []design.Item
		if enough {
			pay = need
		} else {
			for _, cost := range need {
				hasCount, err := s.ThingCount(ctx, pid, cost.Item)
				if err != nil {
					return false, err
				}
				if hasCount >= cost.Num {
					pay = append(pay, design.Item{Item: cost.Item, Num: cost.Num})
				} else if hasCount > 0 {
					pay = append(pay, design.Item{Item: cost.Item, Num: hasCount})
				}
			}
		}
		if len(pay) > 0 {
			if _, err := s.ThingCost(ctx, pid, pay, NoticeSilent); err != nil {
				return false, err
			}
			for _, cost := range pay {
				key := strconv.Itoa(int(cost.Item))
				opening.PayProgess[key] += cost.Num
			}
		}
	}
	allPay := true
	for _, cost := range costs {
		if opening.PayProgess[strconv.Itoa(int(cost.Item))] < cost.Num {
			allPay = false
			break
		}
	}
	return allPay, nil
}

// syncHomeAmounts refreshes wood/meat/mine from the DB after ThingCost, which
// updates the home row through its own entity load (Java shares the cached
// Home entity, so the cost is visible in memory there).
func (s *Service) syncHomeAmounts(ctx context.Context, h *store.Home) error {
	fresh, err := s.homes.Get(ctx, h.Pid)
	if err != nil {
		return err
	}
	if fresh != nil {
		h.Wood, h.Meat, h.Mine = fresh.Wood, fresh.Meat, fresh.Mine
	}
	return nil
}

// HomeProducerLevelUp ports HomeHandler.levelUp (1500003).
func (s *Service) HomeProducerLevelUp(ctx context.Context, pid int64, buildingID int32) (*pb.PbHomeProducer, error) {
	h, err := s.getHomeEntity(ctx, pid)
	if err != nil {
		return nil, err
	}
	producers := parseHomeProducers(h.ProducersJSON)
	p := producers[buildingID]
	if p == nil {
		return nil, bizerr.New(bizerr.HomeProduceUnactivated)
	}
	cfg := s.tables.HomeProducePool.Get(p.ID, p.Level)
	if cfg == nil {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	if len(cfg.UpCost) == 0 || cfg.UpCost[0].Item <= 0 {
		return nil, bizerr.New(bizerr.HomeProduceMaxUp)
	}
	if _, err := s.ThingCost(ctx, pid, cfg.UpCost, NoticeSilent); err != nil {
		return nil, err
	}
	now := time.Now().UnixMilli()
	if err := s.syncHomeAmounts(ctx, h); err != nil {
		return nil, err
	}
	// 先结算一次当前的产量
	calculateHomeOutput(p, cfg, now)
	p.Level++
	p.StartTime = now
	h.ProducersJSON = encodeJSON(producers, "{}")
	if err := s.homes.Update(ctx, h); err != nil {
		return nil, err
	}
	return buildPbHomeProducer(p), nil
}

// HomeTake ports HomeHandler.take (1500004): collects the produced resources of
// one producer. Returns (nil, nil) when there is nothing to collect (Java
// returns the default response with no producer).
func (s *Service) HomeTake(ctx context.Context, pid int64, buildingID int32) (*pb.PbHomeProducer, error) {
	h, err := s.getHomeEntity(ctx, pid)
	if err != nil {
		return nil, err
	}
	producers := parseHomeProducers(h.ProducersJSON)
	p := producers[buildingID]
	if p == nil {
		return nil, bizerr.New(bizerr.HomeProduceUnactivated)
	}
	cfg := s.tables.HomeProducePool.Get(p.ID, p.Level)
	if cfg == nil {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	storeCfg := s.tables.HomeStoreHouse.Get(h.StoreLv)
	if storeCfg == nil {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	var limit, nowHave int64
	switch p.ID {
	case 200:
		limit, nowHave = storeCfg.Wood, h.Wood
	case 201:
		limit, nowHave = storeCfg.Mine, h.Mine
	case 202:
		limit = math.MaxInt64
	}
	now := time.Now().UnixMilli()
	calculateHomeOutput(p, cfg, now)
	produce := p.Produce
	if produce <= 0 {
		return nil, nil
	}
	var canTake int64
	if nowHave+produce > limit {
		canTake = limit - nowHave
	} else {
		canTake = produce
	}
	if canTake <= 0 {
		return nil, nil
	}
	if p.Produce >= cfg.MaxStore {
		p.StartTime = now
	}
	p.Produce = produce - canTake
	h.ProducersJSON = encodeJSON(producers, "{}")
	if err := s.homes.Update(ctx, h); err != nil {
		return nil, err
	}
	if _, err := s.ThingAdd(ctx, pid, []design.Item{{Item: cfg.ProduceType, Num: canTake}}, NoticeSilent); err != nil {
		return nil, err
	}
	// HomeCollectionResourceEvent
	conds := []int32{cfg.ProduceType}
	s.emitTaskChanges(ctx, pid, []taskChange{
		taskChangeOf(TaskHomeCollectionRes, conds, canTake),
		taskChangeOf(TaskHomeCollectionNum, conds, canTake),
	})
	return buildPbHomeProducer(p), nil
}

// HomeActivate ports HomeHandler.activate (1500002): pays the building's
// unlocking cost via the scene opening progress, then unlocks the building
// (function building / producer pool / storehouse).
func (s *Service) HomeActivate(ctx context.Context, pid int64, buildingID int32) (*pb.PbHomeBuilding, int32, *pb.PbHomeProducer, error) {
	if !homeBuildingTypeValueOf(buildingID) {
		return nil, 0, nil, bizerr.New(bizerr.DesignNotFound)
	}
	h, err := s.getHomeEntity(ctx, pid)
	if err != nil {
		return nil, 0, nil, err
	}
	buildings := parseHomeBuildings(h.BuildingOpeningJSON)
	bd := buildings[buildingID]
	if bd != nil && bd.Active {
		return nil, 0, nil, bizerr.New(bizerr.HomeBuildingActivated)
	}
	cfg := s.tables.NpcBuilding.Get(buildingID)
	if cfg == nil {
		return nil, 0, nil, bizerr.New(bizerr.DesignNotFound)
	}
	if cfg.PreBuildingID != 0 {
		pre := buildings[cfg.PreBuildingID]
		if pre == nil || !pre.Active {
			return nil, 0, nil, bizerr.New(bizerr.HomeProduceNotOpenPrecondition)
		}
	}
	if bd == nil {
		bd = &buildingData{ID: buildingID, Active: false, Opening: sceneOpening{PayProgess: map[string]int64{}}}
		buildings[buildingID] = bd
	}
	flag := true
	if len(cfg.CostThing) > 0 {
		flag, err = s.checkSceneOpening(ctx, pid, &bd.Opening, cfg.CostThing)
		if err != nil {
			return nil, 0, nil, err
		}
		if err := s.syncHomeAmounts(ctx, h); err != nil {
			return nil, 0, nil, err
		}
	}
	producers := parseHomeProducers(h.ProducersJSON)
	var newProducer *homeProducer
	if flag {
		bd.Active = true
		switch cfg.Type {
		case 2:
			p := &homeProducer{ID: cfg.ID, Level: 1, StartTime: time.Now().UnixMilli()}
			poolCfg := s.tables.HomeProducePool.Get(cfg.ID, 1)
			if poolCfg == nil {
				return nil, 0, nil, bizerr.New(bizerr.DesignNotFound)
			}
			p.Produce = poolCfg.MaxStore
			producers[cfg.ID] = p
			newProducer = p
		case 3:
			h.StoreLv++
		}
		// TODO: UnlockBuildingsEvent 订阅者
	}
	h.BuildingOpeningJSON = encodeJSON(buildings, "{}")
	h.ProducersJSON = encodeJSON(producers, "{}")
	if err := s.homes.Update(ctx, h); err != nil {
		return nil, 0, nil, err
	}
	if flag {
		// UnlockBuildingsEvent
		s.emitTaskChanges(ctx, pid, []taskChange{taskChangeOf(TaskUnlockBuildings, []int32{buildingID}, 1)})
	}
	var pbProducer *pb.PbHomeProducer
	if newProducer != nil {
		pbProducer = buildPbHomeProducer(newProducer)
	}
	return buildPbHomeBuilding(bd), h.StoreLv, pbProducer, nil
}
