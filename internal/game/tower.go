package game

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"google.golang.org/protobuf/proto"

	pb "github.com/YaoQiFeng-96/blyx-go/gen/pb"
	"github.com/YaoQiFeng-96/blyx-go/internal/bizerr"
	"github.com/YaoQiFeng-96/blyx-go/internal/design"
	"github.com/YaoQiFeng-96/blyx-go/internal/eventbus"
	"github.com/YaoQiFeng-96/blyx-go/internal/store"
)

// TowerType values (Java module.tower.constant.TowerType).
const (
	TowerTypeNormal   int32 = 1 // 普通塔, allowElement 0
	TowerTypeStrength int32 = 2 // 力量塔, allowElement 1
	TowerTypeAgility  int32 = 3 // 敏捷塔, allowElement 2
	TowerTypeWisdom   int32 = 4 // 智力塔, allowElement 3
)

// getTowerEntity ports TowerService.getEntity (PlayerOneToOneResetableService):
// load or create the row (daily_time=now), then apply the daily reset (when
// now > daily_time: advance daily_time to nextDayOTime and send the tower
// daily reward mail for the current normal layer).
func (s *Service) getTowerEntity(ctx context.Context, pid int64) (*store.Tower, error) {
	row, err := s.towers.Get(ctx, pid)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	if row == nil {
		row = &store.Tower{Pid: pid, DailyTime: now}
		if err := s.towers.Insert(ctx, row); err != nil {
			if !store.IsDuplicateKey(err) {
				return nil, err
			}
			if row, err = s.towers.Get(ctx, pid); err != nil {
				return nil, err
			}
			if row == nil {
				return nil, fmt.Errorf("tower row missing after duplicate insert")
			}
		}
	}
	// Java checks now.isAfter(dailyTime) with a second LocalDateTime.now(), so
	// a freshly created row is immediately advanced to nextDayOTime as well.
	resetNow := time.Now()
	if resetNow.After(row.DailyTime) {
		row.DailyTime = nextDayOTime(resetNow)
		if err := s.towerDailyReset(ctx, row); err != nil {
			return nil, err
		}
		if err := s.towers.Update(ctx, row); err != nil {
			return nil, err
		}
	}
	return row, nil
}

// towerDailyReset ports TowerService.doDailyReset: for the current normal
// tower layer config, insert a TOWER_REWARD mail with the layer config's
// dailyRewards attached. Java calls mailService.insert(mail) directly (no
// MailPushMessage).
func (s *Service) towerDailyReset(ctx context.Context, row *store.Tower) error {
	cfg := s.tables.Tower.FindInTypeLayerIndex(TowerTypeNormal, row.NormalLayer)
	if cfg == nil || len(cfg.DailyRewards) == 0 {
		return nil
	}
	mail, err := s.newMail(ctx, row.Pid, MailTemplateTowerReward, nil,
		mailArgsOf(row.NormalLayer), cfg.DailyRewards, GameCauseTowerReward)
	if err != nil {
		return err
	}
	return s.mailsRepo.Insert(ctx, mail)
}

// PushTower ports TowerHandler.pushInfo (DETAIL): TowerInfoResponse(1800001).
func (s *Service) PushTower(ctx context.Context, pid int64) (proto.Message, error) {
	t, err := s.getTowerEntity(ctx, pid)
	if err != nil {
		return nil, err
	}
	return &pb.TowerInfoResponse{
		NormalLayer:   t.NormalLayer,
		StrengthLayer: t.StrengthLayer,
		AgilityLayer:  t.AgilityLayer,
		WisdomLayer:   t.WisdomLayer,
	}, nil
}

// ---------- TowerBattleProcessor ----------

func isTowerBattleType(battleType int32) bool {
	return battleType >= BattleTypeTower && battleType <= BattleTypeTowerOfWisdom
}

// towerTypeOfBattle maps BattleType 2..5 to TowerType 1..4.
func towerTypeOfBattle(battleType int32) int32 { return battleType - 1 }

// towerBattleTypeOf maps TowerType 1..4 to BattleType 2..5.
func towerBattleTypeOf(towerType int32) int32 { return towerType + 1 }

