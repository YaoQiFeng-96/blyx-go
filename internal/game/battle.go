package game

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"sort"
	"time"

	"google.golang.org/protobuf/proto"

	pb "github.com/YaoQiFeng-96/blyx-go/gen/pb"
	"github.com/YaoQiFeng-96/blyx-go/internal/bizerr"
	"github.com/YaoQiFeng-96/blyx-go/internal/design"
	"github.com/YaoQiFeng-96/blyx-go/internal/eventbus"
	"github.com/YaoQiFeng-96/blyx-go/internal/store"
)

// Team sides (com.xiugou.x1.battle.constant.TeamSide).
const (
	teamAtk int32 = 1
	teamDef int32 = 2
)

// Sprite types (com.xiugou.x1.battle.constant.SpriteType).
const (
	spriteHero    int32 = 1
	spriteMonster int32 = 2
)

// battleSprite mirrors com.xiugou.x1.battle.sprite.Sprite (only the state
// tracked by the server; combat itself is simulated on the client).
type battleSprite struct {
	ID         int32
	SpriteType int32
	Identity   int32
	Level      int32
	Side       int32
	Element    int32
	ConfigID   int32
	Alive      bool
	RebornTime int64
	HP         int64
	Ctype      int32
	Cx         int32
	Cy         int32
	FogArea    int32
	Attr       *pb.PbBattleAttr
	panelMaxHp int64
}

func buildPbSprite(sp *battleSprite) *pb.PbSprite {
	typ := pb.PbSpriteType_HERO
	if sp.SpriteType == spriteMonster {
		typ = pb.PbSpriteType_MONSTER
	}
	return &pb.PbSprite{
		Id:         sp.ID,
		Type:       typ,
		Identity:   sp.Identity,
		Level:      sp.Level,
		RebornTime: sp.RebornTime,
		Ctype:      sp.Ctype,
		Cx:         sp.Cx,
		Cy:         sp.Cy,
		BattleAttr: battleAttrForClient(sp.Attr),
		ConfigId:   sp.ConfigID,
		FogArea:    sp.FogArea,
	}
}

// harvestThing mirrors com.xiugou.x1.battle.sprite.HarvestThing.
type harvestThing struct {
	ID         int32
	Identity   int32
	RebornTime int64
	Ctype      int32
	Cx         int32
	Cy         int32
	FogArea    int32
}

func buildPbHarvest(h *harvestThing) *pb.PbHarvest {
	return &pb.PbHarvest{
		Id: h.ID, Identity: h.Identity, RebornTime: h.RebornTime,
		Ctype: h.Ctype, Cx: h.Cx, Cy: h.Cy, FogArea: h.FogArea,
	}
}

// battleZone mirrors com.xiugou.x1.battle.sprite.Zone.
type battleZone struct {
	ID             int32
	Sprites        []*battleSprite
	Harvests       map[int32]*harvestThing
	AidSprite      *battleSprite
	RemoveSpriteID int32
}

