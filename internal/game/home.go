package game

import (
	"context"
	"encoding/json"
	"sort"
	"time"

	"google.golang.org/protobuf/proto"

	pb "github.com/YaoQiFeng-96/blyx-go/gen/pb"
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
	producers := map[int32]*homeProducer{}
	if err := json.Unmarshal([]byte(h.ProducersJSON), &producers); err != nil {
		producers = map[int32]*homeProducer{}
	}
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
	buildings := map[int32]*buildingData{}
	if err := json.Unmarshal([]byte(h.BuildingOpeningJSON), &buildings); err != nil {
		buildings = map[int32]*buildingData{}
	}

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