// towerAllowElement ports TowerType.allowElement: NORMAL 0, STRENGTH 1,
// AGILITY 2, WISDOM 3 (i.e. towerType-1).
func towerAllowElement(towerType int32) int32 {
	if towerType <= TowerTypeNormal {
		return 0
	}
	return towerType - 1
}

// towerAllowElementForBattle returns the allowed hero element of a tower
// battle type (0 for NORMAL and non-tower battle types).
func towerAllowElementForBattle(battleType int32) int32 {
	if !isTowerBattleType(battleType) {
		return 0
	}
	return towerAllowElement(towerTypeOfBattle(battleType))
}

func towerLayerOf(t *store.Tower, towerType int32) int32 {
	switch towerType {
	case TowerTypeNormal:
		return t.NormalLayer
	case TowerTypeStrength:
		return t.StrengthLayer
	case TowerTypeAgility:
		return t.AgilityLayer
	case TowerTypeWisdom:
		return t.WisdomLayer
	}
	return 0
}

func towerSetLayer(t *store.Tower, towerType, layer int32) {
	switch towerType {
	case TowerTypeNormal:
		t.NormalLayer = layer
	case TowerTypeStrength:
		t.StrengthLayer = layer
	case TowerTypeAgility:
		t.AgilityLayer = layer
	case TowerTypeWisdom:
		t.WisdomLayer = layer
	}
}

// javaDayOfWeek converts Go's Sunday=0..Saturday=6 to Java's Monday=1..Sunday=7.
func javaDayOfWeek(now time.Time) int64 {
	wd := int64(now.Weekday())
	if wd == 0 {
		return 7
	}
	return wd
}

// towerCheckOptionDate ports checkOptionDate of the four tower processors:
// NORMAL is always open; the others require today's Java day-of-week in the
// matching BattleConst list.
func (s *Service) towerCheckOptionDate(towerType int32, now time.Time) bool {
	switch towerType {
	case TowerTypeNormal:
		return true
	case TowerTypeStrength:
		return containsInt64(s.tables.BattleConst.Ints("tower_strength"), javaDayOfWeek(now))
	case TowerTypeAgility:
		return containsInt64(s.tables.BattleConst.Ints("tower_agility"), javaDayOfWeek(now))
	case TowerTypeWisdom:
		return containsInt64(s.tables.BattleConst.Ints("tower_wisdom"), javaDayOfWeek(now))
	}
	return false
}

func (s *Service) getTowerContext(pid int64) *battleContext {
	s.battleMu.Lock()
	defer s.battleMu.Unlock()
	return s.towerCtx[pid]
}

func (s *Service) setTowerContext(pid int64, bc *battleContext) {
	s.battleMu.Lock()
	defer s.battleMu.Unlock()
	s.towerCtx[pid] = bc
	s.currBattle[pid] = bc
}

func (s *Service) removeTowerContext(pid int64) {
	s.battleMu.Lock()
	defer s.battleMu.Unlock()
	delete(s.towerCtx, pid)
}

// onTowerLogout ports BaseBattleProcessor.listen(PlayerLogoutEvent) for the
// tower battle types (cleanOnLogout=true).
func (s *Service) onTowerLogout(pid int64) {
	s.battleMu.Lock()
	defer s.battleMu.Unlock()
	delete(s.towerCtx, pid)
	if bc := s.currBattle[pid]; bc != nil && isTowerBattleType(bc.battleType) {
		delete(s.currBattle, pid)
	}
}

