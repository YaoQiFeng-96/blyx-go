package game

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"sort"
	"strconv"
	"strings"
	"time"

	"google.golang.org/protobuf/proto"

	pb "github.com/YaoQiFeng-96/blyx-go/gen/pb"
	"github.com/YaoQiFeng-96/blyx-go/internal/bizerr"
	"github.com/YaoQiFeng-96/blyx-go/internal/design"
	"github.com/YaoQiFeng-96/blyx-go/internal/eventbus"
	"github.com/YaoQiFeng-96/blyx-go/internal/store"
)

// ProductType values ported from module.recharge.constant.ProductType.
const (
	RechargeProductTypeNormal          int32 = 1
	RechargeProductTypeTongXingZheng   int32 = 2
	RechargeProductTypeAdvPrivilege    int32 = 3
	RechargeProductTypeEveryday        int32 = 4
	RechargeProductTypeTreasure        int32 = 5
	RechargeProductTypeTrainGodToken   int32 = 6
	RechargeProductTypeTongTianTa      int32 = 7
	RechargeProductTypeXianShiLiBao    int32 = 8
	RechargeProductTypeChengZhangJiJin int32 = 9
	RechargeProductTypeFirstRecharge   int32 = 10
	RechargeProductTypePrivilegeNormal int32 = 11
	RechargeProductTypeZhiGou          int32 = 12
	RechargeProductTypeZhanLingExp     int32 = 13
	RechargeProductTypeZhanLingGoal    int32 = 14
)

// RechargeStatus values (module.recharge.constant.RechargeStatus).
const (
	RechargeStatusUnhandle int32 = 0
	RechargeStatusSuccess  int32 = 1
	RechargeStatusFail     int32 = 2
)

// VoucherItemID is Common.VOUCHER (代金券（单位分）, kind 200 bag item).
const VoucherItemID int32 = 2000011

// RechargeCallbackSuccess / RechargeCallbackRepeat are the ServerResponseCode
// values returned by the HTTP recharge callback (0 SUCCESS, 1900001 订单重复).
const (
	RechargeCallbackSuccess int32 = 0
	RechargeCallbackRepeat  int32 = 1900001
)

const rechargeOneDayMillis int64 = 86400000

// rechargeOrderingService ports module.recharge.service.RechargeOrderingService.
type rechargeOrderingService interface {
	productType() int32
	checkOrdering(ctx context.Context, s *Service, pid int64, cfg *design.RechargeProductRow, productData string) error
	buySuccess(ctx context.Context, s *Service, pid int64, recharge *store.Recharge, outRewards *[]design.Item) error
	afterAnyBuySuccess(ctx context.Context, s *Service, pid int64, recharge *store.Recharge) error
}

// registerRechargeOrderings wires the ordering services whose product modules
// have been migrated. Products of other types fail checkOrdering with
// RECHARGE_SERVICE_MISS (1900001) just like Java's missing Spring bean map entry.
func (s *Service) registerRechargeOrderings() {
	s.rechargeOrderings = map[int32]rechargeOrderingService{
		RechargeProductTypeNormal:          rechargeNormalOrdering{},
		RechargeProductTypeEveryday:        rechargeDayRechargeOrdering{},
		RechargeProductTypeXianShiLiBao:    rechargeXianShiLiBaoOrdering{},
		RechargeProductTypeFirstRecharge:   rechargeFirstRechargeOrdering{},
		RechargeProductTypePrivilegeNormal: rechargePrivilegeNormalOrdering{},
		RechargeProductTypeTreasure:        rechargeTreasureOrdering{},
		RechargeProductTypeTongTianTa:      rechargeTongTianTaOrdering{},
		RechargeProductTypeChengZhangJiJin: rechargeChengZhangJiJinOrdering{},
		RechargeProductTypeZhiGou:          rechargeZhiGouOrdering{},
		RechargeProductTypeZhanLingExp:     rechargeZhanLingExpOrdering{},
		RechargeProductTypeZhanLingGoal:    rechargeZhanLingGoalOrdering{},
	}
}

