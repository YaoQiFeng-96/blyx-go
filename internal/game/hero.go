package game

import (
	"context"
	"fmt"
	"log/slog"
	"math"
	"time"

	"google.golang.org/protobuf/proto"

	pb "github.com/YaoQiFeng-96/blyx-go/gen/pb"
	"github.com/YaoQiFeng-96/blyx-go/internal/bizerr"
	"github.com/YaoQiFeng-96/blyx-go/internal/design"
	"github.com/YaoQiFeng-96/blyx-go/internal/eventbus"
	"github.com/YaoQiFeng-96/blyx-go/internal/store"
)

// fightingScope mirrors Java module.hero.service.FightingScope.
type fightingScope int

const (
	scopeBase fightingScope = iota + 1
	scopeTrainingCamp
	scopeHandbook
	scopeEquip
	scopeEvilCatalog
	scopeRelic
)

// heroFightingSystem ports AbstractHeroFightingSystem: a contribution to hero
// panel attributes (calculateAttr) and troop attributes (calculateTroopAttr).
type heroFightingSystem interface {
	scope() fightingScope
	calculateAttr(ctx context.Context, s *Service, hero *store.Hero, out *pb.PbBattleAttr)
	calculateTroopAttr(ctx context.Context, s *Service, playerID int64, out *pb.PbBattleAttr)
}

// baseFightingSystem ports HeroFightingService (FightingScope.BASE): hero
// level attributes, own skill nail attrs and awaken attributes; troop attr is
// the cumulative globalAttribute of every owned hero up to its level.
type baseFightingSystem struct{}

func (baseFightingSystem) scope() fightingScope { return scopeBase }

func (baseFightingSystem) calculateAttr(ctx context.Context, s *Service, hero *store.Hero, out *pb.PbBattleAttr) {
	lvl := s.tables.HeroLevel.Get(hero.Identity, hero.Level)
	if lvl == nil {
		return
	}
	// 英雄等级属性
	battleAttrAddKeyvs(out, lvl.LevelAttribute)
	// 对基础属性进行结算
	settleBaseAttr(out)
	// 英雄自己技能的属性加成
	for _, sk := range lvl.Skills {
		if sk.Value <= 0 {
			continue
		}
		cfg := s.tables.SkillLevel.Get(sk.Key, int32(sk.Value))
		if cfg == nil {
			continue
		}
		battleAttrAddKeyvs(out, cfg.NailAttr)
	}
	// 觉醒属性
	if ht := s.tables.HeroType.Get(hero.Identity); ht != nil {
		if aw := s.tables.HeroAwaken.Find(ht.Quality, hero.AwakenLevel); aw != nil {
			battleAttrAddKeyvs(out, aw.Attr)
		}
	}
}

func (baseFightingSystem) calculateTroopAttr(ctx context.Context, s *Service, playerID int64, out *pb.PbBattleAttr) {
	heroes, err := s.heroes.ListByPid(ctx, playerID)
	if err != nil {
		slog.Error("hero troop attr: list heroes failed", "playerID", playerID, "err", err)
		return
	}
	for _, h := range heroes {
		// HeroLevelCache.loadAfterReady: 该等级及以下所有 globalAttribute 累加
		for _, lv := range s.tables.HeroLevel.Levels(h.Identity) {
			if lv.Level > h.Level {
				continue
			}
			battleAttrAddKeyvs(out, lv.GlobalAttribute)
		}
	}
}

func (s *Service) initFightingSystems() {
	s.fightingSystems = []heroFightingSystem{
		baseFightingSystem{},
		trainingCampAttrSystem{}, // TrainingCampAttrService（训练营普通/高级属性）
		handbookAttrSystem{},     // HandbookFightingService（图鉴属性/套装）
		equipAttrSystem{},        // EquipAttrService
		evilAttrSystem{},         // EvilAttrService（妖录属性/套装）
	}
}

// calculateAttrWithoutScope ports HeroService.calculateAttrWithoutScope.
func (s *Service) calculateAttrWithoutScope(ctx context.Context, hero *store.Hero, exclude fightingScope, hasExclude bool) *pb.PbBattleAttr {
	panel := newBattleAttr()
	for _, kv := range s.tables.BattleConst.Keyvs("hero_init_attr") {
		battleAttrAddByID(panel, kv.Key, kv.Value)
	}
	for _, sys := range s.fightingSystems {
		if hasExclude && sys.scope() == exclude {
			continue
		}
		out := newBattleAttr()
		sys.calculateAttr(ctx, s, hero, out)
		battleAttrMerge(panel, out)
	}
	return panel
}

