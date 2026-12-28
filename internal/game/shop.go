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

// ShopEnum values (module.shop.constant.ShopEnum).
const (
	ShopRecruitPoint    int32 = 10001
	ShopEquipMaterials  int32 = 10002
	ShopVillagePoints   int32 = 10003
	ShopPurgatoryPoints int32 = 10004
	ShopZbgDiamond      int32 = 10005
	ShopDailyGift       int32 = 10006
	ShopZbgTehui        int32 = 10007
	ShopZbgDaily        int32 = 10008
	ShopZbgWeekly       int32 = 10009
	ShopDiamond         int32 = 10010
)

// shopEnumIDs is the full ShopEnum id set (ShopEnum.valueOf).
var shopEnumIDs = map[int32]bool{
	ShopRecruitPoint:    true,
	ShopEquipMaterials:  true,
	ShopVillagePoints:   true,
	ShopPurgatoryPoints: true,
	ShopZbgDiamond:      true,
	ShopDailyGift:       true,
	ShopZbgTehui:        true,
	ShopZbgDaily:        true,
	ShopZbgWeekly:       true,
	ShopDiamond:         true,
}

// shopServiceIDs are the registered AbstractShopService subclasses
// (RecruitShopService, EquipMaterialsService, VillagePointsShopService,
// PurgatoryPointsShopService, DiamondShopService) in ShopEnum declaration
// order (Java iterates a HashMap keyed by enum identities).
var shopServiceIDs = []int32{
	ShopRecruitPoint,
	ShopEquipMaterials,
	ShopVillagePoints,
	ShopPurgatoryPoints,
	ShopDiamond,
}

// productDetailData ports module.shop.struct.ProductDetailData; the JSON field
// names match Java Gson encoding of Map<Integer, ProductDetailData>.
type productDetailData struct {
	ProductID int32 `json:"productId"`
	BuyNum    int32 `json:"buyNum"`
	FreeNum   int32 `json:"freeNum"`
	AdvNum    int32 `json:"advNum"`
}

// parseProductDetail decodes shop_player.product_detail.
func parseProductDetail(raw string) (map[int32]*productDetailData, error) {
	out := map[int32]*productDetailData{}
	s := strings.TrimSpace(raw)
	if s == "" || s == "null" {
		return out, nil
	}
	if err := json.Unmarshal([]byte(s), &out); err != nil {
		return nil, fmt.Errorf("parse shop product_detail %q: %w", raw, err)
	}
	if out == nil {
		out = map[int32]*productDetailData{}
	}
	for id, p := range out {
		if p == nil {
			out[id] = &productDetailData{ProductID: id}
		} else if p.ProductID == 0 {
			p.ProductID = id
		}
	}
	return out, nil
}

