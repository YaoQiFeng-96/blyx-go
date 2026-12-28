package game

import (
	"context"
	"encoding/json"
	"sort"
	"strconv"
	"strings"
	"time"

	"google.golang.org/protobuf/proto"

	pb "github.com/YaoQiFeng-96/blyx-go/gen/pb"
	"github.com/YaoQiFeng-96/blyx-go/internal/bizerr"
	"github.com/YaoQiFeng-96/blyx-go/internal/design"
	"github.com/YaoQiFeng-96/blyx-go/internal/store"
)

// ---------- FirstRecharge (module.firstRecharge) ----------

// firstRechargeData mirrors struct.FirstRechargeData; Gson field names are
// used as the JSON keys in first_recharge.recharge_datas.
type firstRechargeData struct {
	RechargeID int32 `json:"rechargeId"`
	RewardDay  int32 `json:"rewardDay"`
	CanTakeDay int32 `json:"canTakeDay"`
}

func parseFirstRechargeDatas(raw string) (map[int32]*firstRechargeData, error) {
	out := map[int32]*firstRechargeData{}
	s := strings.TrimSpace(raw)
	if s == "" || s == "null" {
		return out, nil
	}
	if err := json.Unmarshal([]byte(s), &out); err != nil {
		return nil, err
	}
	if out == nil {
		out = map[int32]*firstRechargeData{}
	}
	return out, nil
}

// encodeFirstRechargeDatas encodes the map in ascending numeric key order
// (Java HashMap<Integer,...> iteration order for small ids) with Gson's field
// order rechargeId/rewardDay/canTakeDay.
func encodeFirstRechargeDatas(datas map[int32]*firstRechargeData) string {
	if len(datas) == 0 {
		return "{}"
	}
	keys := make([]int32, 0, len(datas))
	for k := range datas {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })
	var b strings.Builder
	b.WriteByte('{')
	for i, k := range keys {
		if i > 0 {
			b.WriteByte(',')
		}
		kb, _ := json.Marshal(strconv.Itoa(int(k)))
		b.Write(kb)
		b.WriteByte(':')
		v := datas[k]
		if v == nil {
			b.WriteString("null")
			continue
		}
		vb, err := json.Marshal(v)
		if err != nil {
			b.WriteString("null")
			continue
		}
		b.Write(vb)
	}
	b.WriteByte('}')
	return b.String()
}

func buildPbFirstRechargeData(d *firstRechargeData) *pb.PbFirstRechargeData {
	if d == nil {
		return nil
	}
	return &pb.PbFirstRechargeData{
		RechargeId: d.RechargeID,
		RewardDay:  d.RewardDay,
		CanTakeDay: d.CanTakeDay,
	}
}

// getFirstRechargeEntity ports FirstRechargeService.getEntity
// (PlayerOneToOneResetableService): create the row when missing
// (daily_time = now, recharge_datas = {}), then run doDailyReset when
// now > daily_time (advance daily_time to the next 05:00 and bump canTakeDay
// for every data whose rewardDay >= canTakeDay). As with the other resetable
// one-to-one tables a freshly created row is immediately advanced/reset.
func (s *Service) getFirstRechargeEntity(ctx context.Context, pid int64) (*store.FirstRecharge, map[int32]*firstRechargeData, error) {
	row, err := s.firstRecharges.Get(ctx, pid)
	if err != nil {
		return nil, nil, err
	}
	if row == nil {
		row = &store.FirstRecharge{Pid: pid, DailyTime: time.Now(), RechargeDatasJSON: "{}"}
		if err := s.firstRecharges.Insert(ctx, row); err != nil {
			if !store.IsDuplicateKey(err) {
				return nil, nil, err
			}
			if row, err = s.firstRecharges.Get(ctx, pid); err != nil {
				return nil, nil, err
			}
			if row == nil {
				row = &store.FirstRecharge{Pid: pid, DailyTime: time.Now(), RechargeDatasJSON: "{}"}
			}
		}
	}
	datas, err := parseFirstRechargeDatas(row.RechargeDatasJSON)
	if err != nil {
		return nil, nil, err
	}
	resetNow := time.Now()
	if resetNow.After(row.DailyTime) {
		row.DailyTime = nextDayOTime(resetNow)
		for _, d := range datas {
			if d != nil && d.RewardDay >= d.CanTakeDay {
				d.CanTakeDay++
			}
		}
		row.RechargeDatasJSON = encodeFirstRechargeDatas(datas)
		if err := s.firstRecharges.Update(ctx, row); err != nil {
			return nil, nil, err
		}
	}
	return row, datas, nil
}

