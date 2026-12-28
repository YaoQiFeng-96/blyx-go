package game

import (
	"context"

	"github.com/YaoQiFeng-96/blyx-go/internal/eventbus"
	"github.com/YaoQiFeng-96/blyx-go/internal/store"
)

// Event payloads mirrored from Java module.*.event. They are dispatched
// through internal/eventbus, which mirrors EventBus.post/@Subscribe.
//
// Events whose listeners are not migrated yet are still posted at the Java
// call sites (e.g. HeroAwakenEvent has no subscribers in Java either).

// PlayerUpLevelEvent ports module.player.event.PlayerUpLevelEvent
// (ITaskEvent: ROLE_LEVEL).
type PlayerUpLevelEvent struct {
	Player *store.Player
}

// CostGoldEvent ports module.player.event.CostGoldEvent (posted by
// GoldStorer.doCost).
type CostGoldEvent struct {
	PlayerID int64
}

// PlayerVipUpLevelEvent ports module.player.event.PlayerVipUpLevelEvent
// (posted by PlayerVipExpStorer.doAdd; listener: XianShiLiBao ALL).
type PlayerVipUpLevelEvent struct {
	Player *store.Player
}

// HeroUpLevelEvent ports module.hero.event.HeroUpLevelEvent (ITaskEvent:
// HERO_UP_LEVEL + HERO_REACH_LEVEL).
type HeroUpLevelEvent struct {
	Pid      int64
	Identity int32
}

// HeroAwakenEvent ports module.hero.event.HeroAwakenEvent.
type HeroAwakenEvent struct {
	Pid      int64
	Identity int32
}

// GetNewHeroEvent ports module.hero.event.GetNewHeroEvent (posted by
// HeroStorer.doAdd after inserting new heroes).
type GetNewHeroEvent struct {
	PlayerID int64
	Heroes   []*store.Hero
}

// ChallengeGoldenPigEvent ports module.goldenpig.event.ChallengeGoldenPigEvent
// (ITaskEvent: COMPLETE_DUPLICATE with condition 6 = BattleType.GOLDEN_PIG).
type ChallengeGoldenPigEvent struct {
	PlayerID int64
}

// GoldenPigLoseEvent ports module.goldenpig.event.GoldenPigLoseEvent
// (listener: XianShiLiBao type 12).
type GoldenPigLoseEvent struct {
	PlayerID int64
}

// registerEvents wires the event-bus subscribers ported so far.
//
// Java EventDispatcher merges handlers registered on the concrete event class
// before handlers registered on implemented interfaces (ITaskEvent), so module
// listeners (e.g. XianShiLiBaoService) are subscribed before the task-system
// listeners below.
func (s *Service) registerEvents() {
	s.registerXianShiLiBaoEvents()

	// ITaskEvent listeners of TaskSystem/PlayerTaskSystem.
	eventbus.Subscribe(s.events, func(ctx context.Context, e PlayerUpLevelEvent) {
		if e.Player == nil {
			return
		}
		s.emitTaskChanges(ctx, e.Player.ID, []taskChange{taskChangeOf(TaskRoleLevel, nil, int64(e.Player.Level))})
	})
	eventbus.Subscribe(s.events, func(ctx context.Context, e HeroUpLevelEvent) {
		s.emitTaskChanges(ctx, e.Pid, []taskChange{
			taskChangeOfDefault(TaskHeroUpLevel),
			taskChangeOfDefault(TaskHeroReachLevel),
		})
	})
	eventbus.Subscribe(s.events, func(ctx context.Context, e ChallengeGoldenPigEvent) {
		s.emitTaskChanges(ctx, e.PlayerID, []taskChange{
			taskChangeOf(TaskCompleteDuplicate, []int32{BattleTypeGoldenPig}, 1),
		})
	})
	// MainlineTaskRewardEvent has a listener in Java (XianShiLiBaoService) but
	// is never posted by any Java caller, so it is intentionally not posted.
}