// towerRefreshMonster ports BaseTowerBattleProcessor.refreshMonster: look up
// Tower(type, current cleared layer + 1) (missing -> DesignNotFound) and spawn
// one monster per config entry whose pos equals the spawn point id.
func (s *Service) towerRefreshMonster(ctx context.Context, c *battleContext, mp design.MapSpawnPoint) ([]*battleSprite, error) {
	tower, err := s.getTowerEntity(ctx, c.playerID)
	if err != nil {
		return nil, err
	}
	towerType := towerTypeOfBattle(c.battleType)
	cfg := s.tables.Tower.GetInTypeLayerIndex(towerType, towerLayerOf(tower, towerType)+1)
	if cfg == nil {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	var out []*battleSprite
	for _, m := range cfg.Monster {
		if m.Pos != mp.ID {
			continue
		}
		mc := s.tables.Monster.Get(m.MonsterID)
		if mc == nil {
			slog.Error("未找到怪物", "monsterPoint", mp.ID, "monster", m.MonsterID)
			continue
		}
		sp := s.spawnMonster(c, mc, teamDef, cfg.RefreshType, int32(mp.X), int32(mp.Y))
		out = append(out, sp)
	}
	return out, nil
}

// towerOnKillSprite ports BaseTowerBattleProcessor.onKillSprite: marks the
// requested sprites dead (no side filtering, no drops) and returns
// RebornTime=-1.
func (s *Service) towerOnKillSprite(c *battleContext, spriteIDs []int32) []*pb.PbKillSprite {
	result := make([]*pb.PbKillSprite, 0, len(spriteIDs))
	for _, sid := range spriteIDs {
		sp := c.allSprites[sid]
		if sp == nil {
			continue
		}
		sp.Alive = false
		result = append(result, &pb.PbKillSprite{Id: sp.ID, RebornTime: -1})
	}
	return result
}

// checkTowerBattleEnd ports BaseTowerBattleProcessor.checkBattleEnd.
func (s *Service) checkTowerBattleEnd(ctx context.Context, c *battleContext) (*pb.PbBattleEndData, error) {
	bt := s.tables.BattleType.Get(c.battleType)
	if bt == nil {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	battleTime := bt.BattleTime
	useTime := time.Now().UnixMilli() - c.startTime
	if isTeamAllDeadNoReborn(c.atkTeam) || useTime > battleTime {
		s.removeTowerContext(c.playerID)
		s.returnToMainlineScene(c.playerID)
		eventbus.Post(ctx, s.events, TowerLoseEvent{PlayerID: c.playerID})
		return &pb.PbBattleEndData{Status: pb.PbBattleEndStatus_FAIL}, nil
	}
	if !isTeamAllDeadNoReborn(c.defTeam) {
		return &pb.PbBattleEndData{Status: pb.PbBattleEndStatus_BATTLING}, nil
	}
	tower, err := s.getTowerEntity(ctx, c.playerID)
	if err != nil {
		return nil, err
	}
	towerType := towerTypeOfBattle(c.battleType)
	layer := towerLayerOf(tower, towerType) + 1
	towerSetLayer(tower, towerType, layer)
	if err := s.towers.Update(ctx, tower); err != nil {
		return nil, err
	}
	cfg := s.tables.Tower.GetInTypeLayerIndex(towerType, layer)
	if cfg == nil {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	receipt, err := s.ThingAddCause(ctx, c.playerID, cfg.Rewards, NoticeSilent, GameCauseTowerPass, "")
	if err != nil {
		return nil, err
	}
	eventbus.Post(ctx, s.events, TowerWinEvent{PlayerID: c.playerID, TowerType: towerType, Layer: layer})
	s.removeTowerContext(c.playerID)
	s.returnToMainlineScene(c.playerID)
	result := &pb.PbTowerBattleResult{TowerType: towerType, Layer: layer}
	for _, d := range receipt.details {
		result.Rewards = append(result.Rewards, &pb.PbThing{Identity: d.ThingID, Num: d.Num, Data: d.Extra})
	}
	data, _ := proto.Marshal(result)
	return &pb.PbBattleEndData{Status: pb.PbBattleEndStatus_WIN, Data: data}, nil
}

// rankTowerListen ports TowerNormalRankService.listen(TowerWinEvent): only
// the normal tower updates rank type 11 (score = normal_layer), with rank
// reward progress updated too.
func (s *Service) rankTowerListen(ctx context.Context, e TowerWinEvent) {
	if e.TowerType != TowerTypeNormal {
		return
	}
	tower, err := s.getTowerEntity(ctx, e.PlayerID)
	if err != nil {
		slog.Error("rank tower load failed", "playerID", e.PlayerID, "err", err)
		return
	}
	if err := s.updateRank(ctx, 11, tower.Pid, int64(tower.NormalLayer), 0); err != nil {
		slog.Error("rank update failed", "rankType", 11, "playerID", tower.Pid, "err", err)
		return
	}
	if err := s.updateRankReward(ctx, 11, tower.Pid, int64(tower.NormalLayer)); err != nil {
		slog.Error("rank reward update failed", "rankType", 11, "playerID", tower.Pid, "err", err)
	}
}