// calculateTroopAttr ports HeroService.calculateTroopAttr.
func (s *Service) calculateTroopAttr(ctx context.Context, playerID int64, exclude fightingScope, hasExclude bool) *pb.PbBattleAttr {
	troop := newBattleAttr()
	for _, sys := range s.fightingSystems {
		if hasExclude && sys.scope() == exclude {
			continue
		}
		out := newBattleAttr()
		sys.calculateTroopAttr(ctx, s, playerID, out)
		battleAttrMerge(troop, out)
	}
	return troop
}

type attrCalculator struct {
	oldFighting int64
	battleAttr  *pb.PbBattleAttr
	newFighting int64
}

// settleAttr ports HeroService.settleAttr.
func (s *Service) settleAttr(identity int32, a *pb.PbBattleAttr) {
	var elementHpRate, elementHp, elementDmgRate, elementDmg, elementPveDmg int64
	if ht := s.tables.HeroType.Get(identity); ht != nil {
		switch ht.Element {
		case 1:
			elementHpRate, elementHp = a.LlmaxRate, a.Llmax
			elementDmgRate, elementDmg = a.LldmgRate, a.Lldmg
			elementPveDmg = a.Llpvedmg
		case 2:
			elementHpRate, elementHp = a.MjmaxRate, a.Mjmax
			elementDmgRate, elementDmg = a.MjdmgRate, a.Mjdmg
			elementPveDmg = a.Mjpvedmg
		case 3:
			elementHpRate, elementHp = a.ZlmaxRate, a.Zlmax
			elementDmgRate, elementDmg = a.ZldmgRate, a.Zldmg
			elementPveDmg = a.Zlpvedmg
		}
	}
	maxHp := int64(float32(a.MaxHp+elementHp) * (1.0 + float32(a.HpRate+elementHpRate)/attrWan))
	atk := int64(float32(a.Atk) * (1.0 + float32(a.AtkRate)/attrWan))
	def := int64(float32(a.Def) * (1.0 + float32(a.DefRate)/attrWan))
	a.MaxHp = maxHp
	a.HpRate = 0
	a.Atk = atk
	a.AtkRate = 0
	a.Def = def
	a.DefRate = 0
	a.Dmg += elementDmg
	a.DmgRate += elementDmgRate
	a.AtkSpd = int64(float32(a.AtkSpd) * (1.0 + float32(a.AtkSpdRate)/attrWan))
	a.MoveSpd = int64(float32(a.MoveSpd) * (1.0 + float32(a.MoveSpdRate)/attrWan))
	a.Pvedmg = elementPveDmg
}

// calculateFighting ports HeroService.calculateFighting(BattleAttr): weighted
// attack/maxHp scaled by secondary stats. Java uses float arithmetic.
func (s *Service) calculateFighting(a *pb.PbBattleAttr) int64 {
	f := s.tables.BattleConst.Floats("fighting_factor")
	if len(f) < 11 {
		return 0
	}
	f1, f2, f3, f4, f5 := float32(f[0]), float32(f[1]), float32(f[2]), float32(f[3]), float32(f[4])
	f6, f7, f8, f9, f10, f11 := float32(f[5]), float32(f[6]), float32(f[7]), float32(f[8]), float32(f[9]), float32(f[10])
	base := float32(a.Atk)*f1 + float32(a.MaxHp)*f2
	mult := float32(1) +
		f3*float32(a.DmgRate+a.ReduceDmgRate)/attrWan +
		f4*float32(a.Crit)/attrWan +
		f5*float32(a.Hit+a.Dodge)/attrWan +
		f6*float32(a.CritDmgRate)/attrWan +
		f7*float32(a.VampireRate)/attrWan +
		f8*float32(a.MoveSpdRate)/attrWan +
		f9*float32(a.AtkSpdRate)/attrWan +
		f10*float32(a.CdSpdRate)/attrWan +
		f11*float32(a.Pvedmg)/attrWan
	fighting := base*mult + float32(a.Dmg) + float32(a.ReduceDmg)
	return int64(math.Ceil(float64(fighting)))
}

