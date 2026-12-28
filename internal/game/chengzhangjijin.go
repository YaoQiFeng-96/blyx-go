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

const czjjTypeID int32 = 1006001

func parseCZJJRewardIDs(raw string) []int32 {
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

func encodeCZJJRewardIDs(ids []int32) string {
	if len(ids) == 0 {
		return "[]"
	}
	sorted := append([]int32(nil), ids...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i] < sorted[j] })
	b, _ := json.Marshal(sorted)
	return string(b)
}

func czjjContains(ids []int32, id int32) bool {
	for _, v := range ids {
		if v == id {
			return true
		}
	}
	return false
}

func (s *Service) getCZJJEntity(ctx context.Context, pid int64) (*store.ChengZhangJiJinEntity, error) {
	row, err := s.chengZhangJiJin.GetByKeys(ctx, pid, czjjTypeID)
	if err != nil {
		return nil, err
	}
	if row == nil {
		row = &store.ChengZhangJiJinEntity{
			Pid:           pid,
			TypeID:        czjjTypeID,
			Round:         1,
			Open:          false,
			RewardIDsJSON: "[]",
		}
		if err := s.chengZhangJiJin.Insert(ctx, row); err != nil {
			if store.IsDuplicateKey(err) {
				return s.chengZhangJiJin.GetByKeys(ctx, pid, czjjTypeID)
			}
			return nil, err
		}
	}
	return row, nil
}

// ChengZhangJiJinInfo ports ChengZhangJiJinHandler.info (2100601).
func (s *Service) ChengZhangJiJinInfo(ctx context.Context, pid int64) (*pb.ChengZhangJiJinResponse, error) {
	row, err := s.getCZJJEntity(ctx, pid)
	if err != nil {
		return nil, err
	}
	ids := parseCZJJRewardIDs(row.RewardIDsJSON)
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return &pb.ChengZhangJiJinResponse{Round: row.Round, Open: row.Open, RewardIds: ids}, nil
}

// CZJJTakeReward ports ChengZhangJiJinHandler.takeReward (2100602).
func (s *Service) CZJJTakeReward(ctx context.Context, pid int64, rewardID int32) (*pb.CZJJTakeRewardResponse, error) {
	row, err := s.getCZJJEntity(ctx, pid)
	if err != nil {
		return nil, err
	}
	ids := parseCZJJRewardIDs(row.RewardIDsJSON)
	if czjjContains(ids, rewardID) {
		return nil, bizerr.New(bizerr.CZJJTookReward)
	}
	player, err := s.players.GetByID(ctx, pid)
	if err != nil {
		return nil, err
	}
	if player == nil {
		return nil, bizerr.New(bizerr.PlayerNotExist, strconv.FormatInt(pid, 10))
	}
	cfg := s.tables.ChengZhangJiJin.GetInRoundRewardIdIndex(row.Round, rewardID)
	if cfg == nil {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	if player.Level < cfg.Level {
		return nil, bizerr.New(bizerr.CZJJLevelLack)
	}
	ids = append(ids, cfg.RewardID)
	if len(ids) >= len(s.tables.ChengZhangJiJin.GetInRoundCollector(row.Round)) {
		row.Round++
		ids = nil
		row.Open = false
	}
	row.RewardIDsJSON = encodeCZJJRewardIDs(ids)
	if err := s.chengZhangJiJin.Update(ctx, row); err != nil {
		return nil, err
	}
	if _, err := s.ThingAddCause(ctx, pid, cfg.Reward, NoticeNormal, GameCauseCZJJReward, ""); err != nil {
		return nil, err
	}
	return &pb.CZJJTakeRewardResponse{Round: row.Round, Open: row.Open, RewardId: cfg.ID}, nil
}

// rechargeChengZhangJiJinOrdering ports ChengZhangJiJinRechargeService (productType 9).
type rechargeChengZhangJiJinOrdering struct{}

func (rechargeChengZhangJiJinOrdering) productType() int32 {
	return RechargeProductTypeChengZhangJiJin
}

func (rechargeChengZhangJiJinOrdering) checkOrdering(ctx context.Context, s *Service, pid int64, cfg *design.RechargeProductRow, productData string) error {
	round, err := strconv.Atoi(strings.TrimSpace(cfg.ProductParam))
	if err != nil {
		return bizerr.New(bizerr.RequestFailed)
	}
	row, err := s.getCZJJEntity(ctx, pid)
	if err != nil {
		return err
	}
	if row.Open {
		return bizerr.New(bizerr.CZJJBought)
	}
	if int(row.Round) != round {
		return bizerr.New(bizerr.CZJJRoundLock)
	}
	return nil
}

func (rechargeChengZhangJiJinOrdering) buySuccess(ctx context.Context, s *Service, pid int64, recharge *store.Recharge, outRewards *[]design.Item) error {
	row, err := s.getCZJJEntity(ctx, pid)
	if err != nil {
		return err
	}
	row.Open = true
	if err := s.chengZhangJiJin.Update(ctx, row); err != nil {
		return err
	}
	s.pushToPlayer(pid, &pb.CZJJRechargeMessage{Open: row.Open})
	return nil
}

func (rechargeChengZhangJiJinOrdering) afterAnyBuySuccess(ctx context.Context, s *Service, pid int64, recharge *store.Recharge) error {
	return nil
}
