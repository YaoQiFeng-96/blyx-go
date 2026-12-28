package game

import (
	"context"
	"encoding/json"
	"fmt"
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

// treasureData mirrors module.treasureHouse.struct.TreasureData, the Gson
// productData of TreasureHouse recharge orders: {"shopId":N,"chooseReward":M}.
type treasureData struct {
	ShopID       int32 `json:"shopId"`
	ChooseReward int32 `json:"chooseReward"`
}

// parseTreasureData ports GsonUtil.parseJson(productData, TreasureData.class):
// blank/null yields a default instance; invalid JSON propagates as a handler
// failure (REQUEST_FAILED).
func parseTreasureData(raw string) (*treasureData, error) {
	td := &treasureData{}
	s := strings.TrimSpace(raw)
	if s == "" || s == "null" {
		return td, nil
	}
	if err := json.Unmarshal([]byte(s), td); err != nil {
		return nil, bizerr.New(bizerr.RequestFailed)
	}
	return td, nil
}

// parseTreasureDetail decodes a Gson Map<Integer,Integer> column
// (product_detail / limit_product_detail).
func parseTreasureDetail(raw string) map[int32]int32 {
	out := map[int32]int32{}
	s := strings.TrimSpace(raw)
	if s == "" || s == "null" {
		return out
	}
	if err := json.Unmarshal([]byte(s), &out); err != nil {
		return map[int32]int32{}
	}
	if out == nil {
		out = map[int32]int32{}
	}
	return out
}

// encodeTreasureDetail encodes a Map<Integer,Integer> column with keys in
// ascending numeric order (Java Gson HashMap iteration order differs for
// large keys; read path accepts any order).
func encodeTreasureDetail(m map[int32]int32) string {
	if len(m) == 0 {
		return "{}"
	}
	keys := make([]int32, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })
	var b strings.Builder
	b.WriteByte('{')
	for i, k := range keys {
		if i > 0 {
			b.WriteByte(',')
		}
		fmt.Fprintf(&b, `"%d":%d`, k, m[k])
	}
	b.WriteByte('}')
	return b.String()
}

// getTreasureEntity ports TreasureService.getEntity (OneToManyService keyed by
// pid + shopId): missing row is created with period=1, empty maps and
// nextResetTime=now; when nextResetTime is before now the period advances (to
// 1 when the next period has no config), productDetail is cleared (lifetime
// limitProductDetail is kept), nextResetTime is recalculated via
// ShopSystemService.calculateResetTime(shopId) and the row is saved. A freshly
// created row therefore always advances immediately.
func (s *Service) getTreasureEntity(ctx context.Context, pid int64, shopID int32) (*store.Treasure, error) {
	row, err := s.treasures.GetByKeys(ctx, pid, shopID)
	if err != nil {
		return nil, err
	}
	if row == nil {
		row = &store.Treasure{
			Pid:                    pid,
			ShopID:                 shopID,
			ProductDetailJSON:      "{}",
			LimitProductDetailJSON: "{}",
			Period:                 1,
			NextReset:              time.Now(),
		}
		if err := s.treasures.Insert(ctx, row); err != nil {
			if !store.IsDuplicateKey(err) {
				return nil, err
			}
			if row, err = s.treasures.GetByKeys(ctx, pid, shopID); err != nil {
				return nil, err
			}
			if row == nil {
				return nil, fmt.Errorf("treasure row (%d,%d) missing after duplicate insert", pid, shopID)
			}
		}
	}
	now := time.Now()
	if row.NextReset.Before(now) {
		period := row.Period + 1
		if s.tables.TreasureHouse.FindInTypePeriodCollector(shopID, period) == nil {
			period = 1
		}
		next, err := s.calculateShopResetTime(ctx, shopID, now)
		if err != nil {
			return nil, err
		}
		row.Period = period
		row.ProductDetailJSON = "{}"
		row.NextReset = next
		if err := s.treasures.Update(ctx, row); err != nil {
			return nil, err
		}
	}
	return row, nil
}

// buildPbTreasureShop ports TreasureHandler.build(Treasure).
func buildPbTreasureShop(row *store.Treasure) *pb.PbRechargeShop {
	shop := &pb.PbRechargeShop{
		ShopId:    row.ShopID,
		ResetTime: row.NextReset.UnixMilli(),
		Period:    row.Period,
	}
	appendEntries := func(m map[int32]int32) {
		keys := make([]int32, 0, len(m))
		for k := range m {
			keys = append(keys, k)
		}
		sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })
		for _, k := range keys {
			shop.Product = append(shop.Product, &pb.PbKeyV{Key: k, Value: m[k]})
		}
	}
	appendEntries(parseTreasureDetail(row.ProductDetailJSON))
	appendEntries(parseTreasureDetail(row.LimitProductDetailJSON))
	return shop
}