// calculateSkillFighting ports HeroService.calculateSkillFighting.
func (s *Service) calculateSkillFighting(skills []design.Keyv) int64 {
	var total int64
	for _, sk := range skills {
		if sk.Value <= 0 {
			continue
		}
		if cfg := s.tables.SkillLevel.Get(sk.Key, int32(sk.Value)); cfg != nil {
			total += cfg.Fighting
		}
	}
	return total
}

// calculateHeroFighting ports HeroService.calculateFighting(attr, identity, level):
// subtract the initial attrs first, then add skill fighting.
func (s *Service) calculateHeroFighting(attr *pb.PbBattleAttr, identity, level int32) int64 {
	temp := cloneBattleAttr(attr)
	for _, kv := range s.tables.BattleConst.Keyvs("hero_init_attr") {
		battleAttrSubByID(temp, kv.Key, kv.Value)
	}
	attrFighting := s.calculateFighting(temp)
	var skillFighting int64
	if lvl := s.tables.HeroLevel.Get(identity, level); lvl != nil {
		skillFighting = s.calculateSkillFighting(lvl.Skills)
	}
	return attrFighting + skillFighting
}

// buildAttrCalculator ports HeroService.buildAttrCalculator.
func (s *Service) buildAttrCalculator(ctx context.Context, hero *store.Hero, troopAttr *pb.PbBattleAttr, exclude fightingScope, hasExclude bool) *attrCalculator {
	panel := s.calculateAttrWithoutScope(ctx, hero, exclude, hasExclude)
	// 英雄属性 = 自身属性 + 团队属性
	battleAttrMerge(panel, troopAttr)
	// 结算属性
	s.settleAttr(hero.Identity, panel)
	return &attrCalculator{
		oldFighting: hero.Fighting,
		battleAttr:  panel,
		newFighting: s.calculateHeroFighting(panel, hero.Identity, hero.Level),
	}
}

// calculateAndSetAttr ports HeroService.calculateAndSetAttr.
func (s *Service) calculateAndSetAttr(ctx context.Context, hero *store.Hero) {
	troopAttr := s.calculateTroopAttr(ctx, hero.Pid, 0, false)
	calc := s.buildAttrCalculator(ctx, hero, troopAttr, 0, false)
	hero.Fighting = calc.newFighting
	hero.PanelAttrJSON = battleAttrToJSON(calc.battleAttr)

	noEquipTroop := s.calculateTroopAttr(ctx, hero.Pid, scopeEquip, true)
	noEquip := s.buildAttrCalculator(ctx, hero, noEquipTroop, scopeEquip, true)
	hero.EquipFighting = calc.newFighting - noEquip.newFighting

	noRelicTroop := s.calculateTroopAttr(ctx, hero.Pid, scopeRelic, true)
	noRelic := s.buildAttrCalculator(ctx, hero, noRelicTroop, scopeRelic, true)
	hero.RelicFighting = calc.newFighting - noRelic.newFighting
}

// buildPbHero ports PbHelper.build(Hero, firstGet).
func buildPbHero(hero *store.Hero, firstGet bool) *pb.PbHero {
	return &pb.PbHero{
		Identity:    hero.Identity,
		Level:       hero.Level,
		Fragment:    hero.Fragment,
		Fighting:    hero.Fighting,
		PanelAttr:   battleAttrForClient(battleAttrFromJSON(hero.PanelAttrJSON)),
		FirstGet:    firstGet,
		AwakenLevel: hero.AwakenLevel,
	}
}

// initDefaultHeroes ports HeroService.start(): precompute the level-1 PbHero
// of every hero type for unactive heroes in HeroListResponse.
func (s *Service) initDefaultHeroes() {
	s.defaultHeroes = make(map[int32]*pb.PbHero)
	base := baseFightingSystem{}
	ctx := context.Background()
	for _, cfg := range s.tables.HeroType.All() {
		hero := &store.Hero{Identity: cfg.ID, Level: 1}
		out := newBattleAttr()
		base.calculateAttr(ctx, s, hero, out)
		s.settleAttr(cfg.ID, out)
		hero.Fighting = s.calculateFighting(out)
		hero.PanelAttrJSON = battleAttrToJSON(out)
		s.defaultHeroes[cfg.ID] = buildPbHero(hero, false)
	}
}