// PushFirstRecharge ports FirstRechargeHandler.pushInfo (DETAIL,
// FirstRechargeInfoResponse 2800001).
func (s *Service) PushFirstRecharge(ctx context.Context, playerID int64) (proto.Message, error) {
	row, datas, err := s.getFirstRechargeEntity(ctx, playerID)
	if err != nil {
		return nil, err
	}
	resp := &pb.FirstRechargeInfoResponse{DailyTime: row.DailyTime.UnixMilli()}
	keys := make([]int32, 0, len(datas))
	for k := range datas {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })
	for _, k := range keys {
		resp.RechargeData = append(resp.RechargeData, buildPbFirstRechargeData(datas[k]))
	}
	return resp, nil
}

// FirstRechargeReward ports FirstRechargeHandler.reward
// (FirstRechargeRewardRequest/Response 2800002): no purchase -> 2800002,
// canTakeDay <= rewardDay -> 2800005, otherwise rewardDay++ persisted first,
// config (rechargeId, rewardDay) missing -> DesignNotFound, reward granted via
// ThingAdd NORMAL with GameCause.FIRST_RECHARGE_REWARD.
func (s *Service) FirstRechargeReward(ctx context.Context, pid int64, rechargeID int32) (proto.Message, error) {
	row, datas, err := s.getFirstRechargeEntity(ctx, pid)
	if err != nil {
		return nil, err
	}
	d := datas[rechargeID]
	if d == nil {
		return nil, bizerr.New(bizerr.FirstRechargeNoBuy)
	}
	if !(d.CanTakeDay > d.RewardDay) {
		return nil, bizerr.New(bizerr.FirstRechargeReceivedTodayReward)
	}
	d.RewardDay++
	row.RechargeDatasJSON = encodeFirstRechargeDatas(datas)
	if err := s.firstRecharges.Update(ctx, row); err != nil {
		return nil, err
	}
	cfg, ok := s.tables.FirstRecharge.GetInRechargeIDDayIndex(d.RechargeID, d.RewardDay)
	if !ok {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	if _, err := s.ThingAddCause(ctx, pid, cfg.Reward, NoticeNormal, GameCauseFirstRechargeReward, ""); err != nil {
		return nil, err
	}
	return &pb.FirstRechargeRewardResponse{RechargeData: buildPbFirstRechargeData(d)}, nil
}

// rechargeFirstRechargeOrdering ports FirstRechargeOrderingService
// (ProductType.FIRST_RECHARGE).
type rechargeFirstRechargeOrdering struct{}

func (rechargeFirstRechargeOrdering) productType() int32 {
	return RechargeProductTypeFirstRecharge
}

func (rechargeFirstRechargeOrdering) checkOrdering(ctx context.Context, s *Service, pid int64, cfg *design.RechargeProductRow, productData string) error {
	_, datas, err := s.getFirstRechargeEntity(ctx, pid)
	if err != nil {
		return err
	}
	if datas[cfg.ID] != nil {
		return bizerr.New(bizerr.FirstRechargeHasBuy)
	}
	return nil
}

func (rechargeFirstRechargeOrdering) buySuccess(ctx context.Context, s *Service, pid int64, recharge *store.Recharge, outRewards *[]design.Item) error {
	row, datas, err := s.getFirstRechargeEntity(ctx, pid)
	if err != nil {
		return err
	}
	d := &firstRechargeData{RechargeID: recharge.ProductID, RewardDay: 1, CanTakeDay: 1}
	datas[d.RechargeID] = d
	row.RechargeDatasJSON = encodeFirstRechargeDatas(datas)
	if err := s.firstRecharges.Update(ctx, row); err != nil {
		return err
	}
	cfg, ok := s.tables.FirstRecharge.GetInRechargeIDDayIndex(d.RechargeID, 1)
	if !ok {
		return bizerr.New(bizerr.DesignNotFound)
	}
	*outRewards = append(*outRewards, cfg.Reward...)
	s.pushToPlayer(pid, &pb.FirstRechargePushMessage{RechargeData: buildPbFirstRechargeData(d)})
	return nil
}

func (rechargeFirstRechargeOrdering) afterAnyBuySuccess(ctx context.Context, s *Service, pid int64, recharge *store.Recharge) error {
	return nil
}

// ---------- DayRecharge (module.dayRecharge) ----------

func parseDayRechargeProducts(raw string) ([]int32, error) {
	s := strings.TrimSpace(raw)
	if s == "" || s == "null" {
		return nil, nil
	}
	var out []int32
	if err := json.Unmarshal([]byte(s), &out); err != nil {
		return nil, err
	}
	return out, nil
}

// encodeDayRechargeProducts encodes the Gson List<Integer> JSON array (order
// preserved); an empty list is "[]".
func encodeDayRechargeProducts(ids []int32) string {
	if len(ids) == 0 {
		return "[]"
	}
	b, err := json.Marshal(ids)
	if err != nil {
		return "[]"
	}
	return string(b)
}

// getDayRechargeEntity ports DayRechargeService.getEntity
// (PlayerOneToOneResetableService): create the row when missing (daily_time =
// now, buy_all/free_reward false, day_recharge [], buy_round 0), then run
// doDailyReset when now > daily_time (advance daily_time to the next 05:00,
// free_reward=false, buy_all=false, day_recharge=[], buy_round=1). As with the
// other resetable tables a freshly created row is immediately reset.
func (s *Service) getDayRechargeEntity(ctx context.Context, pid int64) (*store.DayRecharge, []int32, error) {
	row, err := s.dayRecharges.Get(ctx, pid)
	if err != nil {
		return nil, nil, err
	}
	if row == nil {
		row = &store.DayRecharge{Pid: pid, DayRechargeJSON: "[]", DailyTime: time.Now()}
		if err := s.dayRecharges.Insert(ctx, row); err != nil {
			if !store.IsDuplicateKey(err) {
				return nil, nil, err
			}
			if row, err = s.dayRecharges.Get(ctx, pid); err != nil {
				return nil, nil, err
			}
			if row == nil {
				row = &store.DayRecharge{Pid: pid, DayRechargeJSON: "[]", DailyTime: time.Now()}
			}
		}
	}
	products, err := parseDayRechargeProducts(row.DayRechargeJSON)
	if err != nil {
		return nil, nil, err
	}
	resetNow := time.Now()
	if resetNow.After(row.DailyTime) {
		row.DailyTime = nextDayOTime(resetNow)
		row.FreeReward = false
		row.BuyAll = false
		products = nil
		row.DayRechargeJSON = "[]"
		row.BuyRound = 1
		if err := s.dayRecharges.Update(ctx, row); err != nil {
			return nil, nil, err
		}
	}
	return row, products, nil
}

// PushDayRecharge ports DayRechargeHandler.pushInfo (DETAIL,
// DayRechargeInfoResponse 2900001).
func (s *Service) PushDayRecharge(ctx context.Context, playerID int64) (proto.Message, error) {
	row, products, err := s.getDayRechargeEntity(ctx, playerID)
	if err != nil {
		return nil, err
	}
	return &pb.DayRechargeInfoResponse{
		BuyAll:      row.BuyAll,
		DayRecharge: append([]int32{}, products...),
		FreeReward:  row.FreeReward,
		BuyRound:    row.BuyRound,
	}, nil
}

// DayRechargeReward ports DayRechargeHandler.reward
// (DayRechargeRewardRequest/Response 2900002): already claimed -> 2900002,
// otherwise mark free_reward persisted and grant battleConst
// everyday_free_reward via ThingAdd NORMAL with
// GameCause.EVERYDAY_RECHARGE_FREE_REWARD.
func (s *Service) DayRechargeReward(ctx context.Context, pid int64) (proto.Message, error) {
	row, _, err := s.getDayRechargeEntity(ctx, pid)
	if err != nil {
		return nil, err
	}
	if row.FreeReward {
		return nil, bizerr.New(bizerr.DayRechargeReceivedFreeReward)
	}
	row.FreeReward = true
	if err := s.dayRecharges.Update(ctx, row); err != nil {
		return nil, err
	}
	items := s.tables.BattleConst.Items("everyday_free_reward")
	if _, err := s.ThingAddCause(ctx, pid, items, NoticeNormal, GameCauseEverydayRechargeFreeReward, ""); err != nil {
		return nil, err
	}
	return &pb.DayRechargeRewardResponse{FreeReward: row.FreeReward}, nil
}

// rechargeDayRechargeOrdering ports DayRechargeRechargeService
// (ProductType.EVERYDAY_RECHARGE).
type rechargeDayRechargeOrdering struct{}

func (rechargeDayRechargeOrdering) productType() int32 {
	return RechargeProductTypeEveryday
}

// dayRechargeProductParam parses RechargeProduct.productParam as int (Java
// Integer.parseInt); a malformed value surfaces as REQUEST_FAILED.
func dayRechargeProductParam(cfg *design.RechargeProductRow) (int, error) {
	n, err := strconv.Atoi(strings.TrimSpace(cfg.ProductParam))
	if err != nil {
		return 0, bizerr.New(bizerr.RequestFailed)
	}
	return n, nil
}

func (rechargeDayRechargeOrdering) checkOrdering(ctx context.Context, s *Service, pid int64, cfg *design.RechargeProductRow, productData string) error {
	row, products, err := s.getDayRechargeEntity(ctx, pid)
	if err != nil {
		return err
	}
	dayCfg, ok := s.tables.DayRecharge.GetInProductIDIndex(cfg.ID)
	if !ok {
		return bizerr.New(bizerr.DesignNotFound)
	}
	if dayCfg.Round != row.BuyRound {
		return bizerr.New(bizerr.DayRechargeRoundWrong)
	}
	param, err := dayRechargeProductParam(cfg)
	if err != nil {
		return err
	}
	if param == 1 {
		if row.BuyAll {
			return bizerr.New(bizerr.DayRechargeRewardWrong)
		}
	} else {
		for _, id := range products {
			if id == cfg.ID {
				return bizerr.New(bizerr.DayRechargeRewardWrong)
			}
		}
	}
	return nil
}

func (rechargeDayRechargeOrdering) buySuccess(ctx context.Context, s *Service, pid int64, recharge *store.Recharge, outRewards *[]design.Item) error {
	cfg := s.tables.RechargeProduct.Get(recharge.ProductID)
	if cfg == nil {
		return bizerr.New(bizerr.DesignNotFound)
	}
	row, products, err := s.getDayRechargeEntity(ctx, pid)
	if err != nil {
		return err
	}
	param, err := dayRechargeProductParam(cfg)
	if err != nil {
		return err
	}
	if param == 1 {
		row.BuyAll = true
	} else {
		products = append(products, recharge.ProductID)
	}
	roundRows, ok := s.tables.DayRecharge.GetInRoundCollector(row.BuyRound)
	if !ok {
		return bizerr.New(bizerr.DesignNotFound)
	}
	if row.BuyAll || len(products) >= len(roundRows)-1 {
		if s.tables.DayRecharge.FindInRoundCollector(row.BuyRound+1) != nil {
			row.BuyRound++
			row.BuyAll = false
			products = nil
		}
	}
	row.DayRechargeJSON = encodeDayRechargeProducts(products)
	if err := s.dayRecharges.Update(ctx, row); err != nil {
		return err
	}
	s.pushToPlayer(pid, &pb.DayRechargeBuyMessage{
		BuyAll:      row.BuyAll,
		DayRecharge: append([]int32{}, products...),
		BuyRound:    row.BuyRound,
	})
	return nil
}

func (rechargeDayRechargeOrdering) afterAnyBuySuccess(ctx context.Context, s *Service, pid int64, recharge *store.Recharge) error {
	return nil
}