// PushTreasureHouse ports TreasureHandler.pushInfo (DETAIL priority,
// TreasureInfoResponse 3000001): the four ZBG shops in handler order
// (ZBG_DIAMOND_SHOP, ZBG_TEHUI_SHOP, ZBG_DAILY_SHOP, ZBG_WEEKLY_SHOP) plus the
// server opened day. getTreasureEntity creates rows on demand.
func (s *Service) PushTreasureHouse(ctx context.Context, playerID int64) (proto.Message, error) {
	resp := &pb.TreasureInfoResponse{}
	for _, shopID := range []int32{ShopZbgDiamond, ShopZbgTehui, ShopZbgDaily, ShopZbgWeekly} {
		row, err := s.getTreasureEntity(ctx, playerID, shopID)
		if err != nil {
			return nil, err
		}
		resp.RechargeShops = append(resp.RechargeShops, buildPbTreasureShop(row))
	}
	si, err := s.mainServerInfo(ctx)
	if err != nil {
		return nil, err
	}
	resp.ServerOpenDay = s.openedDay(si, time.Now())
	return resp, nil
}

// TreasureTakeReward ports TreasureHandler.takeReward (3000003):
//   - cfg = TreasureHouse.GetInTypePeriodRewardIdIndex(shopId, period, rewardId)
//     (missing -> DESIGN_NOT_FOUND)
//   - takeNum = productDetail[rewardId] when limitType==1, else
//     limitProductDetail[rewardId] when limitNum==2 (faithful Java bug: the
//     second branch checks limitNum instead of limitType)
//   - takeNum >= limitNum -> TREASURE_BUY_LIMIT(3000002)
//   - productDetail[rewardId] = takeNum+1 (always productDetail) saved, then
//     cfg.reward granted with NORMAL notice and GameCause.TREASURE_FREE_REWARD
func (s *Service) TreasureTakeReward(ctx context.Context, pid int64, shopID, rewardID int32) (*pb.TreasureTakeRewardResponse, error) {
	treasure, err := s.getTreasureEntity(ctx, pid, shopID)
	if err != nil {
		return nil, err
	}
	cfg, ok := s.tables.TreasureHouse.GetInTypePeriodRewardIdIndex(shopID, treasure.Period, rewardID)
	if !ok {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	product := parseTreasureDetail(treasure.ProductDetailJSON)
	limitProduct := parseTreasureDetail(treasure.LimitProductDetailJSON)
	takeNum := int32(0)
	if cfg.LimitType == 1 {
		takeNum = product[rewardID]
	} else if cfg.LimitNum == 2 {
		takeNum = limitProduct[rewardID]
	}
	if takeNum >= cfg.LimitNum {
		return nil, bizerr.New(bizerr.TreasureBuyLimit)
	}
	product[rewardID] = takeNum + 1
	treasure.ProductDetailJSON = encodeTreasureDetail(product)
	if err := s.treasures.Update(ctx, treasure); err != nil {
		return nil, err
	}
	if _, err := s.ThingAddCause(ctx, pid, cfg.Reward, NoticeNormal, GameCauseTreasureFreeReward, ""); err != nil {
		return nil, err
	}
	return &pb.TreasureTakeRewardResponse{
		ShopId:  shopID,
		Product: &pb.PbKeyV{Key: rewardID, Value: takeNum + 1},
	}, nil
}

// treasureConditionSatisfy ports ShopSystemService.limitCondition(pid,
// List<Keyv>): keys 5/6 return immediately from inside the loop (Java
// `return`), other keys update result and break on false; an empty condition
// list yields false.
func (s *Service) treasureConditionSatisfy(ctx context.Context, pid int64, conds []design.Keyv, now time.Time) (bool, error) {
	result := false
	for _, keyv := range conds {
		ok, err := s.shopLimitCondition(ctx, pid, keyv, now)
		if err != nil {
			return false, err
		}
		if keyv.Key == 5 || keyv.Key == 6 {
			return ok, nil
		}
		result = ok
		if !result {
			break
		}
	}
	return result, nil
}

// ---------- TreasureRechargeService (ProductType.TREASURE_RECHARGE = 5) ----------

// rechargeTreasureOrdering ports module.treasureHouse.service.TreasureRechargeService
// (珍宝阁普通商品购买) plus the per-shop TreasureAbsRechargeService subclasses
// (only ZBG_DIAMOND_SHOP / TreasureDiamondService exists; its checkOrdering is
// a no-op and its buySuccess adds cfg.reward when purchase history
// (recharge_player.buy_products) already contains the product, i.e. on repeat
// purchases, because buySuccess runs before recordRecharge).
type rechargeTreasureOrdering struct{}

func (rechargeTreasureOrdering) productType() int32 { return RechargeProductTypeTreasure }

func (rechargeTreasureOrdering) checkOrdering(ctx context.Context, s *Service, pid int64, cfg *design.RechargeProductRow, productData string) error {
	td, err := parseTreasureData(productData)
	if err != nil {
		return err
	}
	treasure, err := s.getTreasureEntity(ctx, pid, td.ShopID)
	if err != nil {
		return err
	}
	thCfg, ok := s.tables.TreasureHouse.GetInTypePeriodRechargeIdIndex(td.ShopID, treasure.Period, cfg.ID)
	if !ok {
		return bizerr.New(bizerr.DesignNotFound)
	}
	sat, err := s.treasureConditionSatisfy(ctx, pid, thCfg.Condition, time.Now())
	if err != nil {
		return err
	}
	if !sat {
		return bizerr.New(bizerr.TreasureBuyConditionSatisfy)
	}
	product := parseTreasureDetail(treasure.ProductDetailJSON)
	limitProduct := parseTreasureDetail(treasure.LimitProductDetailJSON)
	// Faithful Java quirk: the limit counters are read by TreasureHouseCfg.id
	// here while buySuccess writes them by recharge productId.
	if thCfg.LimitType == 1 {
		if product[thCfg.ID] >= thCfg.LimitNum {
			return bizerr.New(bizerr.TreasureBuyLimit)
		}
	} else if thCfg.LimitType == 2 {
		if limitProduct[thCfg.ID] >= thCfg.LimitNum {
			return bizerr.New(bizerr.TreasureBuyLimit)
		}
	}
	return nil
}

func (rechargeTreasureOrdering) buySuccess(ctx context.Context, s *Service, pid int64, recharge *store.Recharge, outRewards *[]design.Item) error {
	td, err := parseTreasureData(recharge.ProductData)
	if err != nil {
		return err
	}
	treasure, err := s.getTreasureEntity(ctx, pid, td.ShopID)
	if err != nil {
		return err
	}
	thCfg, ok := s.tables.TreasureHouse.GetInTypePeriodRechargeIdIndex(td.ShopID, treasure.Period, recharge.ProductID)
	if !ok {
		return bizerr.New(bizerr.DesignNotFound)
	}
	product := parseTreasureDetail(treasure.ProductDetailJSON)
	limitProduct := parseTreasureDetail(treasure.LimitProductDetailJSON)
	buyNum := int32(0)
	if thCfg.LimitType == 1 {
		product[recharge.ProductID]++
		buyNum = product[recharge.ProductID]
		treasure.ProductDetailJSON = encodeTreasureDetail(product)
	} else if thCfg.LimitType == 2 {
		limitProduct[recharge.ProductID]++
		buyNum = limitProduct[recharge.ProductID]
		treasure.LimitProductDetailJSON = encodeTreasureDetail(limitProduct)
	}
	if err := s.treasures.Update(ctx, treasure); err != nil {
		return err
	}
	if td.ShopID == ShopZbgDiamond {
		rp, err := s.getRechargePlayerEntity(ctx, pid)
		if err != nil {
			return err
		}
		if rechargeBuyContains(parseRechargeBuyProducts(rp.BuyProductsJSON), recharge.ProductID) {
			*outRewards = append(*outRewards, thCfg.Reward...)
		}
	}
	s.pushToPlayer(pid, &pb.TreasureBuyMessage{
		ShopId:  td.ShopID,
		Product: &pb.PbKeyV{Key: recharge.ProductID, Value: buyNum},
	})
	// 增加特权
	rpCfg := s.tables.RechargeProduct.Get(recharge.ProductID)
	if rpCfg == nil {
		return bizerr.New(bizerr.DesignNotFound)
	}
	if rpCfg.ProductParam == "" {
		return nil
	}
	privID, err := strconv.ParseInt(strings.TrimSpace(rpCfg.ProductParam), 10, 32)
	if err != nil {
		return bizerr.New(bizerr.RequestFailed)
	}
	vip, err := s.getVipEntity(ctx, pid)
	if err != nil {
		return err
	}
	privilegeList := decodeVipIntList(vip.PrivilegeListJSON)
	for _, v := range privilegeList {
		if v == int32(privID) {
			return nil
		}
	}
	privilegeList = append(privilegeList, int32(privID))
	vip.PrivilegeListJSON = encodeJSON(privilegeList, "[]")
	return s.privilegeBoosts.Update(ctx, vip)
}

func (rechargeTreasureOrdering) afterAnyBuySuccess(context.Context, *Service, int64, *store.Recharge) error {
	return nil
}