// PushHero ports HeroHandler.pushInfo: HeroListResponse with owned heroes and
// the default data of unowned hero types (in HeroType.csv order).
func (s *Service) PushHero(ctx context.Context, playerID int64) (proto.Message, error) {
	heroes, err := s.heroes.ListByPid(ctx, playerID)
	if err != nil {
		return nil, err
	}
	heroMap := make(map[int32]*store.Hero, len(heroes))
	for _, h := range heroes {
		heroMap[h.Identity] = h
	}
	resp := &pb.HeroListResponse{}
	for _, cfg := range s.tables.HeroType.All() {
		if h, ok := heroMap[cfg.ID]; ok {
			resp.Heroes = append(resp.Heroes, buildPbHero(h, false))
		} else if def := s.defaultHeroes[cfg.ID]; def != nil {
			resp.UnactiveHeroes = append(resp.UnactiveHeroes, proto.Clone(def).(*pb.PbHero))
		}
	}
	return resp, nil
}

// getHeroEntity ports HeroService.getEntity(playerId, identity).
func (s *Service) getHeroEntity(ctx context.Context, pid int64, identity int32) (*store.Hero, error) {
	return s.heroes.GetByPidAndIdentity(ctx, pid, identity)
}

// getHeroTroopEntity ports HeroTroopService.getEntity/createWhenNull: load the
// player's hero_troop row, inserting a zero-attr row when missing.
func (s *Service) getHeroTroopEntity(ctx context.Context, pid int64) (*store.HeroTroop, error) {
	t, err := s.heroTroops.Get(ctx, pid)
	if err != nil {
		return nil, err
	}
	if t != nil {
		return t, nil
	}
	t = &store.HeroTroop{Pid: pid, TroopAttrJSON: battleAttrToJSON(newBattleAttr())}
	if err := s.heroTroops.Insert(ctx, t); err != nil {
		if store.IsDuplicateKey(err) {
			return s.heroTroops.Get(ctx, pid)
		}
		return nil, err
	}
	return t, nil
}

func (s *Service) fillEquipRelicFighting(ctx context.Context, hero *store.Hero, calc *attrCalculator, noEquipTroop, noRelicTroop *pb.PbBattleAttr) {
	noEquip := s.buildAttrCalculator(ctx, hero, noEquipTroop, scopeEquip, true)
	hero.EquipFighting = calc.newFighting - noEquip.newFighting
	noRelic := s.buildAttrCalculator(ctx, hero, noRelicTroop, scopeRelic, true)
	hero.RelicFighting = calc.newFighting - noRelic.newFighting
}

// calculateAllHeroAttr ports HeroService.calculateAllHeroAttr(playerId,
// gameCause): always refreshes hero_troop.troop_attr then recalculates every
// owned hero whose fighting changed. Java passes remark "".
func (s *Service) calculateAllHeroAttr(ctx context.Context, pid int64, cause int32) error {
	return s.calculateAllHeroAttrRemark(ctx, pid, cause, "")
}

func (s *Service) calculateAllHeroAttrRemark(ctx context.Context, pid int64, cause int32, remark string) error {
	troopAttr := s.calculateTroopAttr(ctx, pid, 0, false)
	troop, err := s.getHeroTroopEntity(ctx, pid)
	if err != nil {
		return err
	}
	troop.TroopAttrJSON = battleAttrToJSON(troopAttr)
	if err := s.heroTroops.Update(ctx, troop); err != nil {
		return err
	}
	noEquipTroop := s.calculateTroopAttr(ctx, pid, scopeEquip, true)
	noRelicTroop := s.calculateTroopAttr(ctx, pid, scopeRelic, true)

	heroes, err := s.heroes.ListByPid(ctx, pid)
	if err != nil {
		return err
	}
	var changed []*store.Hero
	oldFighting := map[int32]int64{}
	for _, h := range heroes {
		calc := s.buildAttrCalculator(ctx, h, troopAttr, 0, false)
		if calc.oldFighting == calc.newFighting {
			continue
		}
		old := h.Fighting
		h.Fighting = calc.newFighting
		h.PanelAttrJSON = battleAttrToJSON(calc.battleAttr)
		noEquip := s.buildAttrCalculator(ctx, h, noEquipTroop, scopeEquip, true)
		h.EquipFighting = calc.newFighting - noEquip.newFighting
		noRelic := s.buildAttrCalculator(ctx, h, noRelicTroop, scopeRelic, true)
		h.RelicFighting = calc.newFighting - noRelic.newFighting
		changed = append(changed, h)
		oldFighting[h.Identity] = old
	}
	return s.afterHerosFightingChange(ctx, pid, changed, oldFighting, cause, remark)
}