// sortedRechargeOrderings mirrors Java's HashMap<Integer, RechargeOrderingService>
// iteration order for the small productType keys (ascending).
func (s *Service) sortedRechargeOrderings() []rechargeOrderingService {
	keys := make([]int32, 0, len(s.rechargeOrderings))
	for k := range s.rechargeOrderings {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })
	out := make([]rechargeOrderingService, 0, len(keys))
	for _, k := range keys {
		out = append(out, s.rechargeOrderings[k])
	}
	return out
}

// parseRechargeBuyProducts parses the Gson Set<Integer> JSON array.
func parseRechargeBuyProducts(raw string) []int32 {
	s := strings.TrimSpace(raw)
	if s == "" || s == "null" {
		return nil
	}
	var out []int32
	if err := json.Unmarshal([]byte(s), &out); err != nil {
		return nil
	}
	return out
}

// encodeRechargeBuyProducts encodes the set as a JSON int array in ascending
// order (Java Gson Set<Integer> serialises as [..]; Go output is sorted for
// determinism).
func encodeRechargeBuyProducts(ids []int32) string {
	seen := map[int32]bool{}
	uniq := make([]int32, 0, len(ids))
	for _, id := range ids {
		if seen[id] {
			continue
		}
		seen[id] = true
		uniq = append(uniq, id)
	}
	sort.Slice(uniq, func(i, j int) bool { return uniq[i] < uniq[j] })
	b, err := json.Marshal(uniq)
	if err != nil {
		return "[]"
	}
	return string(b)
}

func rechargeBuyContains(ids []int32, id int32) bool {
	for _, v := range ids {
		if v == id {
			return true
		}
	}
	return false
}

// getRechargePlayerEntity ports RechargePlayerService.getEntity
// (PlayerOneToOneResetableService): create the row when missing
// (daily_time=now, all amounts 0, buy_products=[]), then run doDailyReset
// when now > daily_time (daily_time advances to nextDayOTime, daily_pay and
// real_daily_pay clear). A freshly created row is immediately advanced/reset,
// matching login_sign / privilege_normal / golden_pig.
func (s *Service) getRechargePlayerEntity(ctx context.Context, pid int64) (*store.RechargePlayer, error) {
	row, err := s.rechargePlayers.Get(ctx, pid)
	if err != nil {
		return nil, err
	}
	if row == nil {
		row = &store.RechargePlayer{Pid: pid, DailyTime: time.Now(), BuyProductsJSON: "[]"}
		if err := s.rechargePlayers.Insert(ctx, row); err != nil {
			if !store.IsDuplicateKey(err) {
				return nil, err
			}
			if row, err = s.rechargePlayers.Get(ctx, pid); err != nil {
				return nil, err
			}
			if row == nil {
				row = &store.RechargePlayer{Pid: pid, DailyTime: time.Now(), BuyProductsJSON: "[]"}
			}
		}
	}
	resetNow := time.Now()
	if resetNow.After(row.DailyTime) {
		row.DailyTime = nextDayOTime(resetNow)
		row.DailyPay = 0
		row.RealDailyPay = 0
		if err := s.rechargePlayers.Update(ctx, row); err != nil {
			return nil, err
		}
	}
	return row, nil
}

// ---------- RechargeExtra (pojo.module.recharge.RechargeExtra) ----------

// rechargeExtra mirrors RechargeExtra and its "k=v#k=v" encode / MD5 sign.
type rechargeExtra struct {
	ProductID int32
	OrderID   string
	Money     int64
	OpenID    string
	PlayerID  int64
	Sign      string
	Level     int32
}

func (e rechargeExtra) encode() string {
	var b strings.Builder
	b.WriteString("productId=")
	b.WriteString(strconv.Itoa(int(e.ProductID)))
	b.WriteString("#orderId=")
	b.WriteString(e.OrderID)
	b.WriteString("#money=")
	b.WriteString(strconv.FormatInt(e.Money, 10))
	b.WriteString("#openId=")
	b.WriteString(e.OpenID)
	b.WriteString("#playerId=")
	b.WriteString(strconv.FormatInt(e.PlayerID, 10))
	b.WriteString("#sign=")
	b.WriteString(e.Sign)
	b.WriteString("#level=")
	b.WriteString(strconv.Itoa(int(e.Level)))
	return b.String()
}

