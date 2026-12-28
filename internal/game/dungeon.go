package game

import (
	"context"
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

// getDungeonEntity ports DungeonService.getEntity (PlayerOneToOneResetableService):
// create the row when missing (normal_dungeons=[], daily_time=now), then run the
// daily reset (daily_time advances to nextDayOTime; doDailyReset is empty).
func (s *Service) getDungeonEntity(ctx context.Context, pid int64) (*store.Dungeon, error) {
	row, err := s.dungeons.Get(ctx, pid)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	if row == nil {
		row = &store.Dungeon{Pid: pid, NormalDungeonsJSON: "[]", DailyTime: now}
		if err := s.dungeons.Insert(ctx, row); err != nil {
			if !store.IsDuplicateKey(err) {
				return nil, err
			}
			if row, err = s.dungeons.Get(ctx, pid); err != nil {
				return nil, err
			}
			if row == nil {
				row = &store.Dungeon{Pid: pid, NormalDungeonsJSON: "[]", DailyTime: now}
			}
		}
	}
	// Java checks now.isAfter(dailyTime) with a second LocalDateTime.now(), so
	// a freshly created row is immediately advanced to nextDayOTime as well.
	resetNow := time.Now()
	if resetNow.After(row.DailyTime) {
		row.DailyTime = nextDayOTime(resetNow)
		if err := s.dungeons.Update(ctx, row); err != nil {
			return nil, err
		}
	}
	return row, nil
}

func parseNormalDungeons(raw string) []int32 {
	ids := parseInt32List(jsonOr(raw, "[]"))
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids
}

// PushDungeon ports DungeonHandler.pushInfo (DETAIL): DungeonInfoResponse(2200001).
func (s *Service) PushDungeon(ctx context.Context, pid int64) (proto.Message, error) {
	d, err := s.getDungeonEntity(ctx, pid)
	if err != nil {
		return nil, err
	}
	return &pb.DungeonInfoResponse{NormalDungeons: parseNormalDungeons(d.NormalDungeonsJSON)}, nil
}

// ---------- DungeonBattleProcessor ----------

// getDungeonContext / setDungeonContext / removeDungeonContext mirror
// DungeonBattleProcessor.playerToContextMap.
func (s *Service) getDungeonContext(pid int64) *battleContext {
	s.battleMu.Lock()
	defer s.battleMu.Unlock()
	return s.dungeonCtx[pid]
}

func (s *Service) setDungeonContext(pid int64, bc *battleContext) {
	s.battleMu.Lock()
	defer s.battleMu.Unlock()
	s.dungeonCtx[pid] = bc
	s.currBattle[pid] = bc
}

func (s *Service) removeDungeonContext(pid int64) {
	s.battleMu.Lock()
	defer s.battleMu.Unlock()
	delete(s.dungeonCtx, pid)
}

// onDungeonLogout ports BaseBattleProcessor.listen(PlayerLogoutEvent) for
// BattleType.DUNGEON (cleanOnLogout=true).
func (s *Service) onDungeonLogout(pid int64) {
	s.battleMu.Lock()
	defer s.battleMu.Unlock()
	delete(s.dungeonCtx, pid)
	if cur := s.currBattle[pid]; cur != nil && cur.battleType == BattleTypeDungeon {
		delete(s.currBattle, pid)
	}
}

// dungeonHasThisZone ports DungeonBattleProcessor.hasThisZone.
func (s *Service) dungeonHasThisZone(c *battleContext, zoneID int32) error {
	cfg := s.tables.Dungeon.Get(c.sceneID)
	if cfg == nil {
		return bizerr.New(bizerr.DesignNotFound)
	}
	zones := s.tables.SceneZone.ByScene(cfg.SceneID)
	if zoneID > int32(len(zones)) {
		return bizerr.New(bizerr.DungeonZoneOver)
	}
	if zoneID != c.currZoneID+1 {
		return bizerr.New(bizerr.DungeonZoneWrong)
	}
	if zoneID > 1 {
		pre := c.zoneMap[zoneID-1]
		if pre == nil {
			// Java dereferences preZone without a null check (NPE).
			return bizerr.New(bizerr.RequestFailed)
		}
		allDead := true
		for _, sp := range pre.Sprites {
			if sp.Alive {
				allDead = false
				break
			}
		}
		if !allDead {
			return bizerr.New(bizerr.DungeonZoneNotClear)
		}
	}
	return nil
}

// spawnAidHero ports BattleContext.spawnAidHero: a HERO sprite created from a
// monster config (identity/level/configId, element 0, panelAttr = monster
// attribute without monster_init_attr).
func (s *Service) spawnAidHero(c *battleContext, mc *design.MonsterRow, side int32) *battleSprite {
	panel := battleAttrFromKeyvs(mc.Attribute)
	return &battleSprite{
		ID:         c.nextID(),
		SpriteType: spriteHero,
		Identity:   mc.Identity,
		Level:      mc.Level,
		Side:       side,
		ConfigID:   mc.ID,
		Alive:      true,
		HP:         panel.MaxHp,
		Attr:       cloneBattleAttr(panel),
		panelMaxHp: panel.MaxHp,
	}
}

// buildAidHero ports DungeonBattleProcessor.buildAidHero.
func (s *Service) buildAidHero(ctx context.Context, c *battleContext, monsterID int32) (*battleSprite, error) {
	mc := s.tables.Monster.Get(monsterID)
	if mc == nil {
		slog.Error("未找到怪物配置", "monsterId", monsterID)
		return nil, nil
	}
	own, err := s.getHeroEntity(ctx, c.playerID, mc.Identity)
	if err != nil {
		return nil, err
	}
	if own != nil {
		// 已经拥有该英雄，则不进行增援
		return nil, nil
	}
	return s.spawnAidHero(c, mc, teamAtk), nil
}

// removeAidSprite ports BattleContext.removeAidSprite (including the Java quirk
// that the sprite stays in allSprites/allSpriteMap; ATK sprites are buried into
// the dead list, other sides get addSprite).
func (s *Service) removeAidSprite(c *battleContext, sp *battleSprite) {
	if sp.Side == teamAtk {
		c.atkTeam.burySprite(sp)
	} else {
		c.defTeam.addSprite(sp)
	}
}

// getDungeonZoneInfo ports DungeonBattleProcessor.getZoneInfo (including aid
// hero selection/replacement).
func (s *Service) getDungeonZoneInfo(ctx context.Context, c *battleContext, zoneID int32) (*battleZone, error) {
	cfg := s.tables.Dungeon.Get(c.sceneID)
	if cfg == nil {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	sz := s.tables.SceneZone.Get(cfg.SceneID, zoneID)
	if sz == nil {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	mapData := s.tables.Maps.Get(sz.MapData)
	zone, err := s.buildZone(ctx, c, zoneID, mapData)
	if err != nil {
		return nil, err
	}
	var preAid *battleSprite
	if zoneID > 1 {
		if pre := c.zoneMap[zoneID-1]; pre != nil {
			preAid = pre.AidSprite
		}
	}
	if zoneID <= int32(len(cfg.Aid)) {
		monsterID := cfg.Aid[zoneID-1]
		if preAid != nil && preAid.ConfigID == monsterID {
			zone.AidSprite = preAid
		} else {
			aidHero, err := s.buildAidHero(ctx, c, monsterID)
			if err != nil {
				return nil, err
			}
			if aidHero != nil {
				zone.AidSprite = aidHero
				c.allSprites[aidHero.ID] = aidHero
				c.atkTeam.addSprite(aidHero)
				if preAid != nil {
					zone.RemoveSpriteID = preAid.ID
					s.removeAidSprite(c, preAid)
				}
			}
		}
	} else if preAid != nil {
		zone.AidSprite = preAid
	}
	return zone, nil
}

// dungeonRefreshMonster ports DungeonBattleProcessor.refreshMonster.
func (s *Service) dungeonRefreshMonster(ctx context.Context, c *battleContext, zoneID int32, mp design.MapSpawnPoint) ([]*battleSprite, error) {
	dm := s.tables.DungeonMonster.FindInSceneIdZoneIdRefreshIdIndex(c.sceneID, zoneID, mp.ID)
	if dm == nil {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	var out []*battleSprite
	for i := int32(0); i < dm.Num; i++ {
		mc := s.tables.Monster.Get(dm.MonsterID)
		if mc == nil {
			slog.Error("未找到怪物", "refreshId", mp.ID)
			continue
		}
		out = append(out, s.spawnMonster(c, mc, teamDef, dm.RefreshType, int32(mp.X), int32(mp.Y)))
	}
	return out, nil
}

// dungeonOnKillSprite ports DungeonBattleProcessor.onKillSprite.
func (s *Service) dungeonOnKillSprite(ctx context.Context, c *battleContext, spriteIDs []int32) ([]*pb.PbKillSprite, error) {
	cfg := s.tables.Dungeon.Get(c.sceneID)
	if cfg == nil {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	dungeon, err := s.getDungeonEntity(ctx, c.playerID)
	if err != nil {
		return nil, err
	}
	firstEnter := !contains32(parseNormalDungeons(dungeon.NormalDungeonsJSON), cfg.ID)
	var result []*pb.PbKillSprite
	for _, spriteID := range spriteIDs {
		sp := c.allSprites[spriteID]
		if sp == nil {
			continue
		}
		sp.Alive = false
		builder := &pb.PbKillSprite{Id: sp.ID, RebornTime: -1}
		if sp.Side == teamDef {
			mc := s.tables.Monster.Get(sp.Identity)
			if mc == nil {
				return nil, bizerr.New(bizerr.DesignNotFound)
			}
			var rewards []design.Item
			if cfg.Type == 2 {
				// 主线副本
				if len(mc.RandomProduce) > 0 {
					rewards = s.randomRewards(mc.RandomProduce)
				}
			} else {
				// 地下城副本
				var groups []int32
				if mc.Type == 3 {
					if firstEnter {
						groups = cfg.FirstBossDrop
					} else {
						groups = cfg.BossDrop
					}
				} else {
					if firstEnter {
						groups = cfg.FirstDrop
					} else {
						groups = cfg.Drop
					}
				}
				rewards = s.randomRewards(groups)
			}
			if len(mc.Produce) > 0 && mc.Produce[0].Item > 0 {
				rewards = append(rewards, mc.Produce[0])
			}
			if cfg.Type != 2 {
				double, err := s.privilegeNormalIsDungeonDropDouble(ctx, c.playerID)
				if err != nil {
					return nil, err
				}
				if double {
					mult := float32(s.tables.BattleConst.Float("privilege_normal_dungeon_drop"))
					for i := range rewards {
						rewards[i].Num = multiplyRewardFloat(rewards[i].Num, mult)
					}
				}
			}
			for _, reward := range rewards {
				builder.Drops = append(builder.Drops, &pb.PbItem{Item: reward.Item, Num: reward.Num})
				c.addDrop(reward.Item, reward.Num)
			}
			builder.Book = s.dropSkillBook()
		}
		result = append(result, builder)
	}
	return result, nil
}

// dungeonDropItems converts the context's accumulated BattleDrop map into
// reward things ordered by item id.
func (s *Service) dungeonDropItems(c *battleContext) []design.Item {
	keys := make([]int32, 0, len(c.drops))
	for item := range c.drops {
		keys = append(keys, item)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i] < keys[j] })
	items := make([]design.Item, 0, len(keys))
	for _, item := range keys {
		items = append(items, design.Item{Item: item, Num: c.drops[item]})
	}
	return items
}

// settleMainlineDungeon ports DungeonBattleProcessor.settleMainlineDungeon.
func (s *Service) settleMainlineDungeon(ctx context.Context, c *battleContext, cfg *design.DungeonRow) (*thingReceipt, error) {
	scene, err := s.getMainlineSceneOrThrow(ctx, c.playerID, cfg.MainlineID)
	if err != nil {
		return nil, err
	}
	ids := parseInt32List(jsonOr(scene.DungeonsJSON, "[]"))
	if contains32(ids, cfg.ID) {
		return nil, nil
	}
	ids = append(ids, cfg.ID)
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	scene.DungeonsJSON = encodeJSON(ids, "[]")
	if err := s.mainlineScenes.Update(ctx, scene); err != nil {
		return nil, err
	}
	receipt, err := s.ThingAddCause(ctx, c.playerID, s.dungeonDropItems(c), NoticeSilent, GameCauseDungeonPass, "")
	if err != nil {
		return nil, err
	}
	return receipt, nil
}

// settleNormalDungeon ports DungeonBattleProcessor.settleNormalDungeon.
func (s *Service) settleNormalDungeon(ctx context.Context, c *battleContext, cfg *design.DungeonRow) (*thingReceipt, error) {
	hasCost := len(cfg.EnterCost) > 0 && cfg.EnterCost[0].Num != 0
	if hasCost {
		enough, err := s.ThingEnough(ctx, c.playerID, cfg.EnterCost)
		if err != nil {
			return nil, err
		}
		if !enough {
			return nil, nil
		}
		if _, err := s.ThingCostCause(ctx, c.playerID, cfg.EnterCost, NoticeSilent, GameCauseDungeonPass, ""); err != nil {
			return nil, err
		}
	}
	dungeon, err := s.getDungeonEntity(ctx, c.playerID)
	if err != nil {
		return nil, err
	}
	ids := parseInt32List(jsonOr(dungeon.NormalDungeonsJSON, "[]"))
	if !contains32(ids, cfg.ID) {
		ids = append(ids, cfg.ID)
		sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
		dungeon.NormalDungeonsJSON = encodeJSON(ids, "[]")
		if err := s.dungeons.Update(ctx, dungeon); err != nil {
			return nil, err
		}
	}
	receipt, err := s.ThingAddCause(ctx, c.playerID, s.dungeonDropItems(c), NoticeNormal, GameCauseDungeonPass, "")
	if err != nil {
		return nil, err
	}
	return receipt, nil
}

// checkDungeonBattleEnd ports DungeonBattleProcessor.checkBattleEnd.
func (s *Service) checkDungeonBattleEnd(ctx context.Context, c *battleContext) (*pb.PbBattleEndData, error) {
	cfg := s.tables.Dungeon.Get(c.sceneID)
	if cfg == nil {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	if isTeamAllDeadNoReborn(c.atkTeam) {
		s.removeDungeonContext(c.playerID)
		s.returnToMainlineScene(c.playerID)
		eventbus.Post(ctx, s.events, DungeonLoseEvent{PlayerID: c.playerID, DungeonType: cfg.Type})
		return &pb.PbBattleEndData{Status: pb.PbBattleEndStatus_FAIL}, nil
	}
	if !isTeamAllDeadNoReborn(c.defTeam) {
		return &pb.PbBattleEndData{Status: pb.PbBattleEndStatus_BATTLING}, nil
	}
	zones := s.tables.SceneZone.ByScene(cfg.SceneID)
	if c.currZoneID < int32(len(zones)) {
		return &pb.PbBattleEndData{Status: pb.PbBattleEndStatus_DEF_ALL_DEAD_NEXT}, nil
	}
	var receipt *thingReceipt
	var err error
	if cfg.Type == 2 {
		receipt, err = s.settleMainlineDungeon(ctx, c, cfg)
	} else {
		receipt, err = s.settleNormalDungeon(ctx, c, cfg)
	}
	if err != nil {
		return nil, err
	}
	s.checkAndPushNewFunctions(ctx, c.playerID)
	eventbus.Post(ctx, s.events, ChallengeDungeonsEvent{PlayerID: c.playerID, DungeonID: cfg.ID})
	s.removeDungeonContext(c.playerID)
	s.returnToMainlineScene(c.playerID)
	result := &pb.PbDungeonBattleResult{DungeonId: cfg.ID}
	if receipt != nil {
		for _, d := range receipt.details {
			result.Rewards = append(result.Rewards, &pb.PbThing{Identity: d.ThingID, Num: d.Num, Data: d.Extra})
		}
	}
	data, _ := proto.Marshal(result)
	return &pb.PbBattleEndData{Status: pb.PbBattleEndStatus_WIN, Data: data}, nil
}

// enterDungeonBattle ports BaseBattleProcessor.enter +
// DungeonBattleProcessor.canEnter.
func (s *Service) enterDungeonBattle(ctx context.Context, pid int64, req *pb.EnterBattleRequest) (*pb.EnterBattleResponse, error) {
	var params pb.PbDungeonBattleParam
	if err := proto.Unmarshal(req.GetBattleParams(), &params); err != nil {
		params = pb.PbDungeonBattleParam{}
	}
	// canEnter
	cfg := s.tables.Dungeon.Get(req.GetMapId())
	if cfg == nil {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	if len(cfg.EnterCost) > 0 && cfg.EnterCost[0].Num != 0 {
		enough, err := s.ThingEnough(ctx, pid, cfg.EnterCost)
		if err != nil {
			return nil, err
		}
		if !enough {
			return nil, bizerr.New(bizerr.BagItemLack)
		}
	}
	if cfg.Type == 1 {
		if cfg.PreCopy > 0 {
			pre := s.tables.Dungeon.Get(cfg.PreCopy)
			if pre == nil {
				return nil, bizerr.New(bizerr.DesignNotFound)
			}
			scene, err := s.getMainlineSceneOrThrow(ctx, pid, pre.MainlineID)
			if err != nil {
				return nil, err
			}
			if !contains32(parseInt32List(jsonOr(scene.DungeonsJSON, "[]")), pre.ID) {
				return nil, bizerr.New(bizerr.DungeonPreconditionNotCompleted)
			}
		}
	} else if cfg.Type == 2 {
		scene, err := s.getMainlineSceneOrThrow(ctx, pid, cfg.MainlineID)
		if err != nil {
			return nil, err
		}
		if contains32(parseInt32List(jsonOr(scene.DungeonsJSON, "[]")), scene.Identity) {
			return nil, bizerr.New(bizerr.DungeonZonePass)
		}
	}
	// updateFormation
	result, resultMain, err := s.updateFormation(ctx, pid, BattleTypeDungeon, req.GetMainHero(), req.GetPosList())
	if err != nil {
		return nil, err
	}
	// hasCurrContext always returns null in Java (BaseBattleProcessor); new context
	bc := s.newBattleContext(pid, BattleTypeDungeon, req.GetMapId())
	bc.mainHeroIdentity = resultMain
	heroes := make([]*store.Hero, len(result))
	for i, hp := range result {
		heroes[i] = hp.hero
	}
	s.setHeroes(bc, heroes, teamAtk)
	bc.clientParams = append([]byte(nil), req.GetBattleParams()...)
	// doEnterSetParam is empty for DungeonBattleProcessor.
	s.setDungeonContext(pid, bc)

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
