package game

import (
	"context"
	"log/slog"
	"sort"

	"google.golang.org/protobuf/proto"
)

// PushPriority mirrors AbstractModuleHandler.InfoPriority.
type PushPriority int

const (
	// PriorityBase messages are pushed right after LoginResponse.
	PriorityBase PushPriority = iota
	// PriorityDetail messages are pushed on PlayerMoreInfoRequest.
	PriorityDetail
)

// PushFunc builds the login push message of one module for a player.
type PushFunc func(ctx context.Context, playerID int64) (proto.Message, error)

type pushEntry struct {
	priority PushPriority
	order    int
	name     string
	fn       PushFunc
}

// RegisterPush registers a module login push (Java: AbstractModuleHandler
// subclass overriding infoPriority()/pushInfo()).
func (s *Service) RegisterPush(priority PushPriority, order int, name string, fn PushFunc) {
	s.pushMu.Lock()
	defer s.pushMu.Unlock()
	s.pushers = append(s.pushers, pushEntry{priority: priority, order: order, name: name, fn: fn})
}

// PushMessages runs all registered pushers of the given priority and returns
// the messages to push. Errors are logged and the module is skipped (Java
// catches per-handler exceptions the same way).
func (s *Service) PushMessages(ctx context.Context, priority PushPriority, playerID int64) []proto.Message {
	s.pushMu.RLock()
	entries := make([]pushEntry, 0, len(s.pushers))
	for _, e := range s.pushers {
		if e.priority == priority {
			entries = append(entries, e)
		}
	}
	s.pushMu.RUnlock()
	sort.SliceStable(entries, func(i, j int) bool {
		if entries[i].order != entries[j].order {
			return entries[i].order < entries[j].order
		}
		return entries[i].name < entries[j].name
	})
	out := make([]proto.Message, 0, len(entries))
	for _, e := range entries {
		msg, err := e.fn(ctx, playerID)
		if err != nil {
			slog.Error("player push failed", "module", e.name, "priority", int(priority), "playerID", playerID, "err", err)
			continue
		}
		if msg != nil {
			out = append(out, msg)
		}
	}
	return out
}

// registerModulePushes wires the BASE/DETAIL pushes of the migrated modules.
func (s *Service) registerModulePushes() {
	s.RegisterPush(PriorityBase, 10, "Formation", s.PushFormation)
	s.RegisterPush(PriorityBase, 20, "Home", s.PushHome)
	s.RegisterPush(PriorityBase, 30, "Mainline", s.PushMainline)
	s.RegisterPush(PriorityBase, 40, "OpenFunction", s.PushOpenFunction)
	s.RegisterPush(PriorityBase, 50, "Hero", s.PushHero)

	s.RegisterPush(PriorityDetail, 10, "Bag", s.PushBag)
	s.RegisterPush(PriorityDetail, 20, "Equip", s.PushEquipWear)
	s.RegisterPush(PriorityDetail, 30, "TrainingCamp", s.PushTrainingCamp)
	s.RegisterPush(PriorityDetail, 40, "Handbook", s.PushHandbook)
	s.RegisterPush(PriorityDetail, 50, "Evil", s.PushEvil)
	s.RegisterPush(PriorityDetail, 60, "XianShiLiBao", s.PushXianShiLiBao)
	s.RegisterPush(PriorityDetail, 70, "LoginSign", s.PushLoginSign)
	s.RegisterPush(PriorityDetail, 80, "Vip", s.PushVip)
	s.RegisterPush(PriorityDetail, 90, "Mail", s.PushMail)
	s.RegisterPush(PriorityDetail, 100, "DailyWeekly", s.PushDailyWeekly)
	s.RegisterPush(PriorityDetail, 110, "Achievement", s.PushAchievement)
	s.RegisterPush(PriorityDetail, 120, "ExchangeShop", s.PushExchangeShop)
	s.RegisterPush(PriorityDetail, 130, "PrivilegeNormal", s.PushPrivilegeNormal)
	s.RegisterPush(PriorityDetail, 140, "GoldenPig", s.PushGoldenPig)
	s.RegisterPush(PriorityDetail, 150, "Recharge", s.PushRecharge)
	s.RegisterPush(PriorityDetail, 160, "FirstRecharge", s.PushFirstRecharge)
	s.RegisterPush(PriorityDetail, 170, "DayRecharge", s.PushDayRecharge)
	s.RegisterPush(PriorityDetail, 180, "TreasureHouse", s.PushTreasureHouse)
	s.RegisterPush(PriorityDetail, 190, "Rank", s.PushRank)
	s.RegisterPush(PriorityDetail, 200, "Village", s.PushVillage)
	s.RegisterPush(PriorityDetail, 210, "Purgatory", s.PushPurgatory)
	s.RegisterPush(PriorityDetail, 220, "Tower", s.PushTower)
	s.RegisterPush(PriorityDetail, 230, "Dungeon", s.PushDungeon)
	s.RegisterPush(PriorityDetail, 240, "Promotion", s.PushPromotion)
	s.RegisterPush(PriorityDetail, 250, "QiRiMuBiao", s.PushQiRiMuBiao)
}

// jsonOr returns the raw JSON column or a fallback when it is blank.
func jsonOr(raw, fallback string) string {
	if raw == "" {
		return fallback
	}
	return raw
}