// calculateAttr ports HeroService.calculateAttr(hero, gameCause): remark is
// "by"+hero.identity.
func (s *Service) calculateAttr(ctx context.Context, hero *store.Hero, cause int32) error {
	return s.calculateAttrRemark(ctx, hero, cause, fmt.Sprintf("by%d", hero.Identity))
}

// calculateAttrRemark ports HeroService.calculateAttr(hero, gameCause, remark):
// when the troop attr changes every owned hero is recalculated, otherwise only
// the given hero. Changed heroes are persisted, pushed via
// HeroFightingChangeMessage(700003), logged to HeroFightingLog and propagated
// to formations.
func (s *Service) calculateAttrRemark(ctx context.Context, hero *store.Hero, cause int32, remark string) error {
	troop, err := s.getHeroTroopEntity(ctx, hero.Pid)
	if err != nil {
		return err
	}
	troopAttr := s.calculateTroopAttr(ctx, hero.Pid, 0, false)
	noEquipTroop := s.calculateTroopAttr(ctx, hero.Pid, scopeEquip, true)
	noRelicTroop := s.calculateTroopAttr(ctx, hero.Pid, scopeRelic, true)

	var changed []*store.Hero
	oldFighting := map[int32]int64{}
	if !battleAttrEqual(battleAttrFromJSON(troop.TroopAttrJSON), troopAttr) {
		troop.TroopAttrJSON = battleAttrToJSON(troopAttr)
		if err := s.heroTroops.Update(ctx, troop); err != nil {
			return err
		}
		heroes, err := s.heroes.ListByPid(ctx, hero.Pid)
		if err != nil {
			return err
		}
		for i, h := range heroes {
			// Java works on cached entities: the hero passed in carries the
			// latest level/awaken changes that are not persisted yet.
			if h.Identity == hero.Identity {
				heroes[i] = hero
				h = hero
			}
			calc := s.buildAttrCalculator(ctx, h, troopAttr, 0, false)
			if calc.oldFighting == calc.newFighting {
				continue
			}
			old := h.Fighting
			h.Fighting = calc.newFighting
			h.PanelAttrJSON = battleAttrToJSON(calc.battleAttr)
			s.fillEquipRelicFighting(ctx, h, calc, noEquipTroop, noRelicTroop)
			changed = append(changed, h)
			oldFighting[h.Identity] = old
		}
	} else {
		calc := s.buildAttrCalculator(ctx, hero, troopAttr, 0, false)
		old := hero.Fighting
		hero.Fighting = calc.newFighting
		hero.PanelAttrJSON = battleAttrToJSON(calc.battleAttr)
		s.fillEquipRelicFighting(ctx, hero, calc, noEquipTroop, noRelicTroop)
		changed = append(changed, hero)
		oldFighting[hero.Identity] = old
	}
	return s.afterHerosFightingChange(ctx, hero.Pid, changed, oldFighting, cause, remark)
}

// afterHerosFightingChange ports HeroService.afterHerosFightingChange: persist
// changed heroes, push HeroFightingChangeMessage, then post
// SomeHeroFightingChangeEvent (HeroLogger.listen + FormationService.listen).
func (s *Service) afterHerosFightingChange(ctx context.Context, pid int64, changed []*store.Hero, oldFighting map[int32]int64, cause int32, remark string) error {
	if len(changed) == 0 {
		return nil
	}
	for _, h := range changed {
		if err := s.heroes.Update(ctx, h); err != nil {
			return err
		}
	}
	msg := &pb.HeroFightingChangeMessage{}
	for _, h := range changed {
		msg.Heroes = append(msg.Heroes, buildPbHero(h, false))
	}
	s.pushToPlayer(pid, msg)
	s.writeHeroFightingLogs(ctx, pid, changed, oldFighting, cause, remark)
	return s.onSomeHeroFightingChange(ctx, pid, oldFighting, cause)
}