func buildPbZone(z *battleZone) *pb.PbZone {
	out := &pb.PbZone{ZoneId: z.ID}
	for _, sp := range z.Sprites {
		out.Sprites = append(out.Sprites, buildPbSprite(sp))
	}
	ids := make([]int32, 0, len(z.Harvests))
	for id := range z.Harvests {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	for _, id := range ids {
		out.Harvests = append(out.Harvests, buildPbHarvest(z.Harvests[id]))
	}
	if z.AidSprite != nil {
		out.AidSprite = buildPbSprite(z.AidSprite)
	}
	out.RemoveSpriteId = z.RemoveSpriteID
	return out
}

// battleTeam mirrors com.xiugou.x1.battle.BattleTeam.
type battleTeam struct {
	all   map[int32]*battleSprite
	alive []*battleSprite
	dead  []*battleSprite
}

func newBattleTeam() *battleTeam {
	return &battleTeam{all: map[int32]*battleSprite{}}
}

func (t *battleTeam) addSprite(sp *battleSprite) {
	t.all[sp.ID] = sp
	t.alive = append(t.alive, sp)
}

func (t *battleTeam) cleanSprites() {
	t.all = map[int32]*battleSprite{}
	t.alive = nil
	t.dead = nil
}

func (t *battleTeam) burySprite(sp *battleSprite) {
	t.dead = append(t.dead, sp)
	for i, s := range t.alive {
		if s == sp {
			t.alive = append(t.alive[:i], t.alive[i+1:]...)
			break
		}
	}
}

func (t *battleTeam) reliveSprite(sp *battleSprite) {
	for i, s := range t.dead {
		if s == sp {
			t.dead = append(t.dead[:i], t.dead[i+1:]...)
			break
		}
	}
	t.alive = append(t.alive, sp)
}

func (t *battleTeam) sortedSprites() []*battleSprite {
	out := make([]*battleSprite, 0, len(t.all))
	for _, sp := range t.all {
		out = append(out, sp)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// battleContext mirrors com.xiugou.x1.battle.BattleContext.
type battleContext struct {
	playerID         int64
	battleType       int32
	sceneID          int32
	zoneMap          map[int32]*battleZone
	allSprites       map[int32]*battleSprite
	atkTeam          *battleTeam
	defTeam          *battleTeam
	currZoneID       int32
	stage            int32
	startTime        int64
	mainHeroIdentity int32
	clientParams     []byte
	idGen            int32
	villageParam     *villageParam   // VILLAGE_DEFENSE extraParam (soul stone exp, fence count)
	extraParam       any             // PURGATORY extraParam (*purgatoryParam)
	drops            map[int32]int64 // PURGATORY accumulated BattleDrop item -> num
}

func (c *battleContext) addDrop(item int32, num int64) {
	if c.drops == nil {
		c.drops = map[int32]int64{}
	}
	c.drops[item] += num
}

func newBattleContext(playerID int64, battleType, sceneID int32) *battleContext {
	return &battleContext{
		playerID:   playerID,
		battleType: battleType,
		sceneID:    sceneID,
		zoneMap:    map[int32]*battleZone{},
		allSprites: map[int32]*battleSprite{},
		atkTeam:    newBattleTeam(),
		defTeam:    newBattleTeam(),
	}
}

func (c *battleContext) nextID() int32 {
	c.idGen++
	return c.idGen
}

// ---------- context registry ----------

func (s *Service) newBattleContext(playerID int64, battleType, sceneID int32) *battleContext {
	return newBattleContext(playerID, battleType, sceneID)
}

func (s *Service) getBattleContext(pid int64) *battleContext {
	s.battleMu.Lock()
	defer s.battleMu.Unlock()
	return s.battleCtxs[pid]
}

func (s *Service) getCurrBattleContext(pid int64) *battleContext {
	s.battleMu.Lock()
	defer s.battleMu.Unlock()
	return s.currBattle[pid]
}

func (s *Service) setBattleContext(pid int64, bc *battleContext) {
	s.battleMu.Lock()
	defer s.battleMu.Unlock()
	s.battleCtxs[pid] = bc
	s.currBattle[pid] = bc
}

// GoldenPigBattleProcessor.playerToContextMap helpers.
func (s *Service) getGoldenPigContext(pid int64) *battleContext {
	s.battleMu.Lock()
	defer s.battleMu.Unlock()
	return s.goldenPigCtx[pid]
}

func (s *Service) setGoldenPigContext(pid int64, bc *battleContext) {
	s.battleMu.Lock()
	defer s.battleMu.Unlock()
	s.goldenPigCtx[pid] = bc
	s.currBattle[pid] = bc
}

func (s *Service) removeGoldenPigContext(pid int64) {
	s.battleMu.Lock()
	defer s.battleMu.Unlock()
	delete(s.goldenPigCtx, pid)
}

// returnToMainlineScene ports MainlineBattleProcessor.returnToMainlineScene:
// switch currBattle back to the mainline context when one exists (otherwise the
// stale goldenpig context is left in currBattle, matching Java).
func (s *Service) returnToMainlineScene(pid int64) {
	s.battleMu.Lock()
	defer s.battleMu.Unlock()
	if c := s.battleCtxs[pid]; c != nil {
		s.currBattle[pid] = c
	}
}

// CleanBattle ports MainlineBattleProcessor.cleanBattle (run by MainlineTimer
// every 10 minutes): drop the MAINLINE battle context of offline players whose
// last_logout_time + 30min is before now.
func (s *Service) CleanBattle(ctx context.Context) {
	now := time.Now()
	s.battleMu.Lock()
	pids := make([]int64, 0, len(s.battleCtxs))
	for pid := range s.battleCtxs {
		pids = append(pids, pid)
	}
	s.battleMu.Unlock()
	for _, pid := range pids {
		if s.isPlayerOnline(pid) {
			continue
		}
		p, err := s.players.GetByID(ctx, pid)
		if err != nil {
			slog.Error("cleanBattle: load player failed", "playerID", pid, "err", err)
			continue
		}
		if p == nil {
			continue
		}
		if !p.LastLogoutTime.Add(30 * time.Minute).Before(now) {
			continue
		}
		s.battleMu.Lock()
		bc := s.battleCtxs[pid]
		delete(s.battleCtxs, pid)
		if cur := s.currBattle[pid]; cur != nil && cur.battleType == BattleTypeMainline {
			delete(s.currBattle, pid)
		}
		s.battleMu.Unlock()
		if bc != nil {
			slog.Info("玩家离线后回收战斗上下文", "playerID", pid, "nick", p.Nick)
		}
	}
}

// ---------- battle context operations ----------

func (s *Service) spawnHero(c *battleContext, hero *store.Hero, side int32) *battleSprite {
	panel := battleAttrFromJSON(hero.PanelAttrJSON)
	var element int32
	if ht := s.tables.HeroType.Get(hero.Identity); ht != nil {
		element = ht.Element
	}
	return &battleSprite{
		ID:         c.nextID(),
		SpriteType: spriteHero,
		Identity:   hero.Identity,
		Level:      hero.Level,
		Side:       side,
		Element:    element,
		Alive:      true,
		HP:         panel.MaxHp,
		Attr:       cloneBattleAttr(panel),
		panelMaxHp: panel.MaxHp,
	}
}

func (s *Service) spawnMonster(c *battleContext, cfg *design.MonsterRow, side, ctype, cx, cy int32) *battleSprite {
	panel := battleAttrFromKeyvs(cfg.Attribute)
	attr := cloneBattleAttr(panel)
	battleAttrAddKeyvs(attr, s.tables.BattleConst.Keyvs("monster_init_attr"))
	return &battleSprite{
		ID:         c.nextID(),
		SpriteType: spriteMonster,
		Identity:   cfg.ID,
		Level:      cfg.Level,
		Side:       side,
		ConfigID:   cfg.ID,
		Alive:      true,
		HP:         panel.MaxHp,
		Ctype:      ctype,
		Cx:         cx,
		Cy:         cy,
		Attr:       attr,
		panelMaxHp: panel.MaxHp,
	}
}

func (s *Service) reviveAllHero(c *battleContext) {
	for len(c.atkTeam.dead) > 0 {
		sp := c.atkTeam.dead[0]
		sp.Alive = true
		sp.RebornTime = 0
		sp.HP = sp.panelMaxHp
		c.atkTeam.reliveSprite(sp)
	}
}

func (s *Service) setHeroes(c *battleContext, heroes []*store.Hero, side int32) {
	team := c.defTeam
	if side == teamAtk {
		team = c.atkTeam
	}
	currHeroes := map[int32]*battleSprite{}
	for _, sp := range team.all {
		if sp.SpriteType == spriteHero {
			currHeroes[sp.Identity] = sp
		}
	}
	battleHeroes := make([]*battleSprite, 0, len(heroes))
	for _, h := range heroes {
		if sp := currHeroes[h.Identity]; sp != nil {
			battleHeroes = append(battleHeroes, sp)
			continue
		}
		battleHeroes = append(battleHeroes, s.spawnHero(c, h, teamSideOf(team, c)))
	}
	for _, sp := range team.all {
		delete(c.allSprites, sp.ID)
	}
	team.cleanSprites()
	for _, sp := range battleHeroes {
		c.allSprites[sp.ID] = sp
		team.addSprite(sp)
	}
}

func teamSideOf(team *battleTeam, c *battleContext) int32 {
	if team == c.atkTeam {
		return teamAtk
	}
	return teamDef
}

// buildZone ports BattleContext.buildZone: always builds a fresh zone (the
// commented-out reuse in Java is disabled), spawning monsters/resources from
// the map data.
func (s *Service) buildZone(ctx context.Context, c *battleContext, zoneID int32, mapData *design.MapData) (*battleZone, error) {
	zone := &battleZone{ID: zoneID, Harvests: map[int32]*harvestThing{}}
	if mapData != nil {
		for _, mp := range mapData.MonsterPoints {
			for i := int32(0); i < mp.MaxNum; i++ {
				cfg := s.tables.Monster.Get(mp.ID)
				if cfg == nil {
					slog.Error("battle zone monster config missing", "battleType", c.battleType, "zone", zoneID, "monster", mp.ID)
					continue
				}
				sp := s.spawnMonster(c, cfg, teamDef, 1, int32(mp.X), int32(mp.Y))
				sp.FogArea = mp.FogArea
				zone.Sprites = append(zone.Sprites, sp)
				c.allSprites[sp.ID] = sp
				c.defTeam.addSprite(sp)
			}
		}
		// map_monster_point: MainlineBattleProcessor.refreshMonster returns no
		// monsters; GoldenPig/VillageDefense refreshMonster spawns the stage
		// monsters matching each spawn point.
		for _, mp := range mapData.MapMonsterPts {
			if c.battleType != BattleTypeGoldenPig && c.battleType != BattleTypePurgatory &&
				c.battleType != BattleTypeVillageDefense && c.battleType != BattleTypeDungeon &&
				!isTowerBattleType(c.battleType) {
				continue
			}
			var monsters []*battleSprite
			var err error
			switch {
			case c.battleType == BattleTypeGoldenPig:
				monsters, err = s.goldenPigRefreshMonster(c, mp)
			case c.battleType == BattleTypePurgatory:
				monsters, err = s.purgatoryRefreshMonster(ctx, c, zoneID, mp)
			case c.battleType == BattleTypeDungeon:
				monsters, err = s.dungeonRefreshMonster(ctx, c, zoneID, mp)
			case isTowerBattleType(c.battleType):
				monsters, err = s.towerRefreshMonster(ctx, c, mp)
			default:
				monsters, err = s.villageRefreshMonster(ctx, c, mp)
			}
			if err != nil {
				return nil, err
			}
			for _, sp := range monsters {
				zone.Sprites = append(zone.Sprites, sp)
				c.allSprites[sp.ID] = sp
				c.defTeam.addSprite(sp)
			}
		}
		for _, rp := range mapData.ResourcePoints {
			for i := int32(0); i < rp.MaxNum; i++ {
				h := &harvestThing{
					ID:       c.nextID(),
					Identity: rp.ID,
					Ctype:    1,
					Cx:       int32(rp.X),
					Cy:       int32(rp.Y),
					FogArea:  rp.FogArea,
				}
				zone.Harvests[h.ID] = h
			}
		}
	}
	if c.battleType == BattleTypeArena {
		sprites, err := s.arenaSpecialRefreshMonsters(ctx, c)
		if err != nil {
			return nil, err
		}
		for _, sp := range sprites {
			zone.Sprites = append(zone.Sprites, sp)
			c.allSprites[sp.ID] = sp
			c.defTeam.addSprite(sp)
		}
	}
	c.zoneMap[zone.ID] = zone
	return zone, nil
}

func (s *Service) burySprite(c *battleContext, sp *battleSprite) {
	delete(c.allSprites, sp.ID)
	if sp.Side == teamAtk {
		c.atkTeam.burySprite(sp)
	} else {
		c.defTeam.burySprite(sp)
	}
}

func (s *Service) isAtkTeamAllDead(c *battleContext) bool {
	now := time.Now().UnixMilli()
	for _, sp := range c.atkTeam.all {
		if sp.Alive {
			return false
		}
		// canRebornWithTime is true for MAINLINE
		if now >= sp.RebornTime {
			sp.Alive = true
			return false
		}
	}
	return true
}

// ---------- BaseBattleProcessor.enter (MAINLINE) ----------

func (s *Service) updateFormation(ctx context.Context, pid int64, battleType, mainHero int32, posList []*pb.PbFormationPos) ([]heroAndPos, int32, error) {
	result, resultMain, err := s.buildFormationResult(ctx, pid, mainHero, posList)
	if err != nil {
		return nil, 0, err
	}
	if int32(len(result)) > s.formationLimit(ctx, pid) {
		return nil, 0, bizerr.New(bizerr.BattleHeroLimit)
	}
	// BaseTowerBattleProcessor.checkFormation: element restriction of the
	// strength/agility/wisdom towers.
	if allow := towerAllowElementForBattle(battleType); allow != 0 {
		for _, hp := range result {
			ht := s.tables.HeroType.Get(hp.hero.Identity)
			if ht == nil {
				return nil, 0, bizerr.New(bizerr.DesignNotFound)
			}
			if ht.Element != allow {
				return nil, 0, bizerr.New(bizerr.TowerNeedElement)
			}
		}
	}
	if _, err := s.checkAndUpdateFormation(ctx, pid, battleType, resultMain, result); err != nil {
		return nil, 0, err
	}
	return result, resultMain, nil
}

// getMainlineSceneOrThrow ports MainlineSceneService.getOrThrow.
func (s *Service) getMainlineSceneOrThrow(ctx context.Context, pid int64, identity int32) (*store.MainlineScene, error) {
	scene, err := s.mainlineScenes.GetByPidAndIdentity(ctx, pid, identity)
	if err != nil {
		return nil, err
	}
	if scene == nil {
		return nil, bizerr.New(bizerr.MainlineLock, fmt.Sprint(identity))
	}
	return scene, nil
}

// EnterBattle ports BattleHandler.enterBattle (MAINLINE and GOLDEN_PIG).
func (s *Service) EnterBattle(ctx context.Context, pid int64, req *pb.EnterBattleRequest) (*pb.EnterBattleResponse, error) {
	bt := req.GetBattleType()
	if bt < 1 || bt > battleTypeCount {
		return nil, bizerr.New(bizerr.BattleTypeWrong)
	}
	switch bt {
	case BattleTypeMainline:
		return s.enterMainlineBattle(ctx, pid, req)
	case BattleTypeTower, BattleTypeTowerOfStrength, BattleTypeTowerOfAgility, BattleTypeTowerOfWisdom:
		return s.enterTowerBattle(ctx, pid, req)
	case BattleTypeGoldenPig:
		return s.enterGoldenPigBattle(ctx, pid, req)
	case BattleTypePurgatory:
		return s.enterPurgatoryBattle(ctx, pid, req)
	case BattleTypeVillageDefense:
		return s.enterVillageBattle(ctx, pid, req)
	case BattleTypeDungeon:
		return s.enterDungeonBattle(ctx, pid, req)
	case BattleTypeArena:
		return s.enterArenaBattle(ctx, pid, req)
	default:
		return nil, bizerr.WithText(bizerr.RequestFailed, fmt.Sprintf("战斗类型%d暂未迁移", bt))
	}
}

func (s *Service) enterMainlineBattle(ctx context.Context, pid int64, req *pb.EnterBattleRequest) (*pb.EnterBattleResponse, error) {
	bt := req.GetBattleType()
	var params pb.PbMainlineBattleParam
	if err := proto.Unmarshal(req.GetBattleParams(), &params); err != nil {
		return nil, bizerr.New(bizerr.BattleParamMiss)
	}
	// canEnter
	scene, err := s.mainlineScenes.GetByPidAndIdentity(ctx, pid, req.GetMapId())
	if err != nil {
		return nil, err
	}
	if scene == nil {
		return nil, bizerr.New(bizerr.MainlineLock, fmt.Sprint(req.GetMapId()))
	}
	if scene.MaxStage+1 < params.Stage {
		return nil, bizerr.New(bizerr.MainlineStageFront)
	}
	// updateFormation
	result, resultMain, err := s.updateFormation(ctx, pid, BattleTypeMainline, req.GetMainHero(), req.GetPosList())
	if err != nil {
		return nil, err
	}
	// hasCurrContext
	stage := params.Stage
	if stage == 0 {
		stage = 1
	}
	bc := s.getBattleContext(pid)
	if bc == nil || bc.sceneID != req.GetMapId() || bc.stage != stage {
		bc = s.newBattleContext(pid, bt, req.GetMapId())
	}
	bc.mainHeroIdentity = resultMain
	heroes := make([]*store.Hero, len(result))
	for i, hp := range result {
		heroes[i] = hp.hero
	}
	s.setHeroes(bc, heroes, teamAtk)
	bc.clientParams = append([]byte(nil), req.GetBattleParams()...)
	// doEnterSetParam
	bc.stage = stage
	mp, err := s.loadMainlinePlayer(ctx, pid)
	if err != nil {
		return nil, err
	}
	mp.row.CurrBattleType = BattleTypeMainline
	mp.row.CurrScene = bc.sceneID
	if err := s.mainlinePlayers.Update(ctx, mp.row); err != nil {
		return nil, err
	}
	s.setBattleContext(pid, bc)

	resp := &pb.EnterBattleResponse{
		BattleType:   bt,
		MapId:        req.GetMapId(),
		MainHero:     bc.mainHeroIdentity,
		BattleParams: bc.clientParams,
		Type:         req.GetType(),
	}
	for _, sp := range bc.atkTeam.sortedSprites() {
		resp.Heroes = append(resp.Heroes, buildPbSprite(sp))
	}
	return resp, nil
}

// enterGoldenPigBattle ports BaseBattleProcessor.enter +
// GoldenPigBattleProcessor.canEnter/doEnterSetParam.
func (s *Service) enterGoldenPigBattle(ctx context.Context, pid int64, req *pb.EnterBattleRequest) (*pb.EnterBattleResponse, error) {
	var params pb.PbGoldenPigBattleParam
	if err := proto.Unmarshal(req.GetBattleParams(), &params); err != nil {
		return nil, bizerr.New(bizerr.BattleParamMiss)
	}
	// canEnter
	gp, err := s.getGoldenPigEntity(ctx, pid)
	if err != nil {
		return nil, err
	}
	enough, err := s.ThingEnough(ctx, pid, s.tables.BattleConst.Items("gold_pid_ticket"))
	if err != nil {
		return nil, err
	}
	if !enough {
		return nil, bizerr.New(bizerr.GoldenPigChallengeLimit)
	}
	if params.Stage > int32(len(s.tables.GoldenPigStage.All())) {
		return nil, bizerr.New(bizerr.GoldenPigMaxStage)
	}
	if params.Stage > gp.MaxStage+1 {
		return nil, bizerr.New(bizerr.GoldenPigChallengeFront)
	}
	if s.getGoldenPigContext(pid) != nil {
		return nil, bizerr.New(bizerr.GoldenPigChallenging)
	}
	// updateFormation with battleType 6
	result, resultMain, err := s.updateFormation(ctx, pid, BattleTypeGoldenPig, req.GetMainHero(), req.GetPosList())
	if err != nil {
		return nil, err
	}
	// hasCurrContext always returns null in Java (BaseBattleProcessor); new context
	bc := s.newBattleContext(pid, BattleTypeGoldenPig, req.GetMapId())
	bc.mainHeroIdentity = resultMain
	heroes := make([]*store.Hero, len(result))
	for i, hp := range result {
		heroes[i] = hp.hero
	}
	s.setHeroes(bc, heroes, teamAtk)
	bc.clientParams = append([]byte(nil), req.GetBattleParams()...)
	// doEnterSetParam
	bc.stage = params.Stage
	s.setGoldenPigContext(pid, bc)

	resp := &pb.EnterBattleResponse{
		BattleType:   req.GetBattleType(),
		MapId:        req.GetMapId(),
		MainHero:     bc.mainHeroIdentity,
		BattleParams: bc.clientParams,
		Type:         req.GetType(),
	}
	for _, sp := range bc.atkTeam.sortedSprites() {
		resp.Heroes = append(resp.Heroes, buildPbSprite(sp))
	}
	return resp, nil
}

// enterVillageBattle ports BaseBattleProcessor.enter +
// VillageDefenseBattleProcessor.canEnter/doEnterSetParam.
func (s *Service) enterVillageBattle(ctx context.Context, pid int64, req *pb.EnterBattleRequest) (*pb.EnterBattleResponse, error) {
	var params pb.PbVillageBattleParam
	if err := proto.Unmarshal(req.GetBattleParams(), &params); err != nil {
		return nil, bizerr.New(bizerr.BattleParamMiss)
	}
	// canEnter: settlement window then ticket
	vs, err := s.getVillageSystemEntity(ctx)
	if err != nil {
		return nil, err
	}
	settlement := s.tables.BattleConst.Int("dungeon_settlement_time")
	endTime := time.UnixMilli(time.Now().UnixMilli() + settlement*1000)
	if !vs.NextResetTime.After(endTime) {
		return nil, bizerr.New(bizerr.DungeonSettlementTime)
	}
	bt := s.tables.BattleType.Get(BattleTypeVillageDefense)
	if bt == nil || len(bt.FreeTicket) == 0 {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	ticket := bt.FreeTicket[0]
	enough, err := s.ThingEnough(ctx, pid, []design.Item{{Item: ticket.Item, Num: 1}})
	if err != nil {
		return nil, err
	}
	if !enough {
		return nil, bizerr.New(bizerr.VillageTicketEmpty)
	}
	// updateFormation with battleType 8 (checkFormation uses training camp max)
	result, resultMain, err := s.updateFormation(ctx, pid, BattleTypeVillageDefense, req.GetMainHero(), req.GetPosList())
	if err != nil {
		return nil, err
	}
	// hasCurrContext always returns null in Java (BaseBattleProcessor); new context
	bc := s.newBattleContext(pid, BattleTypeVillageDefense, req.GetMapId())
	bc.mainHeroIdentity = resultMain
	heroes := make([]*store.Hero, len(result))
	for i, hp := range result {
		heroes[i] = hp.hero
	}
	s.setHeroes(bc, heroes, teamAtk)
	bc.clientParams = append([]byte(nil), req.GetBattleParams()...)
	// doEnterSetParam
	bc.stage = params.Stage
	bc.villageParam = &villageParam{}
	s.setVillageContext(pid, bc)

	resp := &pb.EnterBattleResponse{
		BattleType:   req.GetBattleType(),
		MapId:        req.GetMapId(),
		MainHero:     bc.mainHeroIdentity,
		BattleParams: bc.clientParams,
		Type:         req.GetType(),
	}
	for _, sp := range bc.atkTeam.sortedSprites() {
		resp.Heroes = append(resp.Heroes, buildPbSprite(sp))
	}
	return resp, nil
}

// enterPurgatoryBattle ports BaseBattleProcessor.enter +
// PurgatoryBattleProcessor.canEnter/doEnterSetParam.
func (s *Service) enterPurgatoryBattle(ctx context.Context, pid int64, req *pb.EnterBattleRequest) (*pb.EnterBattleResponse, error) {
	var params pb.PbPurgatoryBattleParam
	if err := proto.Unmarshal(req.GetBattleParams(), &params); err != nil {
		return nil, bizerr.New(bizerr.BattleParamMiss)
	}
	// canEnter: settlement window, level+1, plus times
	ps, err := s.getPurgatorySystemEntity(ctx)
	if err != nil {
		return nil, err
	}
	settlement := s.tables.BattleConst.Int("dungeon_settlement_time")
	endTime := time.UnixMilli(time.Now().UnixMilli() + settlement*1000)
	if !ps.NextResetTime.After(endTime) {
		return nil, bizerr.New(bizerr.DungeonSettlementTime)
	}
	p, err := s.getPurgatoryEntity(ctx, pid)
	if err != nil {
		return nil, err
	}
	if req.GetMapId() > p.Level+1 {
		return nil, bizerr.New(bizerr.PurgatoryBeforeUndone)
	}
	if params.PlusFlag == 1 && !(p.FreeTimes < 2 || p.PlusTimes > 0) {
		return nil, bizerr.New(bizerr.PurgatoryPlusTimesEmpty)
	}
	// updateFormation (BaseBattleProcessor: training camp max troop limit)
	result, resultMain, err := s.updateFormation(ctx, pid, BattleTypePurgatory, req.GetMainHero(), req.GetPosList())
	if err != nil {
		return nil, err
	}
	// hasCurrContext always returns null in Java (BaseBattleProcessor); new context
	bc := s.newBattleContext(pid, BattleTypePurgatory, req.GetMapId())
	bc.mainHeroIdentity = resultMain
	heroes := make([]*store.Hero, len(result))
	for i, hp := range result {
		heroes[i] = hp.hero
	}
	s.setHeroes(bc, heroes, teamAtk)
	bc.clientParams = append([]byte(nil), req.GetBattleParams()...)
	// doEnterSetParam
	p, err = s.getPurgatoryEntity(ctx, pid)
	if err != nil {
		return nil, err
	}
	bc.extraParam = &purgatoryParam{PlusFlag: params.PlusFlag, FormationPlus: 0, Round: p.Round}
	battleAttr := newBattleAttr()
	for _, a := range parsePurgatoryAttrs(p.AttrsJSON) {
		battleAttrAddByID(battleAttr, a.AttrID, a.Value)
	}
	for _, sp := range bc.atkTeam.alive {
		if sp.Attr == nil {
			sp.Attr = newBattleAttr()
		}
		battleAttrMerge(sp.Attr, battleAttr)
	}
	s.setPurgatoryContext(pid, bc)

	resp := &pb.EnterBattleResponse{
		BattleType:   req.GetBattleType(),
		MapId:        req.GetMapId(),
		MainHero:     bc.mainHeroIdentity,
		BattleParams: bc.clientParams,
		Type:         req.GetType(),
	}
	for _, sp := range bc.atkTeam.sortedSprites() {
		resp.Heroes = append(resp.Heroes, buildPbSprite(sp))
	}
	return resp, nil
}

// enterTowerBattle ports BaseBattleProcessor.enter +
// BaseTowerBattleProcessor.canEnter/doEnterSetParam for the four tower battle
// types (2..5 -> tower types 1..4).
func (s *Service) enterTowerBattle(ctx context.Context, pid int64, req *pb.EnterBattleRequest) (*pb.EnterBattleResponse, error) {
	bt := req.GetBattleType()
	towerType := towerTypeOfBattle(bt)
	// Java BaseTowerBattleProcessor.parseParams returns the default instance on
	// protobuf parse errors (PbTowerBattleParam has no fields).
	var params pb.PbTowerBattleParam
	_ = proto.Unmarshal(req.GetBattleParams(), &params)
	// canEnter
	if s.getTowerContext(pid) != nil {
		return nil, bizerr.New(bizerr.TowerChallenging)
	}
	if !s.towerCheckOptionDate(towerType, time.Now()) {
		return nil, bizerr.New(bizerr.TowerNoChallenge)
	}
	// updateFormation (training camp max troop limit + tower element check)
	result, resultMain, err := s.updateFormation(ctx, pid, bt, req.GetMainHero(), req.GetPosList())
	if err != nil {
		return nil, err
	}
	// hasCurrContext always returns null in Java (BaseBattleProcessor); new context
	bc := s.newBattleContext(pid, bt, req.GetMapId())
	bc.mainHeroIdentity = resultMain
	heroes := make([]*store.Hero, len(result))
	for i, hp := range result {
		heroes[i] = hp.hero
	}
	s.setHeroes(bc, heroes, teamAtk)
	bc.clientParams = append([]byte(nil), req.GetBattleParams()...)
	// doEnterSetParam
	tower, err := s.getTowerEntity(ctx, pid)
	if err != nil {
		return nil, err
	}
	bc.stage = towerLayerOf(tower, towerType)
	bc.startTime = time.Now().UnixMilli()
	eventbus.Post(ctx, s.events, TowerChallengeTimesEvent{PlayerID: pid, TowerType: towerType})
	s.setTowerContext(pid, bc)

	resp := &pb.EnterBattleResponse{
		BattleType:   bt,
		MapId:        req.GetMapId(),
		MainHero:     bc.mainHeroIdentity,
		BattleParams: bc.clientParams,
		Type:         req.GetType(),
	}
	for _, sp := range bc.atkTeam.sortedSprites() {
		resp.Heroes = append(resp.Heroes, buildPbSprite(sp))
	}
	return resp, nil
}

// EnterZone ports BattleHandler.enterZone.
func (s *Service) EnterZone(ctx context.Context, pid int64, zoneID int32) (*pb.EnterZoneResponse, error) {
	bc := s.getCurrBattleContext(pid)
	if bc == nil {
		return nil, bizerr.New(bizerr.BattleContextMiss)
	}
	if err := s.battleHasThisZone(ctx, bc, zoneID); err != nil {
		return nil, err
	}
	if !s.enterZone(bc, zoneID) {
		return nil, bizerr.New(bizerr.BattleZoneNotInit, fmt.Sprint(zoneID))
	}
	return &pb.EnterZoneResponse{ZoneId: zoneID}, nil
}

// battleHasThisZone ports IBattleProcessor.hasThisZone: mainline is a no-op,
// goldenpig and villedefense accept only zone 1 (both use
// GOLDENPIG_ONLYONE_ZONE).
func (s *Service) battleHasThisZone(ctx context.Context, c *battleContext, zoneID int32) error {
	if c.battleType == BattleTypeArena {
		return s.arenaHasThisZone(ctx, c, zoneID)
	}
	if (c.battleType == BattleTypeGoldenPig || c.battleType == BattleTypeVillageDefense) && zoneID != 1 {
		return bizerr.New(bizerr.GoldenPigOnlyOneZone)
	}
	if isTowerBattleType(c.battleType) {
		if zoneID != 1 {
			return bizerr.New(bizerr.TowerOnlyOneZone)
		}
	}
	if c.battleType == BattleTypePurgatory {
		cfg := s.tables.Purgatory.Get(c.sceneID)
		if cfg == nil {
			return bizerr.New(bizerr.DesignNotFound)
		}
		zones := s.tables.SceneZone.ByScene(cfg.SceneID)
		if zoneID > int32(len(zones)) {
			return bizerr.New(bizerr.PurgatoryZoneOver)
		}
		if zoneID != c.currZoneID+1 {
			return bizerr.New(bizerr.PurgatoryZoneWrong)
		}
	}
	if c.battleType == BattleTypeDungeon {
		return s.dungeonHasThisZone(c, zoneID)
	}
	return nil
}

func (s *Service) enterZone(c *battleContext, zoneID int32) bool {
	if c.zoneMap[zoneID] == nil {
		return false
	}
	c.currZoneID = zoneID
	return true
}

// ZoneInfo ports BattleHandler.zoneInfo.
func (s *Service) ZoneInfo(ctx context.Context, pid int64, zoneID int32) (*pb.ZoneInfoResponse, error) {
	bc := s.getCurrBattleContext(pid)
	if bc == nil {
		return nil, bizerr.New(bizerr.BattleContextMiss)
	}
	if err := s.battleHasThisZone(ctx, bc, zoneID); err != nil {
		return nil, err
	}
	var zone *battleZone
	var err error
	switch bc.battleType {
	case BattleTypeTower, BattleTypeTowerOfStrength, BattleTypeTowerOfAgility, BattleTypeTowerOfWisdom:
		zone, err = s.getTowerZoneInfo(ctx, bc, zoneID)
	case BattleTypeGoldenPig:
		zone, err = s.getGoldenPigZoneInfo(ctx, bc, zoneID)
	case BattleTypePurgatory:
		zone, err = s.getPurgatoryZoneInfo(ctx, bc, zoneID)
	case BattleTypeVillageDefense:
		zone, err = s.getVillageZoneInfo(ctx, bc, zoneID)
	case BattleTypeDungeon:
		zone, err = s.getDungeonZoneInfo(ctx, bc, zoneID)
	case BattleTypeArena:
		zone, err = s.getArenaZoneInfo(ctx, bc, zoneID)
	default:
		zone, err = s.getZoneInfo(ctx, bc, zoneID)
	}
	if err != nil {
		return nil, err
	}
	return &pb.ZoneInfoResponse{Zone: buildPbZone(zone)}, nil
}

// getGoldenPigZoneInfo ports GoldenPigBattleProcessor.getZoneInfo.
func (s *Service) getGoldenPigZoneInfo(ctx context.Context, c *battleContext, zoneID int32) (*battleZone, error) {
	bt := s.tables.BattleType.Get(BattleTypeGoldenPig)
	if bt == nil {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	cfg := s.tables.SceneZone.Get(bt.DefaultScene, zoneID)
	if cfg == nil {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	mapData := s.tables.Maps.Get(cfg.MapData)
	c.startTime = time.Now().UnixMilli()
	return s.buildZone(ctx, c, zoneID, mapData)
}

// getPurgatoryZoneInfo ports PurgatoryBattleProcessor.getZoneInfo: the
// Purgatory(sceneID) row maps the battle scene id to a SceneZone scene id;
// startTime is intentionally left 0 like Java.
func (s *Service) getPurgatoryZoneInfo(ctx context.Context, c *battleContext, zoneID int32) (*battleZone, error) {
	cfg := s.tables.Purgatory.Get(c.sceneID)
	if cfg == nil {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	sz := s.tables.SceneZone.Get(cfg.SceneID, zoneID)
	if sz == nil {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	mapData := s.tables.Maps.Get(sz.MapData)
	return s.buildZone(ctx, c, zoneID, mapData)
}

// getTowerZoneInfo ports BaseTowerBattleProcessor.getZoneInfo: the battle
// type's defaultScene picks the SceneZone row for zoneId; unlike GoldenPig it
// does not touch startTime (set at enter).
func (s *Service) getTowerZoneInfo(ctx context.Context, c *battleContext, zoneID int32) (*battleZone, error) {
	bt := s.tables.BattleType.Get(c.battleType)
	if bt == nil {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	cfg := s.tables.SceneZone.Get(bt.DefaultScene, zoneID)
	if cfg == nil {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	mapData := s.tables.Maps.Get(cfg.MapData)
	return s.buildZone(ctx, c, zoneID, mapData)
}

// getVillageZoneInfo ports VillageDefenseBattleProcessor.getZoneInfo.
func (s *Service) getVillageZoneInfo(ctx context.Context, c *battleContext, zoneID int32) (*battleZone, error) {
	bt := s.tables.BattleType.Get(BattleTypeVillageDefense)
	if bt == nil {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	cfg := s.tables.SceneZone.Get(bt.DefaultScene, zoneID)
	if cfg == nil {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	mapData := s.tables.Maps.Get(cfg.MapData)
	return s.buildZone(ctx, c, zoneID, mapData)
}

// getZoneInfo ports MainlineBattleProcessor.getZoneInfo.
func (s *Service) getZoneInfo(ctx context.Context, c *battleContext, zoneID int32) (*battleZone, error) {
	cfg := s.tables.SceneZone.Get(c.sceneID, zoneID)
	if cfg == nil {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	if cfg.SafeZone == 0 || cfg.SafeZone == 1 {
		mp, err := s.loadMainlinePlayer(ctx, c.playerID)
		if err != nil {
			return nil, err
		}
		mp.row.ReviveNum = int32(s.tables.BattleConst.Int("mainline_revive_num"))
		if err := s.mainlinePlayers.Update(ctx, mp.row); err != nil {
			return nil, err
		}
		s.reviveAllHero(c)
	}
	mapData := s.tables.Maps.Get(cfg.MapData)
	ms, err := s.getMainlineSceneOrThrow(ctx, c.playerID, c.sceneID)
	if err != nil {
		return nil, err
	}
	zone, err := s.buildZone(ctx, c, zoneID, mapData)
	if err != nil {
		return nil, err
	}
	killed := parseInt32List(ms.KillMonstersJSON)
	keep := zone.Sprites[:0]
	for _, sp := range zone.Sprites {
		if contains32(killed, sp.ConfigID) {
			s.burySprite(c, sp)
			continue
		}
		keep = append(keep, sp)
	}
	zone.Sprites = keep
	return zone, nil
}

// SwitchBattleHero ports BattleHandler.switchHero.
func (s *Service) SwitchBattleHero(ctx context.Context, pid int64, req *pb.SwitchBattleHeroRequest) (*pb.SwitchBattleHeroResponse, error) {
	bc := s.getCurrBattleContext(pid)
	if bc == nil {
		return nil, bizerr.New(bizerr.BattleContextMiss)
	}
	if bc.battleType == BattleTypeGoldenPig || bc.battleType == BattleTypePurgatory ||
		bc.battleType == BattleTypeVillageDefense || bc.battleType == BattleTypeDungeon ||
		bc.battleType == BattleTypeArena || isTowerBattleType(bc.battleType) {
		// GoldenPig/Purgatory/VillageDefense/Dungeon/Arena/Tower inherit BaseBattleProcessor.switchHeroes
		return nil, bizerr.New(bizerr.BattleCantSwitchHero, fmt.Sprint(bc.battleType))
	}
	mainHero, err := s.switchHeroes(ctx, bc, req.GetMainHero(), req.GetPosList())
	if err != nil {
		return nil, err
	}
	resp := &pb.SwitchBattleHeroResponse{MainHero: mainHero}
	for _, sp := range bc.atkTeam.sortedSprites() {
		resp.Heroes = append(resp.Heroes, buildPbSprite(sp))
	}
	return resp, nil
}

// switchHeroes ports MainlineBattleProcessor.switchHeroes.
func (s *Service) switchHeroes(ctx context.Context, c *battleContext, mainHero int32, posList []*pb.PbFormationPos) (int32, error) {
	result, resultMain, err := s.updateFormation(ctx, c.playerID, c.battleType, mainHero, posList)
	if err != nil {
		return 0, err
	}
	heroes := make([]*store.Hero, len(result))
	for i, hp := range result {
		heroes[i] = hp.hero
	}
	s.setHeroes(c, heroes, teamAtk)
	return resultMain, nil
}

// BattleRevive ports BattleHandler.revive.
func (s *Service) BattleRevive(ctx context.Context, pid int64) (*pb.BattleReviveResponse, error) {
	bc := s.getCurrBattleContext(pid)
	if bc == nil {
		return nil, bizerr.New(bizerr.BattleContextMiss)
	}
	// doTeamRevive
	if bc.battleType == BattleTypeGoldenPig {
		return nil, bizerr.New(bizerr.GoldenPigNoRevive)
	}
	if bc.battleType == BattleTypePurgatory || bc.battleType == BattleTypeVillageDefense ||
		bc.battleType == BattleTypeDungeon || bc.battleType == BattleTypeArena || isTowerBattleType(bc.battleType) {
		// Purgatory/VillageDefense/Dungeon/Arena/Tower inherit BaseBattleProcessor.doTeamRevive
		return nil, bizerr.New(bizerr.BattleCantReviveTeam, fmt.Sprint(bc.battleType))
	}
	if _, err := s.ThingCost(ctx, pid, s.tables.BattleConst.Items("mainline_revive_cost"), NoticeSilent); err != nil {
		return nil, err
	}
	mp, err := s.loadMainlinePlayer(ctx, pid)
	if err != nil {
		return nil, err
	}
	mp.row.ReviveNum--
	if err := s.mainlinePlayers.Update(ctx, mp.row); err != nil {
		return nil, err
	}
	s.reviveAllHero(bc)
	resp := &pb.BattleReviveResponse{}
	for _, sp := range bc.atkTeam.sortedSprites() {
		resp.Heroes = append(resp.Heroes, buildPbSprite(sp))
	}
	return resp, nil
}

// BattleGiveUp ports BattleHandler.giveUp (mainline refuses to give up).
func (s *Service) BattleGiveUp(ctx context.Context, pid int64) (*pb.BattleGiveUpResponse, error) {
	bc := s.getCurrBattleContext(pid)
	if bc == nil {
		return nil, bizerr.New(bizerr.BattleContextMiss)
	}
	if bc.battleType == BattleTypeGoldenPig {
		s.removeGoldenPigContext(pid)
		s.returnToMainlineScene(pid)
		return &pb.BattleGiveUpResponse{}, nil
	}
	if bc.battleType == BattleTypePurgatory {
		s.removePurgatoryContext(pid)
		s.returnToMainlineScene(pid)
		return &pb.BattleGiveUpResponse{}, nil
	}
	if bc.battleType == BattleTypeVillageDefense {
		s.removeVillageContext(pid)
		s.returnToMainlineScene(pid)
		return &pb.BattleGiveUpResponse{}, nil
	}
	if bc.battleType == BattleTypeDungeon {
		s.removeDungeonContext(pid)
		s.returnToMainlineScene(pid)
		return &pb.BattleGiveUpResponse{}, nil
	}
	if isTowerBattleType(bc.battleType) {
		s.removeTowerContext(pid)
		s.returnToMainlineScene(pid)
		return &pb.BattleGiveUpResponse{}, nil
	}
	if bc.battleType == BattleTypeArena {
		s.removeArenaBattleContext(pid)
		s.returnToMainlineScene(pid)
		return &pb.BattleGiveUpResponse{}, nil
	}
	return nil, bizerr.New(bizerr.MainlineNoGiveUp)
}

// BattleKillSprite ports BattleHandler.killSprite.
func (s *Service) BattleKillSprite(ctx context.Context, pid int64, req *pb.BattleKillSpriteRequest) (*pb.BattleKillSpriteResponse, error) {
	bc := s.getCurrBattleContext(pid)
	if bc == nil {
		return nil, bizerr.New(bizerr.BattleContextMiss)
	}
	var sprites []*pb.PbKillSprite
	var err error
	if bc.battleType == BattleTypeGoldenPig {
		sprites = s.goldenPigOnKillSprite(bc, req.GetSpriteIds())
	} else if bc.battleType == BattleTypePurgatory {
		sprites, err = s.purgatoryOnKillSprite(ctx, bc, req.GetSpriteIds())
		if err != nil {
			return nil, err
		}
	} else if bc.battleType == BattleTypeVillageDefense {
		sprites = s.villageOnKillSprite(bc, req.GetSpriteIds())
	} else if bc.battleType == BattleTypeDungeon {
		sprites, err = s.dungeonOnKillSprite(ctx, bc, req.GetSpriteIds())
		if err != nil {
			return nil, err
		}
	} else if isTowerBattleType(bc.battleType) {
		sprites = s.towerOnKillSprite(bc, req.GetSpriteIds())
	} else if bc.battleType == BattleTypeArena {
		sprites = s.arenaOnKillSprite(bc, req.GetSpriteIds())
	} else {
		sprites, err = s.onKillSprite(ctx, bc, req.GetSpriteIds())
		if err != nil {
			return nil, err
		}
	}
	endData, err := s.checkBattleEnd(ctx, bc)
	if err != nil {
		return nil, err
	}
	return &pb.BattleKillSpriteResponse{
		Sprites:  sprites,
		SerialId: req.GetSerialId(),
		EndData:  endData,
	}, nil
}

// BattleSettle ports BattleHandler.settle.
func (s *Service) BattleSettle(ctx context.Context, pid int64) (*pb.BattleSettleResponse, error) {
	bc := s.getCurrBattleContext(pid)
	if bc == nil {
		return nil, bizerr.New(bizerr.BattleContextMiss)
	}
	endData, err := s.checkBattleEnd(ctx, bc)
	if err != nil {
		return nil, err
	}
	return &pb.BattleSettleResponse{EndData: endData}, nil
}

// BattleRebornSprite ports BattleHandler.rebornSprite (BaseBattleProcessor).
func (s *Service) BattleRebornSprite(ctx context.Context, pid int64, req *pb.BattleRebornSpriteRequest) (*pb.BattleRebornSpriteResponse, error) {
	bc := s.getCurrBattleContext(pid)
	if bc == nil {
		return nil, bizerr.New(bizerr.BattleContextMiss)
	}
	resp := &pb.BattleRebornSpriteResponse{}
	for _, id := range req.GetSpriteIds() {
		sp := bc.allSprites[id]
		if sp == nil {
			continue
		}
		sp.Alive = true
		sp.RebornTime = 0
		resp.Sprites = append(resp.Sprites, buildPbSprite(sp))
	}
	return resp, nil
}

// BattleSyncKillMonster ports BattleHandler.syncKillMonster (no-op).
func (s *Service) BattleSyncKillMonster(ctx context.Context, pid int64, req *pb.BattleSyncKillMonsterRequest) (*pb.BattleSyncKillMonsterResponse, error) {
	return &pb.BattleSyncKillMonsterResponse{}, nil
}

// ---------- MainlineBattleProcessor ----------

// onKillSprite ports MainlineBattleProcessor.onKillSprite.
func (s *Service) onKillSprite(ctx context.Context, c *battleContext, spriteIDs []int32) ([]*pb.PbKillSprite, error) {
	mp, err := s.loadMainlinePlayer(ctx, c.playerID)
	if err != nil {
		return nil, err
	}
	sceneCfg := s.tables.MainlineScene.Get(c.sceneID)
	now := time.Now().UnixMilli()
	var killSprites []*pb.PbKillSprite
	var allRewards []design.Item
	hasDropTreasureBox := false
	monsterMap := map[int32]int64{}
	needUpdate := false
	var player *store.Player
	for _, sid := range spriteIDs {
		sp := c.allSprites[sid]
		if sp == nil {
			continue
		}
		if sp.Side == teamAtk {
			sp.Alive = false
			sp.RebornTime = now + s.tables.BattleConst.Int("mainline_revive_time")*1000
			killSprites = append(killSprites, &pb.PbKillSprite{Id: sp.ID, RebornTime: sp.RebornTime})
			continue
		}
		if sp.RebornTime > now || sp.RebornTime < 0 {
			continue // 还没复活
		}
		monsterMap[sp.Identity]++
		needUpdate = true
		if player == nil {
			if player, err = s.players.GetByID(ctx, c.playerID); err != nil {
				return nil, err
			}
		}
		pbSprite, err := s.killMainlineSprite(ctx, c, sp, player, mp, now, &allRewards, hasDropTreasureBox)
		if err != nil {
			return nil, err
		}
		if pbSprite.GetHasBox() {
			hasDropTreasureBox = true
		}
		killSprites = append(killSprites, pbSprite)
		if sceneCfg != nil && sp.ConfigID == sceneCfg.BossID && sceneCfg.NextScene > 0 {
			ms, err := s.getMainlineSceneOrThrow(ctx, c.playerID, sceneCfg.ID)
			if err != nil {
				return nil, err
			}
			if !ms.OpenNext {
				ms.OpenNext = true
				if err := s.mainlineScenes.Update(ctx, ms); err != nil {
					return nil, err
				}
				newScene, err := s.newMainlineScene(ctx, c.playerID, sceneCfg.NextScene)
				if err != nil {
					return nil, err
				}
				s.pushToPlayer(c.playerID, &pb.MainlineOpenNextMessage{
					CurrSceneId:  ms.Identity,
					CurrOpenNext: ms.OpenNext,
					NewScene:     buildPbMainlineScene(newScene),
				})
			}
		}
	}
	if len(monsterMap) > 0 {
		if len(allRewards) > 0 {
			if mp.row.Camping {
				addCampProduces(mp, allRewards)
			}
			for _, r := range allRewards {
				if r.Num <= 0 {
					slog.Error("mainline kill reward has zero value", "playerID", c.playerID, "rewards", allRewards)
					break
				}
			}
			if _, err := s.ThingAddCause(ctx, c.playerID, allRewards, NoticeSilent, GameCauseMainlineDrop, ""); err != nil {
				return nil, err
			}
			// ThingAdd 可能经 home storer 触发了 HAVE_* 任务事件（独立读取并保存了 mainline_player），
			// 这里同步最新任务字段，避免下面的保存覆盖。
			s.reloadTaskFields(ctx, mp)
		}
		// KillMonsterEvent
		mids := make([]int32, 0, len(monsterMap))
		for id := range monsterMap {
			mids = append(mids, id)
		}
		sort.Slice(mids, func(i, j int) bool { return mids[i] < mids[j] })
		var changes []taskChange
		for _, id := range mids {
			cnt := monsterMap[id]
			changes = append(changes,
				taskChangeOf(TaskKillMonster, []int32{id}, cnt),
				taskChangeOf(TaskKillTypeMonster, []int32{id}, cnt))
		}
		for _, r := range allRewards {
			changes = append(changes,
				taskChangeOf(TaskHomeCollectionRes, []int32{r.Item}, r.Num),
				taskChangeOf(TaskHomeCollectionNum, []int32{r.Item}, r.Num))
		}
		s.emitTaskChangesOnPlayer(ctx, c.playerID, mp, changes)
	}
	if needUpdate {
		saveTaskFields(mp)
		if err := s.mainlinePlayers.Update(ctx, mp.row); err != nil {
			return nil, err
		}
	}
	return killSprites, nil
}

// treasureBox mirrors module.mainline.struct.TreasureBox (camelCase JSON).
type treasureBox struct {
	BoxType       int32 `json:"boxType"`
	DisappearTime int64 `json:"disappearTime"`
	BoxArg        int32 `json:"boxArg"`
}

func jsonUnmarshalString(raw string, v any) error {
	return json.Unmarshal([]byte(raw), v)
}

func parseTreasureBox(raw string) treasureBox {
	var b treasureBox
	if raw != "" {
		_ = jsonUnmarshalString(raw, &b)
	}
	return b
}

// campProduce mirrors module.mainline.struct.CampProduce.
type campProduce struct {
	Item int32 `json:"item"`
	Num  int64 `json:"num"`
}

// addCampProduces ports MainlinePlayer.addCampProduces.
func addCampProduces(mp *mainlinePlayerData, rewards []design.Item) {
	produces := parseCampProduces(mp.row.CampProducesJSON)
	for _, r := range rewards {
		p := produces[r.Item]
		if p == nil {
			p = &campProduce{Item: r.Item}
			produces[r.Item] = p
		}
		p.Num += r.Num
	}
	mp.row.CampProducesJSON = encodeJSON(produces, "{}")
}

func parseCampProduces(raw string) map[int32]*campProduce {
	out := map[int32]*campProduce{}
	if raw == "" {
		return out
	}
	if err := jsonUnmarshalString(raw, &out); err != nil {
		return map[int32]*campProduce{}
	}
	for k, v := range out {
		if v == nil {
			delete(out, k)
		}
	}
	return out
}

// dropTreasureBox ports MainlineBattleProcessor.dropTreasureBox.
func (s *Service) dropTreasureBox(player *store.Player, mp *mainlinePlayerData, monsterCfg *design.MonsterRow) *treasureBox {
	if mp.row.TreasureNum >= int32(s.tables.BattleConst.Int("mainline_box_max_num")) {
		return nil
	}
	var plevel int32
	if player != nil {
		plevel = player.Level
	}
	if plevel-monsterCfg.Level >= int32(s.tables.BattleConst.Int("boss_drop_level_limit")) {
		return nil
	}
	if s.tables.MainlineTreasureBox.GetBossBox(monsterCfg.ID) == nil {
		return nil
	}
	box := treasureBox{
		BoxType:       1,
		DisappearTime: time.Now().UnixMilli() + s.tables.BattleConst.Int("mainline_box_time")*1000,
		BoxArg:        monsterCfg.ID,
	}
	mp.row.BossTreasureJSON = encodeJSON(box, `{"boxType":0,"disappearTime":0,"boxArg":0}`)
	return &box
}

// killMainlineSprite ports MainlineBattleProcessor.killSprite.
func (s *Service) killMainlineSprite(ctx context.Context, c *battleContext, sp *battleSprite, player *store.Player, mp *mainlinePlayerData, now int64, outRewards *[]design.Item, hasDropTreasureBox bool) (*pb.PbKillSprite, error) {
	monsterCfg := s.tables.Monster.Get(sp.Identity)
	if monsterCfg == nil {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	sp.Alive = false
	if monsterCfg.RefreshTime > 0 {
		sp.RebornTime = now + int64(monsterCfg.RefreshTime)*1000
	} else {
		sp.RebornTime = -1
		ms, err := s.getMainlineSceneOrThrow(ctx, c.playerID, c.sceneID)
		if err != nil {
			return nil, err
		}
		kills := parseInt32List(ms.KillMonstersJSON)
		if !contains32(kills, monsterCfg.ID) {
			kills = append(kills, monsterCfg.ID)
		}
		ms.KillMonstersJSON = encodeJSON(kills, "[]")
		if err := s.mainlineScenes.Update(ctx, ms); err != nil {
			return nil, err
		}
	}
	out := &pb.PbKillSprite{Id: sp.ID}
	if monsterCfg.Type == 3 {
		if !hasDropTreasureBox {
			if box := s.dropTreasureBox(player, mp, monsterCfg); box != nil {
				out.HasBox = true
			}
		}
		if mp.row.HangBossID == 0 {
			mp.row.HangBossID = monsterCfg.ID
		} else {
			curr := s.tables.Monster.Get(mp.row.HangBossID)
			if curr == nil || monsterCfg.Level > curr.Level {
				mp.row.HangBossID = monsterCfg.ID
			}
		}
	}
	mp.row.KillNum++
	var rewardList []design.Item
	expRate := s.tables.ExpLimit.ExpRate(mp.row.KillNum)
	if len(monsterCfg.Produce) > 0 {
		base := monsterCfg.Produce[0]
		rewardThing := design.Item{Item: base.Item, Num: multiplyRewardFloat(base.Num, expRate)}
		campingAdvRate := float32(1.0)
		if mp.row.Camping && mp.row.CampAdvEndTime > now {
			campingAdvRate = float32(s.tables.BattleConst.Int("camp_adv_exp_buff")) / 10000.0
		}
		if rewardThing.Num > 0 {
			if campingAdvRate > 1 {
				rewardThing.Num = multiplyRewardFloat(rewardThing.Num, campingAdvRate)
			}
			rewardList = append(rewardList, rewardThing)
		}
	}
	if len(monsterCfg.RandomProduce) > 0 {
		rewardList = append(rewardList, s.randomRewards(monsterCfg.RandomProduce)...)
	}
	for _, r := range rewardList {
		out.Drops = append(out.Drops, &pb.PbItem{Item: r.Item, Num: r.Num})
	}
	out.RebornTime = sp.RebornTime
	*outRewards = append(*outRewards, rewardList...)
	return out, nil
}

// checkBattleEnd ports checkBattleEnd for the current battle processor.
func (s *Service) checkBattleEnd(ctx context.Context, c *battleContext) (*pb.PbBattleEndData, error) {
	if c.battleType == BattleTypeGoldenPig {
		return s.checkGoldenPigBattleEnd(ctx, c)
	}
	if c.battleType == BattleTypePurgatory {
		return s.checkPurgatoryBattleEnd(ctx, c)
	}
	if c.battleType == BattleTypeVillageDefense {
		return s.checkVillageBattleEnd(ctx, c)
	}
	if c.battleType == BattleTypeDungeon {
		return s.checkDungeonBattleEnd(ctx, c)
	}
	if isTowerBattleType(c.battleType) {
		return s.checkTowerBattleEnd(ctx, c)
	}
	if c.battleType == BattleTypeArena {
		return s.checkArenaBattleEnd(ctx, c)
	}
	if !s.isAtkTeamAllDead(c) {
		return &pb.PbBattleEndData{Status: pb.PbBattleEndStatus_BATTLING}, nil
	}
	mp, err := s.loadMainlinePlayer(ctx, c.playerID)
	if err != nil {
		return nil, err
	}
	if mp.row.Camping {
		return &pb.PbBattleEndData{Status: pb.PbBattleEndStatus_ATK_ALL_DEAD_CAMPING}, nil
	}
	mp.row.AllDeadNum++
	if err := s.mainlinePlayers.Update(ctx, mp.row); err != nil {
		return nil, err
	}
	if mp.row.ReviveNum <= 0 {
		return &pb.PbBattleEndData{Status: pb.PbBattleEndStatus_FAIL}, nil
	}
	data, _ := proto.Marshal(&pb.PbMainlineBattleResult{ReviveNum: mp.row.ReviveNum})
	return &pb.PbBattleEndData{Status: pb.PbBattleEndStatus_WAIT_REVIVE, Data: data}, nil
}

// tryAutoIntoFormations ports FormationService.tryAutoIntoFormations: after an
// NPC reward grants a hero, put it on the battle formation and push
// SwitchBattleHeroResponse(300101).
func (s *Service) tryAutoIntoFormations(ctx context.Context, c *battleContext, heroIdentity int32) {
	f, err := s.getFormationEntity(ctx, c.playerID, c.battleType)
	if err != nil {
		slog.Error("tryAutoIntoFormations: load formation failed", "playerID", c.playerID, "err", err)
		return
	}
	pos := parseFormationPositions(f.PositionsJSON)
	if _, ok := pos[heroIdentity]; ok {
		return
	}
	if int32(len(pos)) >= s.formationLimitForBattle(ctx, c.playerID, c.battleType) {
		return
	}
	// BaseTowerBattleProcessor.canAutoIntoFormation element check
	if allow := towerAllowElementForBattle(c.battleType); allow != 0 {
		ht := s.tables.HeroType.Get(heroIdentity)
		if ht == nil || ht.Element != allow {
			return
		}
	}
	if isTowerBattleType(c.battleType) || c.battleType == BattleTypeArena {
		// Java processor.switchHeroes throws BATTLE_CANT_SWITCH_HERO for tower
		// and arena battles; tryAutoIntoFormations catches and logs the failure.
		slog.Error("尝试自动上阵失败", "playerID", c.playerID, "hero", heroIdentity, "battleType", c.battleType)
		return
	}
	ids := make([]int32, 0, len(pos))
	for id := range pos {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	posList := make([]*pb.PbFormationPos, 0, len(pos)+1)
	maxIndex := int32(0)
	for _, id := range ids {
		hp := pos[id]
		posList = append(posList, &pb.PbFormationPos{Identity: hp.Identity, Pos: hp.Pos})
		if hp.Pos > maxIndex {
			maxIndex = hp.Pos
		}
	}
	posList = append(posList, &pb.PbFormationPos{Identity: heroIdentity, Pos: maxIndex + 1})
	mainHero, err := s.switchHeroes(ctx, c, f.MainHeroIdentity, posList)
	if err != nil {
		slog.Error("tryAutoIntoFormations: switch heroes failed", "playerID", c.playerID, "err", err)
		return
	}
	resp := &pb.SwitchBattleHeroResponse{MainHero: mainHero}
	for _, sp := range c.atkTeam.sortedSprites() {
		resp.Heroes = append(resp.Heroes, buildPbSprite(sp))
	}
	s.pushToPlayer(c.playerID, resp)
}

func contains32(list []int32, v int32) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}