// encodeProductDetail encodes shop_player.product_detail like Gson
// Map<Integer, ProductDetailData>, with keys in ascending productId order
// (Java HashMap bucket order for small Integer keys).
func encodeProductDetail(products map[int32]*productDetailData) string {
	if len(products) == 0 {
		return "{}"
	}
	ids := make([]int32, 0, len(products))
	for id := range products {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	var b strings.Builder
	b.WriteByte('{')
	for i, id := range ids {
		p := products[id]
		if p == nil {
			p = &productDetailData{ProductID: id}
		}
		if i > 0 {
			b.WriteByte(',')
		}
		fmt.Fprintf(&b, `"%d":{"productId":%d,"buyNum":%d,"freeNum":%d,"advNum":%d}`,
			id, p.ProductID, p.BuyNum, p.FreeNum, p.AdvNum)
	}
	b.WriteByte('}')
	return b.String()
}

// buildPbProduct ports AbstractShopService.build(ProductDetailData).
func buildPbProduct(p *productDetailData) *pb.PbProduct {
	return &pb.PbProduct{
		ProductId: p.ProductID,
		BoughtNum: int64(p.BuyNum),
		FreeNum:   p.FreeNum,
		AdvNum:    p.AdvNum,
	}
}

// ---------- time helpers (TimeSetting / DateTimeUtil) ----------

// tomorrowOTime ports TimeSetting.tomorrowOTime: tomorrow 00:00 + 05:00
// (DateTimeUtil.tomorrowZeroMillis + ONE_HOUR_MILLIS * oclock).
func tomorrowOTime(now time.Time) time.Time {
	y, m, d := now.Date()
	zero := time.Date(y, m, d, 0, 0, 0, 0, now.Location())
	return zero.Add(24*time.Hour + time.Duration(dayResetHour)*time.Hour)
}

// nextMonthZeroMillis ports DateTimeUtil.nextMonthZeroMillis: the first day of
// next month at 00:00 (Java Calendar.set(MONTH, month+1) is lenient, so
// December rolls over to January of the next year).
func nextMonthZeroMillis(now time.Time) time.Time {
	y, m, _ := now.Date()
	return time.Date(y, m+1, 1, 0, 0, 0, 0, now.Location())
}

// nextMonthOTime ports TimeSetting.nextMonthOTime: nextMonthZeroMillis + 05:00.
func nextMonthOTime(now time.Time) time.Time {
	return nextMonthZeroMillis(now).Add(time.Duration(dayResetHour) * time.Hour)
}

// ---------- ShopSystemService ----------

// calculateShopResetTime ports ShopSystemService.calculateResetTime. ShopType
// config is required (Java shopTypeCache.getOrThrow -> DesignNotFound).
func (s *Service) calculateShopResetTime(ctx context.Context, shopID int32, now time.Time) (time.Time, error) {
	cfg := s.tables.ShopType.Get(shopID)
	if cfg == nil {
		return time.Time{}, bizerr.New(bizerr.DesignNotFound)
	}
	switch cfg.ResetType {
	case 1:
		return tomorrowOTime(now), nil
	case 2:
		return nextWeekMondayOTime(now), nil
	case 3:
		return nextMonthOTime(now), nil
	case 4:
		return tomorrowOTime(now).AddDate(0, 0, 2), nil
	case 5:
		return s.shopResetTimeByOpening(ctx, 7, now)
	}
	// else: LocalDateTimeUtil.ofEpochMilli(nextMonthZeroMillis + ONE_WEEK_MILLIS * 400)
	return nextMonthZeroMillis(now).Add(time.Duration(400) * 7 * 24 * time.Hour), nil
}

// shopResetTimeByOpening ports ShopSystemService.resetTimeByOpening: openTime
// plus (openedDay + day - openedDay % day) days.
func (s *Service) shopResetTimeByOpening(ctx context.Context, day int32, now time.Time) (time.Time, error) {
	si, err := s.mainServerInfo(ctx)
	if err != nil {
		return time.Time{}, err
	}
	openedDay := s.openedDay(si, now)
	resetDays := openedDay + day - openedDay%day
	return si.OpenTime.In(now.Location()).AddDate(0, 0, int(resetDays)), nil
}

// getShopSystem ports ShopSystemService.getEntity (OneToOneService<ShopSystem>):
// createWhenNull (configRound=1, increaseRound=1, nextReset=calculateResetTime)
// inserts the row when missing; when now > nextReset the rounds advance
// (configRound falls back to 1 when the new round has no product 1 config) and
// nextReset is recalculated.
func (s *Service) getShopSystem(ctx context.Context, shopID int32) (*store.ShopSystem, error) {
	row, err := s.shopSystems.Get(ctx, shopID)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	if row == nil {
		next, err := s.calculateShopResetTime(ctx, shopID, now)
		if err != nil {
			return nil, err
		}
		row = &store.ShopSystem{
			ShopID:        shopID,
			ConfigRound:   1,
			IncreaseRound: 1,
			NextReset:     next,
		}
		if err := s.shopSystems.Insert(ctx, row); err != nil {
			if !store.IsDuplicateKey(err) {
				return nil, err
			}
			if row, err = s.shopSystems.Get(ctx, shopID); err != nil {
				return nil, err
			}
			if row == nil {
				return nil, fmt.Errorf("shop_system row %d missing after duplicate insert", shopID)
			}
		}
	}
	if time.Now().After(row.NextReset) {
		row.IncreaseRound++
		row.ConfigRound++
		if s.tables.ExchangeShop.FindInShopIdRoundProductId(shopID, row.ConfigRound, 1) == nil {
			row.ConfigRound = 1
		}
		next, err := s.calculateShopResetTime(ctx, shopID, time.Now())
		if err != nil {
			return nil, err
		}
		row.NextReset = next
		if err := s.shopSystems.Update(ctx, row); err != nil {
			return nil, err
		}
	}
	return row, nil
}

// ---------- ShopPlayerService / AbstractShopService ----------

// getShopPlayer ports ShopPlayerService.getEntity + AbstractShopService.
// getShopPlayer: get the (pid, shopId) row (create with empty product detail
// when missing), then reset the product detail when the shop's increaseRound
// differs from the player's increaseRound. Returns the row and its decoded
// product detail map.
func (s *Service) getShopPlayer(ctx context.Context, pid int64, shopID int32) (*store.ShopPlayer, map[int32]*productDetailData, error) {
	row, err := s.shopPlayers.GetByKeys(ctx, pid, shopID)
	if err != nil {
		return nil, nil, err
	}
	if row == nil {
		row = &store.ShopPlayer{
			Pid:               pid,
			ShopID:            shopID,
			ProductDetailJSON: "{}",
		}
		if err := s.shopPlayers.Insert(ctx, row); err != nil {
			if !store.IsDuplicateKey(err) {
				return nil, nil, err
			}
			if row, err = s.shopPlayers.GetByKeys(ctx, pid, shopID); err != nil {
				return nil, nil, err
			}
			if row == nil {
				return nil, nil, fmt.Errorf("shop_player row (%d,%d) missing after duplicate insert", pid, shopID)
			}
		}
	}
	sys, err := s.getShopSystem(ctx, shopID)
	if err != nil {
		return nil, nil, err
	}
	if sys.IncreaseRound != row.IncreaseRound {
		row.ProductDetailJSON = "{}"
		row.IncreaseRound = sys.IncreaseRound
		if err := s.shopPlayers.Update(ctx, row); err != nil {
			return nil, nil, err
		}
	}
	products, err := parseProductDetail(row.ProductDetailJSON)
	if err != nil {
		return nil, nil, err
	}
	return row, products, nil
}

// shopLimitCondition ports ShopSystemService.limitCondition(pid, condition):
// key 0 always true; 1 recharge_player.buy_products contains value; 2 role
// level; 3 vip level; 4 opened day; 5 purgatory level (read-only table until
// the purgatory module is migrated); 6 village level via getVillageEntity;
// 7 first_recharge has any recharge data. Any other key is false.
func (s *Service) shopLimitCondition(ctx context.Context, pid int64, cond design.Keyv, now time.Time) (bool, error) {
	value := int32(cond.Value)
	switch cond.Key {
	case 0:
		return true, nil
	case 1:
		row, err := s.getRechargePlayerEntity(ctx, pid)
		if err != nil {
			return false, err
		}
		for _, p := range parseRechargeBuyProducts(row.BuyProductsJSON) {
			if p == value {
				return true, nil
			}
		}
		return false, nil
	case 2, 3:
		p, err := s.players.GetByID(ctx, pid)
		if err != nil {
			return false, err
		}
		if p == nil {
			return false, nil
		}
		if cond.Key == 2 {
			return p.Level >= value, nil
		}
		return p.VipLevel >= value, nil
	case 4:
		si, err := s.mainServerInfo(ctx)
		if err != nil {
			return false, err
		}
		return s.openedDay(si, now) >= value, nil
	case 5:
		level, err := s.shopConds.PurgatoryLevel(ctx, pid)
		if err != nil {
			return false, err
		}
		return level >= value, nil
	case 6:
		village, err := s.getVillageEntity(ctx, pid)
		if err != nil {
			return false, err
		}
		return village.Level >= value, nil
	case 7:
		_, datas, err := s.getFirstRechargeEntity(ctx, pid)
		if err != nil {
			return false, err
		}
		return len(datas) > 0, nil
	}
	return false, nil
}

// ---------- ShopHandler ----------

// PushExchangeShop ports ShopHandler.pushInfo (DETAIL, ExchangeShopInfoResponse
// 2400001): one PbShop per registered shop service with next reset time,
// config round and the player's product detail entries. getShopPlayer /
// getShopSystem create their rows on demand, like Java.
func (s *Service) PushExchangeShop(ctx context.Context, playerID int64) (proto.Message, error) {
	resp := &pb.ExchangeShopInfoResponse{}
	for _, shopID := range shopServiceIDs {
		_, products, err := s.getShopPlayer(ctx, playerID, shopID)
		if err != nil {
			return nil, err
		}
		sys, err := s.getShopSystem(ctx, shopID)
		if err != nil {
			return nil, err
		}
		pbShop := &pb.PbShop{
			ShopId:    shopID,
			ResetTime: sys.NextReset.UnixMilli(),
			Round:     sys.ConfigRound,
		}
		ids := make([]int32, 0, len(products))
		for id := range products {
			ids = append(ids, id)
		}
		sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
		for _, id := range ids {
			pbShop.Products = append(pbShop.Products, buildPbProduct(products[id]))
		}
		resp.Shops = append(resp.Shops, pbShop)
	}
	si, err := s.mainServerInfo(ctx)
	if err != nil {
		return nil, err
	}
	resp.OpenDay = s.openedDay(si, time.Now())
	return resp, nil
}

// ExchangeShopExchange ports ShopHandler.exchange (2400002):
//   - unknown shopId -> EXCHANGE_SHOP_ID_WRONG(shopId)
//   - ShopEnum value without a registered service (10005..10009): Java NPE ->
//     REQUEST_FAILED
//   - product config missing in the current round: Java NPE -> REQUEST_FAILED
//   - closeDay > 0 and openedDay > closeDay -> EXCHANGE_PRODUCT_CANNOT_BUY
//   - condition not met -> EXCHANGE_CONDITION_INCORRECT
//   - free times -> adv times (posts WATCH_ADV too) -> paid (limit check when
//     limit != 0, cost when cost.num > 0) -> EXCHANGE_ACHIEVE_LIMIT
//   - reward granted with TIPS notice / GameCause.EXCHANGE_PRODUCT; task event
//     EXCHANGE_SHOP (+ WATCH_ADV when the adv branch was used).
func (s *Service) ExchangeShopExchange(ctx context.Context, pid int64, shopID, productID, exchangeNum int32) (*pb.ExchangeShopExchangeResponse, error) {
	if !shopEnumIDs[shopID] {
		return nil, bizerr.New(bizerr.ExchangeShopIdWrong, strconv.Itoa(int(shopID)))
	}
	registered := false
	for _, id := range shopServiceIDs {
		if id == shopID {
			registered = true
			break
		}
	}
	if !registered {
		// Java: AbstractShopService.getService(shopEnum) returns null -> NPE.
		return nil, bizerr.New(bizerr.RequestFailed)
	}
	row, products, err := s.getShopPlayer(ctx, pid, shopID)
	if err != nil {
		return nil, err
	}
	product := products[productID]
	if product == nil {
		product = &productDetailData{ProductID: productID}
		products[productID] = product
		// Java keeps the new entry in the JvmCache entity even when a later
		// check fails; persist it here so later reads (DETAIL push) match.
		row.ProductDetailJSON = encodeProductDetail(products)
		if err := s.shopPlayers.Update(ctx, row); err != nil {
			return nil, err
		}
	}
	sys, err := s.getShopSystem(ctx, shopID)
	if err != nil {
		return nil, err
	}
	cfg := s.tables.ExchangeShop.FindInShopIdRoundProductId(shopID, sys.ConfigRound, product.ProductID)
	if cfg == nil {
		// Java: exchangeShopCfg is null -> NPE on getCloseDay().
		return nil, bizerr.New(bizerr.RequestFailed)
	}
	now := time.Now()
	if cfg.CloseDay > 0 {
		si, err := s.mainServerInfo(ctx)
		if err != nil {
			return nil, err
		}
		if !(cfg.CloseDay >= s.openedDay(si, now)) {
			return nil, bizerr.New(bizerr.ExchangeProductCannotBuy)
		}
	}
	ok, err := s.shopLimitCondition(ctx, pid, cfg.Condition, now)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, bizerr.New(bizerr.ExchangeConditionIncorrect)
	}

	watchAdv := false
	num := exchangeNum
	if product.FreeNum+num <= cfg.FreeTimes {
		product.FreeNum += num
	} else if product.AdvNum+num <= cfg.Advertising {
		product.AdvNum += num
		watchAdv = true
	} else {
		if cfg.Limit != 0 {
			if product.BuyNum+num > cfg.Limit {
				return nil, bizerr.New(bizerr.ExchangeAchieveLimit)
			}
		}
		if cfg.Cost.Num > 0 {
			costs := []design.Item{{Item: cfg.Cost.Item, Num: cfg.Cost.Num * int64(num)}}
			if _, err := s.ThingCostCause(ctx, pid, costs, NoticeSilent, GameCauseExchangeProduct, ""); err != nil {
				return nil, err
			}
		}
		product.BuyNum += num
	}

	row.ProductDetailJSON = encodeProductDetail(products)
	if err := s.shopPlayers.Update(ctx, row); err != nil {
		return nil, err
	}
	rewards := []design.Item{{Item: cfg.Product.Item, Num: cfg.Product.Num * int64(num)}}
	receipt, err := s.ThingAddCause(ctx, pid, rewards, NoticeTips, GameCauseExchangeProduct, "")
	if err != nil {
		return nil, err
	}
	changes := []taskChange{taskChangeOf(TaskExchangeShop, nil, int64(num))}
	if watchAdv {
		changes = append(changes, taskChangeOfDefault(TaskWatchAdv))
	}
	s.emitTaskChanges(ctx, pid, changes)
	return &pb.ExchangeShopExchangeResponse{
		ShopId:      shopID,
		Product:     buildPbProduct(product),
		Receipt:     buildPbThingReceipt(receipt),
		ExchangeNum: num,
	}, nil
}