// writeHeroFightingLogs ports HeroLogger.listen(SomeHeroFightingChangeEvent):
// one row per changed hero in x1_4_log.hero_fighting_log_YYYYMM. Java does not
// set ownerName, so the column stays NULL.
func (s *Service) writeHeroFightingLogs(ctx context.Context, pid int64, changed []*store.Hero, oldFighting map[int32]int64, cause int32, remark string) {
	if s.heroLogs == nil || len(changed) == 0 {
		return
	}
	now := time.Now()
	logs := make([]store.HeroFightingLog, 0, len(changed))
	for _, h := range changed {
		old := oldFighting[h.Identity]
		logs = append(logs, store.HeroFightingLog{
			HeroID:        h.ID,
			OwnerID:       pid,
			ThingID:       h.Identity,
			ThingName:     h.Name,
			Delta:         h.Fighting - old,
			Curr:          h.Fighting,
			GameCause:     cause,
			GameCauseText: gameCauseText(cause),
			Time:          now,
			Remark:        remark,
		})
	}
	if err := s.heroLogs.Insert(ctx, logs); err != nil {
		slog.Error("hero fighting log insert failed", "playerID", pid, "err", err)
	}
}

// onSomeHeroFightingChange ports FormationService.listen(SomeHeroFightingChangeEvent):
// recalculate fighting / equip_fighting of formations that contain a changed
// hero, persist them and push FormationChangeMessage(1000002).
func (s *Service) onSomeHeroFightingChange(ctx context.Context, pid int64, oldFighting map[int32]int64, cause int32) error {
	if len(oldFighting) == 0 {
		return nil
	}
	heroes, err := s.heroes.ListByPid(ctx, pid)
	if err != nil {
		return err
	}
	heroMap := make(map[int32]*store.Hero, len(heroes))
	for _, h := range heroes {
		heroMap[h.Identity] = h
	}
	formations, err := s.formations.ListByPid(ctx, pid)
	if err != nil {
		return err
	}
	var updateList []*store.Formation
	var mainFormation *store.Formation
	for _, f := range formations {
		pos := parseFormationPositions(f.PositionsJSON)
		hit := false
		for identity := range oldFighting {
			if _, ok := pos[identity]; ok {
				hit = true
				break
			}
		}
		if !hit {
			continue
		}
		var fighting, equipFighting int64
		for heroIdentity := range pos {
			if h := heroMap[heroIdentity]; h != nil {
				fighting += h.Fighting
				equipFighting += h.EquipFighting
			}
		}
		f.Fighting = fighting
		if fighting > f.MaxFighting {
			f.MaxFighting = fighting
		}
		f.EquipFighting = equipFighting
		updateList = append(updateList, f)
		if f.Type == BattleTypeMainline {
			mainFormation = f
		}
	}
	for _, f := range updateList {
		if err := s.formations.Update(ctx, f); err != nil {
			return err
		}
	}
	if mainFormation != nil {
		num := int64(len(parseFormationPositions(mainFormation.PositionsJSON)))
		eventbus.Post(ctx, s.events, MainlineFormationChangeEvent{
			Pid:       pid,
			Num:       int32(num),
			Fighting:  mainFormation.Fighting,
			Leader:    mainFormation.MainHeroIdentity,
			GameCause: cause,
		})
		s.emitTaskChanges(ctx, pid, []taskChange{taskChangeOf(TaskFormationNum, nil, num)})
	}
	msg := &pb.FormationChangeMessage{}
	for _, f := range updateList {
		msg.Formations = append(msg.Formations, buildPbFormation(f))
	}
	s.pushToPlayer(pid, msg)
	return nil
}

