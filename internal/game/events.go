package game

import (
	"context"
	"log/slog"
	"time"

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

// VillageLevelEvent ports module.villagedefense.event.VillageLevelEvent
// (ITaskEvent: COMPLETE_DUPLICATE with condition 8 = BattleType.VILLAGE_DEFENSE;
// listener: VillageRankService).
type VillageLevelEvent struct {
	Pid   int64
	Level int32
}

// PurgatoryLevelEvent ports module.purgatory.event.PurgatoryLevelEvent
// (ITaskEvent: COMPLETE_DUPLICATE with condition 7 = BattleType.PURGATORY;
// listener: PurgatoryRankService).
type PurgatoryLevelEvent struct {
	Pid   int64
	Level int32
}

// TowerChallengeTimesEvent ports module.tower.event.TowerChallengeTimesEvent
// (ITaskEvent: TOWER_CHALLENGE_TIMES condition towerType +1, TOWER_CHALLENGE_NUM
// +1; posted by BaseTowerBattleProcessor.doEnterSetParam).
type TowerChallengeTimesEvent struct {
	PlayerID  int64
	TowerType int32
}

// TowerWinEvent ports module.tower.event.TowerWinEvent (ITaskEvent:
// TOWER_FLOOR condition towerType target layer; listeners: XianShiLiBaoService,
// TowerNormalRankService, task systems).
type TowerWinEvent struct {
	PlayerID  int64
	TowerType int32
	Layer     int32
}

// TowerLoseEvent ports module.tower.event.TowerLoseEvent (listener:
// XianShiLiBaoService type 11).
type TowerLoseEvent struct {
	PlayerID int64
}

// ChallengeDungeonsEvent ports module.dungeon.event.ChallengeDungeonsEvent
// (ITaskEvent: CHALLENGE_DUNGEONS condition dungeonId +1, COMPLETE_DUPLICATE
// condition BattleType.DUNGEON(9) +1; posted by DungeonBattleProcessor.checkBattleEnd).
type ChallengeDungeonsEvent struct {
	PlayerID  int64
	DungeonID int32
}

// DungeonLoseEvent ports module.dungeon.event.DungeonLoseEvent (listener:
// XianShiLiBaoService type 9 for type 2 mainline dungeon, otherwise type 10).
type DungeonLoseEvent struct {
	PlayerID    int64
	DungeonType int32
}

// RechargeEvent ports module.recharge.event.RechargeEvent (ITaskEvent:
// ACCUMULATE_RECHARGE with targetNum = virtual ? prePayMoney : payMoney;
// concrete listener: PlayerService marks create_pay when created today).
type RechargeEvent struct {
	PlayerID int64
	Recharge *store.Recharge
}

// PayMoney ports RechargeEvent.getPayMoney.
func (e RechargeEvent) PayMoney() int64 {
	if e.Recharge == nil {
		return 0
	}
	if e.Recharge.Virtual {
		return e.Recharge.PrePayMoney
	}
	return e.Recharge.PayMoney
}

// RecruitNumEvent ports module.recruit.event.RecruitNumEvent (ITaskEvent:
// RECRUIT_NUM + NUMBER_OF_DRAWS condition 1; listener: RecruitTimesLogger).
type RecruitNumEvent struct {
	PlayerID    int64
	Multiple    int32
	CostDiamond bool
}

// HeroRecruitRankEvent ports module.promotions.p1008chongbang.event.HeroRecruitRankEvent
// (listener: HeroRecruitRankService).
type HeroRecruitRankEvent struct {
	PlayerID int64
	TypeID   int32
}

// RecruitRefreshEvent ports module.recruit.event.RecruitRefreshEvent
// (ITaskEvent: RECRUIT_REFRESH when countHand; listener: RecruitTimesLogger).
type RecruitRefreshEvent struct {
	PlayerID    int64
	RefreshType int32
}

// MainlineFormationChangeEvent ports
// module.mainline.event.MainlineFormationChangeEvent (ITaskEvent:
// FORMATION_NUM; listeners: FightingRankService, HeroesRankService,
// PlayerService.listen updates player fighting/image + PlayerFightingEvent).
type MainlineFormationChangeEvent struct {
	Pid       int64
	Num       int32
	Fighting  int64
	Leader    int32
	GameCause int32
}

// EquipWearChangEvent ports module.equip.event.EquipWearChangEvent
// (ITaskEvent: WEAR_EQUIP; listener: EquipRankService).
type EquipWearChangEvent struct {
	Pid int64
}

// FogOpenEvent ports module.mainline.event.FogOpenEvent (ITaskEvent:
// BUILDING_CLEANSING{scene}; listener: MainlineFogRankService).
type FogOpenEvent struct {
	PlayerID int64
	SceneID  int32
	FogID    int32
}

// PlayerFightingEvent ports module.player.event.PlayerFightingEvent
// (ITaskEvent: FIGHTING_NUM; posted by PlayerService.listen on mainline
// formation change).
type PlayerFightingEvent struct {
	Player *store.Player
}

// registerPlayerFightingEvents ports PlayerService.listen(MainlineFormationChangeEvent)
// (updates player.fighting/image, posts PlayerFightingEvent and writes
// player_fighting_log_YYYYMM) plus the ITaskEvent FIGHTING_NUM subscriber.
func (s *Service) registerPlayerFightingEvents() {
	eventbus.Subscribe(s.events, func(ctx context.Context, e MainlineFormationChangeEvent) {
		p, err := s.players.GetByID(ctx, e.Pid)
		if err != nil || p == nil {
			if err != nil {
				slog.Error("player fighting event: load player failed", "playerID", e.Pid, "err", err)
			}
			return
		}
		if p.Fighting == e.Fighting {
			return
		}
		delta := e.Fighting - p.Fighting
		p.Fighting = e.Fighting
		p.Image = e.Leader
		if err := s.players.Update(ctx, p); err != nil {
			slog.Error("player fighting event: update player failed", "playerID", p.ID, "err", err)
			return
		}
		s.reportPlayer(p)
		eventbus.Post(ctx, s.events, PlayerFightingEvent{Player: p})
		s.writePlayerFightingLog(ctx, &store.PlayerFightingLog{
			OwnerID:       p.ID,
			OwnerName:     p.Nick,
			ThingName:     "战斗力",
			Delta:         delta,
			Curr:          p.Fighting,
			GameCause:     e.GameCause,
			GameCauseText: gameCauseText(e.GameCause),
			Time:          time.Now(),
		})
	})
	eventbus.Subscribe(s.events, func(ctx context.Context, e PlayerFightingEvent) {
		if e.Player == nil {
			return
		}
		s.emitTaskChanges(ctx, e.Player.ID, []taskChange{taskChangeOf(TaskFightingNum, nil, e.Player.Fighting)})
	})
}

func (s *Service) writePlayerFightingLog(ctx context.Context, l *store.PlayerFightingLog) {
	if s.playerFightingLogs == nil || l == nil {
		return
	}
	if err := s.playerFightingLogs.Insert(ctx, l); err != nil {
		slog.Error("player fighting log insert failed", "playerID", l.OwnerID, "err", err)
	}
}

// registerRechargeEvents ports PlayerService.listen(RechargeEvent): when the
// player was created on the same local calendar day (LocalDateTimeUtil.isSameDay,
// plain date comparison, not the 05:00 game day), set create_pay=true.
func (s *Service) registerRechargeEvents() {
	eventbus.Subscribe(s.events, func(ctx context.Context, e RechargeEvent) {
		p, err := s.players.GetByID(ctx, e.PlayerID)
		if err != nil {
			slog.Error("recharge event: load player failed", "playerID", e.PlayerID, "err", err)
			return
		}
		if p == nil {
			return
		}
		now := time.Now()
		iy, im, id := p.InsertTime.Date()
		ny, nm, nd := now.Date()
		if iy == ny && im == nm && id == nd {
			p.CreatePay = true
			if err := s.players.Update(ctx, p); err != nil {
				slog.Error("recharge event: update create_pay failed", "playerID", e.PlayerID, "err", err)
			}
		}
	})
}

// registerEvents wires the event-bus subscribers ported so far.
//
// Java EventDispatcher merges handlers registered on the concrete event class
// before handlers registered on implemented interfaces (ITaskEvent), so module
// listeners (e.g. XianShiLiBaoService) are subscribed before the task-system
// listeners below.
func (s *Service) registerEvents() {
	s.registerXianShiLiBaoEvents()
	s.registerRechargeEvents()
	s.registerMeiRiChongZhiEvents()
	s.registerRecruitEvents()
	s.registerChongBangEvents()
	s.registerRankEvents()

	s.registerPlayerFightingEvents()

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
	eventbus.Subscribe(s.events, func(ctx context.Context, e VillageLevelEvent) {
		s.emitTaskChanges(ctx, e.Pid, []taskChange{
			taskChangeOf(TaskCompleteDuplicate, []int32{BattleTypeVillageDefense}, 1),
		})
	})
	eventbus.Subscribe(s.events, func(ctx context.Context, e PurgatoryLevelEvent) {
		s.emitTaskChanges(ctx, e.Pid, []taskChange{
			taskChangeOf(TaskCompleteDuplicate, []int32{BattleTypePurgatory}, 1),
		})
	})
	eventbus.Subscribe(s.events, func(ctx context.Context, e TowerChallengeTimesEvent) {
		s.emitTaskChanges(ctx, e.PlayerID, []taskChange{
			taskChangeOf(TaskTowerChallengeTimes, []int32{e.TowerType}, 1),
			taskChangeOfDefault(TaskTowerChallengeNum),
		})
	})
	eventbus.Subscribe(s.events, func(ctx context.Context, e TowerWinEvent) {
		s.emitTaskChanges(ctx, e.PlayerID, []taskChange{
			taskChangeOf(TaskTowerFloor, []int32{e.TowerType}, int64(e.Layer)),
		})
	})
	eventbus.Subscribe(s.events, func(ctx context.Context, e ChallengeDungeonsEvent) {
		s.emitTaskChanges(ctx, e.PlayerID, []taskChange{
			taskChangeOf(TaskChallengeDungeons, []int32{e.DungeonID}, 1),
			taskChangeOf(TaskCompleteDuplicate, []int32{BattleTypeDungeon}, 1),
		})
	})
	eventbus.Subscribe(s.events, func(ctx context.Context, e RechargeEvent) {
		s.emitTaskChanges(ctx, e.PlayerID, []taskChange{
			taskChangeOf(TaskAccumulateRecharge, nil, e.PayMoney()),
		})
	})
	eventbus.Subscribe(s.events, func(ctx context.Context, e RecruitNumEvent) {
		s.emitTaskChanges(ctx, e.PlayerID, []taskChange{
			taskChangeOfDefault(TaskRecruitNum),
			taskChangeOf(TaskNumberOfDraws, []int32{1}, 1),
		})
	})
	eventbus.Subscribe(s.events, func(ctx context.Context, e RecruitRefreshEvent) {
		if isRefreshCountHand(e.RefreshType) {
			s.emitTaskChanges(ctx, e.PlayerID, []taskChange{taskChangeOfDefault(TaskRecruitRefresh)})
		}
	})
	// MainlineTaskRewardEvent has a listener in Java (XianShiLiBaoService) but
	// is never posted by any Java caller, so it is intentionally not posted.
}
