package game

import (
	"context"
	"encoding/json"
	"sort"
	"strconv"
	"strings"

	pb "github.com/YaoQiFeng-96/blyx-go/gen/pb"
	"github.com/YaoQiFeng-96/blyx-go/internal/bizerr"
	"github.com/YaoQiFeng-96/blyx-go/internal/design"
	"github.com/YaoQiFeng-96/blyx-go/internal/store"
)

const ttttqTypeID int32 = 1004001

// ttttqDetail mirrors module.promotions.p1004tongtiantatequan.struct.TTTTQDetail.
type ttttqDetail struct {
	TowerType      int32 `json:"towerType"`
	Round          int32 `json:"round"`
	OpenHigh       bool  `json:"openHigh"`
	NormalRewardLv int32 `json:"normalRewardLv"`
	HighRewardLv   int32 `json:"highRewardLv"`
}

func (d *ttttqDetail) build() *pb.PbTTTTQDetail {
	return &pb.PbTTTTQDetail{
		TowerType:      d.TowerType,
		Round:          d.Round,
		OpenHigh:       d.OpenHigh,
		NormalRewardLv: d.NormalRewardLv,
		HighRewardLv:   d.HighRewardLv,
	}
}

type ttttqEntity struct {
	row     *store.TongTianTaTeQuanRow
	details map[int32]*ttttqDetail
}

func parseTTTTQDetails(raw string) map[int32]*ttttqDetail {
	out := map[int32]*ttttqDetail{}
	s := strings.TrimSpace(raw)
	if s == "" || s == "null" {
		return out
	}
	if err := json.Unmarshal([]byte(s), &out); err != nil {
		return map[int32]*ttttqDetail{}
	}
	if out == nil {
		out = map[int32]*ttttqDetail{}
	}
	return out
}

func encodeTTTTQDetails(details map[int32]*ttttqDetail) string {
	if len(details) == 0 {
		return "{}"
	}
	keys := make([]int, 0, len(details))
	for k := range details {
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
		vb, _ := json.Marshal(details[int32(k)])
		b.Write(kb)
		b.WriteByte(':')
		b.Write(vb)
	}
	b.WriteByte('}')
	return b.String()
}

func (s *Service) getTongTianTaTeQuanEntity(ctx context.Context, pid int64) (*ttttqEntity, error) {
	row, err := s.tongTianTaTeQuan.GetByKeys(ctx, pid, ttttqTypeID)
	if err != nil {
		return nil, err
	}
	if row == nil {
		row = &store.TongTianTaTeQuanRow{Pid: pid, TypeID: ttttqTypeID}
		details := map[int32]*ttttqDetail{}
		for _, tt := range []int32{1, 2, 3, 4} {
			details[tt] = &ttttqDetail{TowerType: tt, Round: 1}
		}
		row.TowerDetailsJSON = encodeTTTTQDetails(details)
		if err := s.tongTianTaTeQuan.Insert(ctx, row); err != nil {
			if store.IsDuplicateKey(err) {
				row, err = s.tongTianTaTeQuan.GetByKeys(ctx, pid, ttttqTypeID)
				if err != nil {
					return nil, err
				}
			} else {
				return nil, err
			}
		}
	}
	details := parseTTTTQDetails(row.TowerDetailsJSON)
	return &ttttqEntity{row: row, details: details}, nil
}

func (e *ttttqEntity) save(ctx context.Context, s *Service) error {
	e.row.TowerDetailsJSON = encodeTTTTQDetails(e.details)
	return s.tongTianTaTeQuan.Update(ctx, e.row)
}

// TongTianTaTeQuanInfo ports TongTianTaTeQuanHandler.info (2100401).
func (s *Service) TongTianTaTeQuanInfo(ctx context.Context, pid int64) (*pb.TongTianTaTeQuanResponse, error) {
	entity, err := s.getTongTianTaTeQuanEntity(ctx, pid)
	if err != nil {
		return nil, err
	}
	resp := &pb.TongTianTaTeQuanResponse{}
	keys := make([]int, 0, len(entity.details))
	for k := range entity.details {
		keys = append(keys, int(k))
	}
	sort.Ints(keys)
	for _, k := range keys {
		d := entity.details[int32(k)]
		if d == nil {
			continue
		}
		resp.Details = append(resp.Details, d.build())
	}
	return resp, nil
}