// rechargeExtraSign ports RechargeExtra.buildSign + ApiUtil.jointValueToSource
// + ApiUtil.buildSign + MD5Util.getMD5: values of the five params sorted by key
// name (money, openId, orderId, playerId, productId) concatenated with signKey,
// lower-case MD5 hex.
func rechargeExtraSign(productID int32, orderID string, money int64, openID string, playerID int64, signKey string) string {
	source := strconv.FormatInt(money, 10) + openID + orderID +
		strconv.FormatInt(playerID, 10) + strconv.Itoa(int(productID)) + signKey
	sum := md5.Sum([]byte(source))
	return hex.EncodeToString(sum[:])
}

// ---------- ordering services ----------

type rechargeNormalOrdering struct{}

func (rechargeNormalOrdering) productType() int32 { return RechargeProductTypeNormal }
func (rechargeNormalOrdering) checkOrdering(context.Context, *Service, int64, *design.RechargeProductRow, string) error {
	return nil
}
func (rechargeNormalOrdering) buySuccess(context.Context, *Service, int64, *store.Recharge, *[]design.Item) error {
	return nil
}
func (rechargeNormalOrdering) afterAnyBuySuccess(context.Context, *Service, int64, *store.Recharge) error {
	return nil
}

// rechargePrivilegeNormalOrdering ports PrivilegeNormalOrderingService.
type rechargePrivilegeNormalOrdering struct{}

func (rechargePrivilegeNormalOrdering) productType() int32 {
	return RechargeProductTypePrivilegeNormal
}

func (rechargePrivilegeNormalOrdering) checkOrdering(ctx context.Context, s *Service, pid int64, cfg *design.RechargeProductRow, _ string) error {
	pnCfg := s.tables.PrivilegeNormal.GetByRechargeID(cfg.ID)
	if pnCfg == nil {
		return bizerr.New(bizerr.DesignNotFound)
	}
	_, datas, err := s.loadPrivilegeNormal(ctx, pid)
	if err != nil {
		return err
	}
	if data := datas[pnCfg.ID]; data != nil {
		// Asserts.isTrue(endTime > 0 && endTime <= now, PRIVILEGE_NORMAL_NOT_END):
		// an active or permanent privilege cannot be bought again.
		now := time.Now().UnixMilli()
		if !(data.EndTime > 0 && data.EndTime <= now) {
			return bizerr.New(bizerr.PrivilegeNormalNotEnd)
		}
	}
	return nil
}

func (rechargePrivilegeNormalOrdering) buySuccess(ctx context.Context, s *Service, pid int64, recharge *store.Recharge, outRewards *[]design.Item) error {
	pnCfg := s.tables.PrivilegeNormal.GetByRechargeID(recharge.ProductID)
	if pnCfg == nil {
		return bizerr.New(bizerr.DesignNotFound)
	}
	if outRewards != nil {
		*outRewards = append(*outRewards, pnCfg.RechargeRewards...)
		*outRewards = append(*outRewards, pnCfg.DailyRewards...)
	}
	row, datas, err := s.loadPrivilegeNormal(ctx, pid)
	if err != nil {
		return err
	}
	data := datas[pnCfg.ID]
	if data == nil {
		data = &privilegeNormalData{Id: pnCfg.ID}
		datas[pnCfg.ID] = data
	}
	data.Rewarded = true
	if pnCfg.Days > 0 {
		data.EndTime = time.Now().UnixMilli() + int64(pnCfg.Days)*rechargeOneDayMillis
	}
	row.DatasJSON = encodePrivilegeNormalDatas(datas)
	if err := s.privilegeNormals.Update(ctx, row); err != nil {
		return err
	}
	s.pushToPlayer(pid, &pb.PrivilegeNormalRechargeMessage{
		Privilege: &pb.PbPrivilegeNormalData{
			Id:       data.Id,
			Rewarded: data.Rewarded,
			EndTime:  data.EndTime,
		},
	})
	return nil
}

func (rechargePrivilegeNormalOrdering) afterAnyBuySuccess(context.Context, *Service, int64, *store.Recharge) error {
	return nil
}

