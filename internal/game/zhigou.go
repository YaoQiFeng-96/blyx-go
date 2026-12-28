package game

import (
	"context"
	"encoding/json"
	"sort"
	"strconv"
	"strings"
	"time"

	pb "github.com/YaoQiFeng-96/blyx-go/gen/pb"
	"github.com/YaoQiFeng-96/blyx-go/internal/bizerr"
	"github.com/YaoQiFeng-96/blyx-go/internal/design"
	"github.com/YaoQiFeng-96/blyx-go/internal/store"
)

// zhiGouLimit mirrors module.promotions.p1009zhigou.struct.ZhiGouLimit.
type zhiGouLimit struct {
	ID  int32 `json:"id"`
	Num int32 `json:"num"`
}

type zhiGouData struct {
	GiftID int32 `json:"giftId"`
}

func parseZhiGouData(raw string) (*zhiGouData, error) {
	zd := &zhiGouData{}
	s := strings.TrimSpace(raw)
	if s == "" || s == "null" {
		return zd, nil
	}
	if err := json.Unmarshal([]byte(s), zd); err != nil {
		return nil, bizerr.New(bizerr.RequestFailed)
	}
	return zd, nil
}

func parseZhiGouLimits(raw string) map[int32]*zhiGouLimit {
	out := map[int32]*zhiGouLimit{}
	s := strings.TrimSpace(raw)
	if s == "" || s == "null" {
		return out
	}
	if err := json.Unmarshal([]byte(s), &out); err != nil {
		return map[int32]*zhiGouLimit{}
	}
	if out == nil {
		out = map[int32]*zhiGouLimit{}
	}
	return out
}

func encodeZhiGouLimits(limits map[int32]*zhiGouLimit) string {
	if len(limits) == 0 {
		return "{}"
	}
	keys := make([]int, 0, len(limits))
	for k := range limits {
		keys = append(keys, int(k))
	}
	sort.Ints(keys)
	var b strings.Builder
	b.WriteByte('{')
	for i, k := range keys {
		if i > 0 {
			b.WriteByte(',')
		}
		kb, _ := json.Marshal(strconv.Itoa(k))
		vb, _ := json.Marshal(limits[int32(k)])
		b.Write(kb)
		b.WriteByte(':')
		b.Write(vb)
	}
	b.WriteByte('}')
	return b.String()
}

// getZhiGouEntity ports ZhiGouService.getEntity.
func (s *Service) getZhiGouEntity(ctx context.Context, pid int64, typeID int32) (*store.ZhiGouEntity, error) {
	row, err := s.zhiGou.GetByKeys(ctx, pid, typeID)
	if err != nil {
		return nil, err
	}
	if row == nil {
		now := time.Now()
		row = &store.ZhiGouEntity{
			Pid:           pid,
			TypeID:        typeID,
			LimitBuysJSON: "{}",
			DailyTime:     now,
			WeeklyTime:    now,
			MonthlyTime:   now,
		}
		if err := s.zhiGou.Insert(ctx, row); err != nil {
			if store.IsDuplicateKey(err) {
				row, err = s.zhiGou.GetByKeys(ctx, pid, typeID)
				if err != nil {
					return nil, err
				}
			} else {
				return nil, err
			}
		}
		if row == nil {
			return nil, bizerr.New(bizerr.RequestFailed)
		}
	}
	control, err := s.promotionControls.GetByServerType(ctx, int32(s.cfg.GameServerID), typeID)
	if err != nil {
		return nil, err
	}
	if control == nil {
		return nil, bizerr.New(bizerr.RequestFailed)
	}
	if row.Turns != control.Turns {
		row.Turns = control.Turns
		row.LimitBuysJSON = "{}"
		if err := s.zhiGou.Update(ctx, row); err != nil {
			return nil, err
		}
		return row, nil
	}
	limits := parseZhiGouLimits(row.LimitBuysJSON)
	now := time.Now()
	needUpdate := false
	if now.After(row.MonthlyTime) {
		row.MonthlyTime = nextMonthOTime(now)
		for _, limit := range limits {
			cfg := s.tables.ZhiGouLiBao.Get(limit.ID)
			if cfg == nil {
				return nil, bizerr.New(bizerr.DesignNotFound)
			}
			if cfg.LimitType == 3 {
				limit.Num = 0
			}
		}
		needUpdate = true
	}
	if now.After(row.WeeklyTime) {
		row.WeeklyTime = nextWeekMondayOTime(now)
		for _, limit := range limits {
			cfg := s.tables.ZhiGouLiBao.Get(limit.ID)
			if cfg == nil {
				return nil, bizerr.New(bizerr.DesignNotFound)
			}
			if cfg.LimitType == 2 {
				limit.Num = 0
			}
		}
		needUpdate = true
	}
	if now.After(row.DailyTime) {
		row.DailyTime = nextDayOTime(now)
		for _, limit := range limits {
			cfg := s.tables.ZhiGouLiBao.Get(limit.ID)
			if cfg == nil {
				return nil, bizerr.New(bizerr.DesignNotFound)
			}
			if cfg.LimitType == 1 {
				limit.Num = 0
			}
		}
		needUpdate = true
	}
	if needUpdate {
		row.LimitBuysJSON = encodeZhiGouLimits(limits)
		if err := s.zhiGou.Update(ctx, row); err != nil {
			return nil, err
		}
	}
	return row, nil
}

