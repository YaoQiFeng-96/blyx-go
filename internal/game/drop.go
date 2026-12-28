package game

import (
	"log/slog"
	"math/rand/v2"

	"github.com/YaoQiFeng-96/blyx-go/internal/design"
)

// closeClose ports RandomUtil.closeClose(a, b): uniform in [a, b].
func closeClose(a, b int32) int32 {
	if b < a {
		return a
	}
	return a + int32(rand.IntN(int(b-a+1)))
}

// randomPackRow ports DropUtil.randomDrop for ItemRandomPackConfig (weighted
// pick, random 1..totalWeight).
func (s *Service) randomPackRow(groupID int32) *design.ItemRandomPackRow {
	rows := s.tables.ItemRandomPack.Groups(groupID)
	if len(rows) == 0 {
		return nil
	}
	var total int32
	for _, r := range rows {
		total += r.Weight
	}
	if total <= 0 {
		return nil
	}
	pick := closeClose(1, total)
	var acc int32
	for _, r := range rows {
		acc += r.Weight
		if pick <= acc {
			if r.ID > 0 {
				return r
			}
			return nil
		}
	}
	return nil
}

// randomPackItem ports DropUtil.randomIn10000Ratio for RandomItem[] (random
// 1..10000, accumulate rates, first with random <= acc).
func randomPackItem(items []design.RandomItem) *design.RandomItem {
	if len(items) == 0 {
		return nil
	}
	pick := closeClose(1, 10000)
	var acc int32
	for i := range items {
		acc += items[i].Rate
		if pick <= acc {
			return &items[i]
		}
	}
	return nil
}

// randomRewardGroup ports ItemRandomPackCache.randomReward(int groupId).
func (s *Service) randomRewardGroup(groupID int32) *design.Item {
	cfg := s.randomPackRow(groupID)
	if cfg == nil {
		return nil
	}
	item := randomPackItem(cfg.Reward)
	if item == nil {
		return nil
	}
	return &design.Item{Item: item.Item, Num: item.Num}
}

// randomRewards ports ItemRandomPackCache.randomReward(List<Integer> groupIds).
func (s *Service) randomRewards(groupIDs []int32) []design.Item {
	var out []design.Item
	for _, g := range groupIDs {
		r := s.randomRewardGroup(g)
		if r != nil && r.Num > 0 {
			out = append(out, *r)
		} else if r != nil && r.Num == 0 {
			slog.Error("item random pack produced zero num", "group", g)
		}
	}
	return out
}

// multiplyRewardFloat ports ThingUtil.multiplyReward(RewardThing, float):
// (int)(oldThing.getNum() * multiply) — float32 multiply then truncate.
func multiplyRewardFloat(num int64, multiply float32) int64 {
	return int64(int32(float32(num) * multiply))
}

// multiplyRewardInt ports ThingUtil.multiplyReward(RewardThing, int).
func multiplyRewardInt(num int64, multiply int64) int64 {
	return num * multiply
}