// xslbGiftData ports module.promotions.p1005xianshilibao.strcut.XSLBGiftData.
type xslbGiftData struct {
	GiftID int32 `json:"giftId"`
}

func parseXSLBGiftData(raw string) (int32, bool) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return 0, false
	}
	var d xslbGiftData
	if err := json.Unmarshal([]byte(s), &d); err != nil {
		return 0, false
	}
	return d.GiftID, true
}

// getXianShiLiBaoGift ports XianShiLiBaoService.getEntity(playerId, giftId):
// delete the player's expired gifts, then return the row (pid, giftId).
func (s *Service) getXianShiLiBaoGift(ctx context.Context, pid int64, giftID int32) (*store.XianShiLiBao, error) {
	active, err := s.xslbActiveGifts(ctx, pid)
	if err != nil {
		return nil, err
	}
	return active[giftID], nil
}

// rechargeXianShiLiBaoOrdering ports XianShiLiBaoRechargeService: productData
// carries {"giftId":<id>}; buySuccess marks the gift bought and adds its
// diffReward.
type rechargeXianShiLiBaoOrdering struct{}

func (rechargeXianShiLiBaoOrdering) productType() int32 { return RechargeProductTypeXianShiLiBao }

func (rechargeXianShiLiBaoOrdering) checkOrdering(ctx context.Context, s *Service, pid int64, _ *design.RechargeProductRow, productData string) error {
	giftID, _ := parseXSLBGiftData(productData)
	gift, err := s.getXianShiLiBaoGift(ctx, pid, giftID)
	if err != nil {
		return err
	}
	if gift == nil {
		return bizerr.New(bizerr.XSLBNotEmptyCondition)
	}
	now := time.Now()
	if !(now.Before(gift.EndTime) && !gift.Buy) {
		return bizerr.New(bizerr.XSLBExpired)
	}
	return nil
}

func (rechargeXianShiLiBaoOrdering) buySuccess(ctx context.Context, s *Service, pid int64, recharge *store.Recharge, outRewards *[]design.Item) error {
	giftID, _ := parseXSLBGiftData(recharge.ProductData)
	cfg := s.tables.XianShiLiBao.Get(giftID)
	if cfg == nil {
		return bizerr.New(bizerr.DesignNotFound)
	}
	gift, err := s.getXianShiLiBaoGift(ctx, pid, giftID)
	if err != nil {
		return err
	}
	if gift == nil {
		return bizerr.New(bizerr.XSLBNotEmptyCondition)
	}
	gift.Buy = true
	if err := s.xslb.Update(ctx, gift); err != nil {
		return err
	}
	if outRewards != nil {
		*outRewards = append(*outRewards, cfg.DiffReward...)
	}
	return nil
}

func (rechargeXianShiLiBaoOrdering) afterAnyBuySuccess(context.Context, *Service, int64, *store.Recharge) error {
	return nil
}

// ---------- recharge service ----------