// TTTTQTakeReward ports TongTianTaTeQuanHandler.takeReward (2100402).
func (s *Service) TTTTQTakeReward(ctx context.Context, pid int64, towerType int32) (*pb.TTTTQTakeRewardResponse, error) {
	entity, err := s.getTongTianTaTeQuanEntity(ctx, pid)
	if err != nil {
		return nil, err
	}
	detail := entity.details[towerType]
	if detail == nil {
		return nil, bizerr.New(bizerr.TTTTQErrorParam, strconv.Itoa(int(towerType)))
	}
	tower, err := s.getTowerEntity(ctx, pid)
	if err != nil {
		return nil, err
	}
	layer := towerLayerOf(tower, detail.TowerType)
	rewardConfigs := s.tables.TongTianTaTeQuanReward.FindInTowerTypeRoundCollector(detail.TowerType, detail.Round)
	var rewardList []design.Item
	normalMaxLv := int32(0)
	highMaxLv := int32(0)
	for _, cfg := range rewardConfigs {
		if cfg.Layer > layer {
			continue
		}
		if cfg.RewardLv > detail.NormalRewardLv {
			rewardList = append(rewardList, cfg.NormalReward...)
			if cfg.RewardLv > normalMaxLv {
				normalMaxLv = cfg.RewardLv
			}
		}
		if detail.OpenHigh && cfg.RewardLv > detail.HighRewardLv {
			rewardList = append(rewardList, cfg.HighReward...)
			if cfg.RewardLv > highMaxLv {
				highMaxLv = cfg.RewardLv
			}
		}
	}
	if len(rewardList) == 0 {
		return nil, bizerr.New(bizerr.TTTTQNoReward)
	}
	detail.NormalRewardLv = normalMaxLv
	detail.HighRewardLv = highMaxLv
	if detail.HighRewardLv >= int32(len(rewardConfigs)) {
		detail.Round++
		detail.OpenHigh = false
		detail.NormalRewardLv = 0
		detail.HighRewardLv = 0
	}
	if err := entity.save(ctx, s); err != nil {
		return nil, err
	}
	if _, err := s.ThingAddCause(ctx, pid, rewardList, NoticeNormal, GameCauseTTTTQReward, ""); err != nil {
		return nil, err
	}
	return &pb.TTTTQTakeRewardResponse{Detail: detail.build()}, nil
}

// rechargeTongTianTaOrdering ports TongTianTaTeQuanRechargeService (productType 7).
type rechargeTongTianTaOrdering struct{}

func (rechargeTongTianTaOrdering) productType() int32 { return RechargeProductTypeTongTianTa }

func (rechargeTongTianTaOrdering) checkOrdering(ctx context.Context, s *Service, pid int64, cfg *design.RechargeProductRow, productData string) error {
	player, err := s.players.GetByID(ctx, pid)
	if err != nil {
		return err
	}
	if player == nil {
		return bizerr.New(bizerr.PlayerNotExist, strconv.FormatInt(pid, 10))
	}
	prod := s.tables.TongTianTaTeQuanProduct.Get(cfg.ID)
	if prod == nil {
		return bizerr.New(bizerr.DesignNotFound)
	}
	if player.VipLevel < prod.VipLevel {
		return bizerr.New(bizerr.TTTTQVipLack)
	}
	entity, err := s.getTongTianTaTeQuanEntity(ctx, pid)
	if err != nil {
		return err
	}
	detail := entity.details[prod.TowerType]
	if detail == nil {
		return bizerr.New(bizerr.RequestFailed)
	}
	if detail.Round != prod.Round {
		return bizerr.New(bizerr.TTTTQRoundLock)
	}
	if detail.OpenHigh {
		return bizerr.New(bizerr.TTTTQBought)
	}
	return nil
}

func (rechargeTongTianTaOrdering) buySuccess(ctx context.Context, s *Service, pid int64, recharge *store.Recharge, outRewards *[]design.Item) error {
	prod := s.tables.TongTianTaTeQuanProduct.Get(recharge.ProductID)
	if prod == nil {
		return bizerr.New(bizerr.DesignNotFound)
	}
	entity, err := s.getTongTianTaTeQuanEntity(ctx, pid)
	if err != nil {
		return err
	}
	detail := entity.details[prod.TowerType]
	if detail == nil {
		return bizerr.New(bizerr.RequestFailed)
	}
	detail.OpenHigh = true
	if err := entity.save(ctx, s); err != nil {
		return err
	}
	s.pushToPlayer(pid, &pb.TTTTQRechargeMessage{Detail: detail.build()})
	return nil
}

func (rechargeTongTianTaOrdering) afterAnyBuySuccess(ctx context.Context, s *Service, pid int64, recharge *store.Recharge) error {
	return nil
}