// LevelUpHero ports HeroHandler.levelUp (700002): costs HeroLevel(identity,
// level+1) materials + body fragments, raises the level and recalculates attrs.
func (s *Service) LevelUpHero(ctx context.Context, pid int64, identity int32) (*pb.PbHero, error) {
	hero, err := s.getHeroEntity(ctx, pid, identity)
	if err != nil {
		return nil, err
	}
	if hero == nil {
		return nil, bizerr.New(bizerr.HeroNotExist, fmt.Sprint(identity))
	}
	level := hero.Level
	cfg := s.tables.HeroLevel.Get(identity, level+1)
	if cfg == nil {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	cost := make([]design.Item, 0, len(cfg.CostMaterial)+1)
	cost = append(cost, cfg.CostMaterial...)
	cost = append(cost, design.Item{Item: identity, Num: cfg.CostBody})
	if _, err := s.ThingCost(ctx, pid, cost, NoticeSilent); err != nil {
		return nil, err
	}
	// ThingCost 通过独立读取的 Hero 实体扣减碎片；重新同步碎片数，
	// 避免 calculateAttr 持久化时用旧碎片数覆盖（Java 中为同一缓存实体）。
	if fresh, err := s.getHeroEntity(ctx, pid, identity); err == nil && fresh != nil {
		hero.Fragment = fresh.Fragment
		hero.HisFragment = fresh.HisFragment
	}
	hero.Level = level + 1
	if err := s.calculateAttr(ctx, hero, GameCauseHeroUpLevel); err != nil {
		return nil, err
	}
	// HeroUpLevelEvent (ITaskEvent: HERO_UP_LEVEL + HERO_REACH_LEVEL;
	// XianShiLiBaoService HERO_LEVEL listener)
	eventbus.Post(ctx, s.events, HeroUpLevelEvent{Pid: pid, Identity: hero.Identity})
	return buildPbHero(hero, false), nil
}

// AwakenHero ports HeroHandler.awaken (700004): checks body fragments, chosen
// material hero fragments and awaken config, costs them and raises awaken level.
func (s *Service) AwakenHero(ctx context.Context, pid int64, identity int32, items []*pb.PbItem) (*pb.PbHero, error) {
	hero, err := s.getHeroEntity(ctx, pid, identity)
	if err != nil {
		return nil, err
	}
	if hero == nil {
		return nil, bizerr.New(bizerr.HeroNotExist, fmt.Sprint(identity))
	}
	ht := s.tables.HeroType.Get(hero.Identity)
	if ht == nil {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	cfg := s.tables.HeroAwaken.Find(ht.Quality, hero.AwakenLevel+1)
	if cfg == nil {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	if hero.Fragment < int64(cfg.NeedBody) {
		return nil, bizerr.New(bizerr.HeroFragmentLack2)
	}
	// costMap: 英雄碎片消耗（本体 + 素材英雄），保持插入顺序
	costList := []design.Item{{Item: hero.Identity, Num: int64(cfg.NeedBody)}}
	costIdx := map[int32]int{hero.Identity: 0}
	choose := map[int32]bool{}
	var totalNum int64
	for _, pbItem := range items {
		itemID, num := pbItem.GetItem(), pbItem.GetNum()
		if choose[itemID] {
			return nil, bizerr.New(bizerr.HeroSameHeroPiece)
		}
		otherHero, err := s.getHeroEntity(ctx, pid, itemID)
		if err != nil {
			return nil, err
		}
		if otherHero == nil {
			return nil, bizerr.New(bizerr.HeroNotExist, fmt.Sprint(itemID))
		}
		otherHT := s.tables.HeroType.Get(otherHero.Identity)
		if otherHT == nil {
			return nil, bizerr.New(bizerr.DesignNotFound)
		}
		if otherHT.Quality != cfg.OtherQuality {
			return nil, bizerr.New(bizerr.HeroQualityNotMatch)
		}
		// 素材英雄可以用本体英雄来代替，因此碎片消耗要加上本体已消耗的碎片数
		var oriBodyCostNum int64
		if idx, ok := costIdx[otherHero.Identity]; ok {
			oriBodyCostNum = costList[idx].Num
		}
		if otherHero.Fragment < num+oriBodyCostNum {
			return nil, bizerr.New(bizerr.HeroSubFragmentLack)
		}
		choose[otherHero.Identity] = true
		n := num + oriBodyCostNum
		if idx, ok := costIdx[otherHero.Identity]; ok {
			costList[idx].Num = n
		} else {
			costIdx[otherHero.Identity] = len(costList)
			costList = append(costList, design.Item{Item: otherHero.Identity, Num: n})
		}
		totalNum += num
	}
	if totalNum < int64(cfg.OtherBody) {
		return nil, bizerr.New(bizerr.HeroSubFragmentLack)
	}
	costList = append(costList, cfg.Cost...)
	if _, err := s.ThingCost(ctx, pid, costList, NoticeSilent); err != nil {
		return nil, err
	}
	// 同步 ThingCost 扣减后的本体碎片数（见 LevelUpHero）
	if fresh, err := s.getHeroEntity(ctx, pid, identity); err == nil && fresh != nil {
		hero.Fragment = fresh.Fragment
		hero.HisFragment = fresh.HisFragment
	}
	awakenLevel := hero.AwakenLevel
	hero.AwakenLevel = awakenLevel + 1
	if err := s.calculateAttr(ctx, hero, GameCauseHeroAwaken); err != nil {
		return nil, err
	}
	// HeroAwakenEvent (no subscribers in Java)
	eventbus.Post(ctx, s.events, HeroAwakenEvent{Pid: pid, Identity: hero.Identity})
	return buildPbHero(hero, false), nil
}