// ZhiGouInfo ports ZhiGouHandler.info (2100901).
func (s *Service) ZhiGouInfo(ctx context.Context, pid int64, typeID int32) (*pb.ZhiGouInfoResponse, error) {
	tmpl := s.tables.ActiveTemplate.Get(typeID)
	if tmpl == nil {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	if tmpl.LogicType != PromotionLogicZhiGou {
		return nil, bizerr.New(bizerr.ErrorParam)
	}
	row, err := s.getZhiGouEntity(ctx, pid, typeID)
	if err != nil {
		return nil, err
	}
	limits := parseZhiGouLimits(row.LimitBuysJSON)
	keys := make([]int, 0, len(limits))
	for k := range limits {
		keys = append(keys, int(k))
	}
	sort.Ints(keys)
	resp := &pb.ZhiGouInfoResponse{TypeId: row.TypeID}
	for _, k := range keys {
		l := limits[int32(k)]
		resp.Keyvs = append(resp.Keyvs, &pb.PbKeyV{Key: l.ID, Value: l.Num})
	}
	return resp, nil
}

// ZhiGouCfgs ports ZhiGouHandler.cfgs (2100903).
func (s *Service) ZhiGouCfgs(ctx context.Context, typeID int32) (*pb.ZhiGouCfgResponse, error) {
	cfgs := s.tables.ZhiGouLiBao.FindInActivityIdCollector(typeID)
	if len(cfgs) == 0 {
		return &pb.ZhiGouCfgResponse{}, nil
	}
	resp := &pb.ZhiGouCfgResponse{TypeId: typeID}
	for _, cfg := range cfgs {
		items := make([]*pb.PbItem, 0, len(cfg.DiffReward))
		for _, it := range cfg.DiffReward {
			items = append(items, &pb.PbItem{Item: it.Item, Num: it.Num})
		}
		resp.Cfgs = append(resp.Cfgs, &pb.PbZhiGouCfg{
			Id:              cfg.ID,
			ChargeProductId: cfg.ChargeProductID,
			DiffReward:      items,
			LimitType:       cfg.LimitType,
			LimitNum:        cfg.LimitNum,
		})
	}
	return resp, nil
}

// ZhiGouTakeFree ports ZhiGouHandler.takeFree (2100904).
func (s *Service) ZhiGouTakeFree(ctx context.Context, pid int64, typeID, giftID int32) (*pb.ZhiGouTakeFreeResponse, error) {
	tmpl := s.tables.ActiveTemplate.Get(typeID)
	if tmpl == nil {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	if tmpl.LogicType != PromotionLogicZhiGou {
		return nil, bizerr.New(bizerr.ErrorParam)
	}
	cfg := s.tables.ZhiGouLiBao.Get(giftID)
	if cfg == nil {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	if cfg.ActivityID != typeID {
		return nil, bizerr.New(bizerr.ZGTypeError)
	}
	row, err := s.getZhiGouEntity(ctx, pid, typeID)
	if err != nil {
		return nil, err
	}
	limits := parseZhiGouLimits(row.LimitBuysJSON)
	limit := limits[cfg.ID]
	if limit != nil {
		if limit.Num >= cfg.LimitNum {
			return nil, bizerr.New(bizerr.ZGBuyLimit)
		}
	} else {
		limit = &zhiGouLimit{ID: cfg.ID}
		limits[cfg.ID] = limit
	}
	limit.Num++
	row.LimitBuysJSON = encodeZhiGouLimits(limits)
	if err := s.zhiGou.Update(ctx, row); err != nil {
		return nil, err
	}
	if _, err := s.ThingAddCause(ctx, pid, cfg.DiffReward, NoticeNormal, GameCauseZGFreeReward, ""); err != nil {
		return nil, err
	}
	redPoint, err := zhiGouPromotionService{}.showLoginRedPoint(ctx, s, pid, typeID)
	if err != nil {
		return nil, err
	}
	s.pushToPlayer(pid, &pb.PromotionRedPointMessage{TypeId: typeID, RedPoint: redPoint})
	return &pb.ZhiGouTakeFreeResponse{
		TypeId: typeID,
		Keyv:   &pb.PbKeyV{Key: limit.ID, Value: limit.Num},
	}, nil
}

// rechargeZhiGouOrdering ports ZhiGouRechargeService (productType 12).
type rechargeZhiGouOrdering struct{}

func (rechargeZhiGouOrdering) productType() int32 { return RechargeProductTypeZhiGou }

func (rechargeZhiGouOrdering) checkOrdering(ctx context.Context, s *Service, pid int64, cfg *design.RechargeProductRow, productData string) error {
	zd, err := parseZhiGouData(productData)
	if err != nil {
		return err
	}
	giftCfg := s.tables.ZhiGouLiBao.Get(zd.GiftID)
	if giftCfg == nil {
		return bizerr.New(bizerr.DesignNotFound)
	}
	if giftCfg.ChargeProductID != cfg.ID {
		return bizerr.New(bizerr.ErrorParam)
	}
	if err := s.assertPromotionRunning(ctx, int32(s.cfg.GameServerID), giftCfg.ActivityID); err != nil {
		return err
	}
	row, err := s.getZhiGouEntity(ctx, pid, giftCfg.ActivityID)
	if err != nil {
		return err
	}
	limits := parseZhiGouLimits(row.LimitBuysJSON)
	if limit := limits[zd.GiftID]; limit != nil && limit.Num >= giftCfg.LimitNum {
		return bizerr.New(bizerr.ZGBuyLimit)
	}
	return nil
}

func (rechargeZhiGouOrdering) buySuccess(ctx context.Context, s *Service, pid int64, recharge *store.Recharge, outRewards *[]design.Item) error {
	zd, err := parseZhiGouData(recharge.ProductData)
	if err != nil {
		return err
	}
	giftCfg := s.tables.ZhiGouLiBao.Get(zd.GiftID)
	if giftCfg == nil {
		return bizerr.New(bizerr.DesignNotFound)
	}
	row, err := s.getZhiGouEntity(ctx, pid, giftCfg.ActivityID)
	if err != nil {
		return err
	}
	limits := parseZhiGouLimits(row.LimitBuysJSON)
	limit := limits[giftCfg.ID]
	if limit == nil {
		limit = &zhiGouLimit{ID: giftCfg.ID}
		limits[giftCfg.ID] = limit
	}
	limit.Num++
	row.LimitBuysJSON = encodeZhiGouLimits(limits)
	if err := s.zhiGou.Update(ctx, row); err != nil {
		return err
	}
	*outRewards = append(*outRewards, giftCfg.DiffReward...)
	s.pushToPlayer(pid, &pb.ZhiGouBuyMessage{
		TypeId: row.TypeID,
		Keyvs:  &pb.PbKeyV{Key: limit.ID, Value: limit.Num},
	})
	return nil
}

func (rechargeZhiGouOrdering) afterAnyBuySuccess(ctx context.Context, s *Service, pid int64, recharge *store.Recharge) error {
	return nil
}

// zhiGouPromotionService ports ZhiGouPromotionService (logicType 1009).
type zhiGouPromotionService struct{}

func (zhiGouPromotionService) promotionLogicType() int32 { return PromotionLogicZhiGou }

func (zhiGouPromotionService) whenStart(ctx context.Context, s *Service, control *store.PromotionControl) error {
	return nil
}

func (zhiGouPromotionService) whenStill(ctx context.Context, s *Service, control *store.PromotionControl) error {
	return nil
}

func (zhiGouPromotionService) whenEnd(ctx context.Context, s *Service, control *store.PromotionControl) error {
	return nil
}

func (zhiGouPromotionService) handlePromotionEnd(ctx context.Context, s *Service, playerID int64, control *store.PromotionControl) error {
	return nil
}

func (zhiGouPromotionService) showLoginRedPoint(ctx context.Context, s *Service, playerID int64, typeID int32) (bool, error) {
	row, err := s.getZhiGouEntity(ctx, playerID, typeID)
	if err != nil {
		return false, err
	}
	limits := parseZhiGouLimits(row.LimitBuysJSON)
	for _, limit := range limits {
		cfg := s.tables.ZhiGouLiBao.Get(limit.ID)
		if cfg == nil {
			return false, bizerr.New(bizerr.DesignNotFound)
		}
		if cfg.ChargeProductID <= 0 && limit.Num < cfg.LimitNum {
			return true, nil
		}
	}
	return false, nil
}