// checkRechargeOrdering ports RechargeService.checkOrdering: getOrThrow the
// product config (DESIGN_NOT_FOUND), then find the ordering service of its
// productType (missing -> RECHARGE_SERVICE_MISS with product id) and call its
// checkOrdering.
func (s *Service) checkRechargeOrdering(ctx context.Context, pid int64, productID int32, productData string) (*design.RechargeProductRow, error) {
	cfg := s.tables.RechargeProduct.Get(productID)
	if cfg == nil {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	ordering := s.rechargeOrderings[cfg.ProductType]
	if ordering == nil {
		return nil, bizerr.New(bizerr.RechargeServiceMiss, strconv.Itoa(int(cfg.ID)))
	}
	if err := ordering.checkOrdering(ctx, s, pid, cfg, productData); err != nil {
		return nil, err
	}
	return cfg, nil
}

// createRechargeOrder ports RechargeService.createOrder: build an order id
// "R"+yyyyMMddHHmmssSSS+random(10000..99999), insert (retry on duplicate key),
// then write extra_info with the signed RechargeExtra. PayMoney stays 0 until
// the payment callback sets it (virtual/voucher orders never do, matching
// Java).
func (s *Service) createRechargeOrder(ctx context.Context, pid int64, productID int32, productData string, virtual bool, cause int32) (*store.Recharge, error) {
	cfg := s.tables.RechargeProduct.Get(productID)
	if cfg == nil {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	player, err := s.players.GetByID(ctx, pid)
	if err != nil {
		return nil, err
	}
	if player == nil {
		return nil, bizerr.New(bizerr.PlayerNotExist, fmt.Sprint(pid))
	}
	var recharge *store.Recharge
	var insertErr error
	for attempt := 0; attempt < 10; attempt++ {
		now := time.Now()
		orderID := "R" + now.Format("20060102150405") + fmt.Sprintf("%03d", now.Nanosecond()/1e6) +
			strconv.Itoa(rand.IntN(90000)+10000)
		recharge = &store.Recharge{
			ID:            orderID,
			PlayerID:      player.ID,
			Nick:          player.Nick,
			PlayerLv:      player.Level,
			ProductID:     cfg.ID,
			ProductName:   cfg.Name,
			ProductCode:   cfg.ProductCode,
			ServerID:      player.ServerID,
			PrePayMoney:   cfg.Money,
			GiveTime:      now,
			ProductData:   productData,
			Virtual:       virtual,
			GameCause:     cause,
			GameCauseText: gameCauseText(cause),
		}
		insertErr = s.recharges.Insert(ctx, recharge)
		if insertErr == nil {
			break
		}
		if !store.IsDuplicateKey(insertErr) {
			return nil, insertErr
		}
	}
	if insertErr != nil {
		return nil, insertErr
	}
	extra := rechargeExtra{
		ProductID: recharge.ProductID,
		OrderID:   recharge.ID,
		Money:     recharge.PrePayMoney,
		OpenID:    player.OpenID,
		PlayerID:  player.ID,
		Level:     player.Level,
	}
	extra.Sign = rechargeExtraSign(extra.ProductID, extra.OrderID, extra.Money, extra.OpenID, extra.PlayerID, s.cfg.BackstageKey)
	recharge.ExtraInfo = extra.encode()
	if err := s.recharges.Update(ctx, recharge); err != nil {
		return nil, err
	}
	return recharge, nil
}

// RechargeOrder ports RechargeHandler.order (1900002): check ordering, create
// a real (non-virtual) order, return productId/orderId/extraInfo. The channel
// hook (DifChannelManager.onRecharge) is a no-op when no DifChannel is
// registered for game.channel.identity (Java "other" channel).
func (s *Service) RechargeOrder(ctx context.Context, pid int64, productID int32, productData string) (*pb.RechargeOrderResponse, error) {
	if _, err := s.checkRechargeOrdering(ctx, pid, productID, productData); err != nil {
		return nil, err
	}
	recharge, err := s.createRechargeOrder(ctx, pid, productID, productData, false, GameCauseRecharge)
	if err != nil {
		return nil, err
	}
	return &pb.RechargeOrderResponse{
		ProductId: recharge.ProductID,
		OrderId:   recharge.ID,
		ExtraInfo: recharge.ExtraInfo,
	}, nil
}

// RechargeVoucherOrder ports RechargeHandler.voucherOrder (1900003): check
// ordering, pay the product money with VOUCHER item 2000011 (silent cost),
// create a virtual order (virtual=true, cause RECHARGE_VOUCHER) and deliver it
// immediately.
func (s *Service) RechargeVoucherOrder(ctx context.Context, pid int64, productID int32, productData string) (*pb.RechargeVoucherOrderResponse, error) {
	cfg, err := s.checkRechargeOrdering(ctx, pid, productID, productData)
	if err != nil {
		return nil, err
	}
	if cfg.Money > 0 {
		if _, err := s.ThingCost(ctx, pid, []design.Item{{Item: VoucherItemID, Num: cfg.Money}}, NoticeSilent); err != nil {
			return nil, err
		}
	}
	recharge, err := s.createRechargeOrder(ctx, pid, productID, productData, true, GameCauseRechargeVoucher)
	if err != nil {
		return nil, err
	}
	if err := s.rechargeOrderSuccess(ctx, recharge); err != nil {
		return nil, err
	}
	return &pb.RechargeVoucherOrderResponse{}, nil
}

// recordRecharge ports RechargePlayerService.recordRecharge: add the paid
// amount to total/daily (and real totals when not virtual), add the product id
// to buy_products, update the row and post RechargeEvent.
func (s *Service) recordRecharge(ctx context.Context, pid int64, recharge *store.Recharge) error {
	entity, err := s.getRechargePlayerEntity(ctx, pid)
	if err != nil {
		return err
	}
	entity.TotalPay += recharge.PayMoney
	entity.DailyPay += recharge.PayMoney
	if !recharge.Virtual {
		entity.RealTotalPay += recharge.PayMoney
		entity.RealDailyPay += recharge.PayMoney
	}
	ids := parseRechargeBuyProducts(entity.BuyProductsJSON)
	if !rechargeBuyContains(ids, recharge.ProductID) {
		ids = append(ids, recharge.ProductID)
	}
	entity.BuyProductsJSON = encodeRechargeBuyProducts(ids)
	if err := s.rechargePlayers.Update(ctx, entity); err != nil {
		return err
	}
	eventbus.Post(ctx, s.events, RechargeEvent{PlayerID: pid, Recharge: recharge})
	return nil
}

// rechargeOrderSuccess ports RechargeService.orderSuccess: final rewards =
// product rewards + firstRewards (when the product was never bought) + noble
// (when thingId > 0) + ordering service buySuccess additions; then
// recordRecharge, every ordering service's afterAnyBuySuccess, ThingAddCause
// (RECHARGE_VIRTUAL for virtual orders, RECHARGE otherwise, NORMAL notice) and
// the RechargeGivingMessage(1900004) push.
func (s *Service) rechargeOrderSuccess(ctx context.Context, recharge *store.Recharge) error {
	cfg := s.tables.RechargeProduct.Get(recharge.ProductID)
	if cfg == nil {
		return bizerr.New(bizerr.DesignNotFound)
	}
	pid := recharge.PlayerID
	ordering := s.rechargeOrderings[cfg.ProductType]
	entity, err := s.getRechargePlayerEntity(ctx, pid)
	if err != nil {
		return err
	}
	buyProducts := parseRechargeBuyProducts(entity.BuyProductsJSON)
	rewards := make([]design.Item, 0, len(cfg.Rewards)+len(cfg.FirstRewards)+1)
	rewards = append(rewards, cfg.Rewards...)
	if !rechargeBuyContains(buyProducts, cfg.ID) {
		rewards = append(rewards, cfg.FirstRewards...)
	}
	if cfg.Noble.Item > 0 {
		rewards = append(rewards, cfg.Noble)
	}
	if ordering != nil {
		if err := ordering.buySuccess(ctx, s, pid, recharge, &rewards); err != nil {
			slog.Error(fmt.Sprintf("玩家%d购买商品%d订单%s时，充值逻辑%s发生异常", pid, recharge.ProductID, recharge.ID, fmt.Sprintf("%T", ordering)), "err", err)
		}
	} else {
		slog.Error(fmt.Sprintf("玩家%d购买商品%d订单%s时，充值逻辑为空发生异常", pid, recharge.ProductID, recharge.ID))
	}
	if err := s.recordRecharge(ctx, pid, recharge); err != nil {
		return err
	}
	for _, other := range s.sortedRechargeOrderings() {
		if err := other.afterAnyBuySuccess(ctx, s, pid, recharge); err != nil {
			slog.Error(fmt.Sprintf("充值逻辑%s触发的其它充值处理%s时发生异常", fmt.Sprintf("%T", ordering), fmt.Sprintf("%T", other)), "err", err)
		}
	}
	if len(rewards) > 0 {
		cause := GameCauseRecharge
		if recharge.Virtual {
			cause = GameCauseRechargeVirtual
		}
		if _, err := s.ThingAddCause(ctx, pid, rewards, NoticeNormal, cause, ""); err != nil {
			return err
		}
	}
	s.pushToPlayer(pid, &pb.RechargeGivingMessage{ProductId: recharge.ProductID})
	return nil
}

// insertPlayerRechargeLog ports the PlayerRechargeLog insert of
// RechargeHandler.rechargeCallback (log DB player_recharge_log, LTV stats).
func (s *Service) insertPlayerRechargeLog(ctx context.Context, recharge *store.Recharge) error {
	player, err := s.players.GetByID(ctx, recharge.PlayerID)
	if err != nil {
		return err
	}
	if player == nil {
		return bizerr.New(bizerr.PlayerNotExist, fmt.Sprint(recharge.PlayerID))
	}
	return s.rechargeLogs.Insert(ctx, &store.PlayerRechargeLog{
		Pid:          player.ID,
		OpenID:       player.OpenID,
		Nick:         player.Nick,
		Level:        player.Level,
		RechargeTime: time.Now(),
		BornTime:     player.InsertTime,
		ChannelID:    player.CreateChannel,
		Money:        recharge.PayMoney,
	})
}

// RechargeCallback ports RechargeApi.rechargeCallback + RechargeInternalMessage
// (RechargeHandler.rechargeCallback): serialize on the player, reject orders
// already in status SUCCESS with RECHARGE_REPEAT (1900001), otherwise write
// backstageOrderId/test/payMoney/giveTime/status=SUCCESS, persist, deliver
// (orderSuccess) and insert the player_recharge_log row. As in Java the HTTP
// result is SUCCESS even when delivery logic logged an exception.
func (s *Service) RechargeCallback(ctx context.Context, orderID string, payMoney int64, test bool, backstageOrderID string) (int32, error) {
	order, err := s.recharges.Get(ctx, orderID)
	if err != nil {
		return 0, err
	}
	if order == nil {
		return 0, fmt.Errorf("未找到订单%s", orderID)
	}
	unlock := s.lockPlayer(order.PlayerID)
	defer unlock()
	order, err = s.recharges.Get(ctx, orderID)
	if err != nil {
		return 0, err
	}
	if order == nil {
		return 0, fmt.Errorf("未找到订单%s", orderID)
	}
	if order.Status == RechargeStatusSuccess {
		return RechargeCallbackRepeat, nil
	}
	order.BackstageOrderID = backstageOrderID
	order.Test = test
	order.PayMoney = payMoney
	order.GiveTime = time.Now()
	order.Status = RechargeStatusSuccess
	if err := s.recharges.Update(ctx, order); err != nil {
		return 0, err
	}
	if err := s.rechargeOrderSuccess(ctx, order); err != nil {
		slog.Error("充值回调发货异常", "orderID", orderID, "err", err)
		return RechargeCallbackSuccess, nil
	}
	if err := s.insertPlayerRechargeLog(ctx, order); err != nil {
		slog.Error("写玩家充值日志失败", "orderID", orderID, "err", err)
	}
	return RechargeCallbackSuccess, nil
}

// VirtualRecharge ports RechargeApi.virtualRecharge: check ordering, create a
// virtual (GM) order with cause RECHARGE_VIRTUAL and deliver immediately.
func (s *Service) VirtualRecharge(ctx context.Context, playerID int64, productID int32) error {
	if _, err := s.checkRechargeOrdering(ctx, playerID, productID, ""); err != nil {
		return err
	}
	recharge, err := s.createRechargeOrder(ctx, playerID, productID, "", true, GameCauseRechargeVirtual)
	if err != nil {
		return err
	}
	return s.rechargeOrderSuccess(ctx, recharge)
}

// PushRecharge ports RechargeHandler.pushInfo (DETAIL): RechargeInfoResponse
// with the purchased product ids (buy_products). Go outputs the ids in
// ascending order for determinism (Java HashSet iteration order).
func (s *Service) PushRecharge(ctx context.Context, playerID int64) (proto.Message, error) {
	row, err := s.getRechargePlayerEntity(ctx, playerID)
	if err != nil {
		return nil, err
	}
	ids := parseRechargeBuyProducts(row.BuyProductsJSON)
	seen := map[int32]bool{}
	uniq := make([]int32, 0, len(ids))
	for _, id := range ids {
		if !seen[id] {
			seen[id] = true
			uniq = append(uniq, id)
		}
	}
	sort.Slice(uniq, func(i, j int) bool { return uniq[i] < uniq[j] })
	return &pb.RechargeInfoResponse{ProductIds: uniq}, nil
}
