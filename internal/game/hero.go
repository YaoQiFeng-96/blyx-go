package game

import (
	"context"
	"log/slog"
	"math"

	"google.golang.org/protobuf/proto"

	pb "github.com/YaoQiFeng-96/blyx-go/gen/pb"
	"github.com/YaoQiFeng-96/blyx-go/internal/design"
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

// stubFightingSystem stands in for fighting systems whose own modules are not
// migrated yet (trainingCamp / handbook / equip / evil catalog): they contribute
// nothing until their data tables are ported.
type stubFightingSystem struct{ sc fightingScope }

func (st stubFightingSystem) scope() fightingScope { return st.sc }
func (st stubFightingSystem) calculateAttr(context.Context, *Service, *store.Hero, *pb.PbBattleAttr) {
}
func (st stubFightingSystem) calculateTroopAttr(context.Context, *Service, int64, *pb.PbBattleAttr) {
}

func (s *Service) initFightingSystems() {
	s.fightingSystems = []heroFightingSystem{
		baseFightingSystem{},
		stubFightingSystem{scopeTrainingCamp}, // TODO: TrainingCampAttrService（训练营普通/高级属性）
		stubFightingSystem{scopeHandbook},     // TODO: HandbookFightingService
		stubFightingSystem{scopeEquip},        // TODO: EquipAttrService
		stubFightingSystem{scopeEvilCatalog},  // TODO: EvilAttrService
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
		Identity:     hero.Identity,
		Level:        hero.Level,
		Fragment:     hero.Fragment,
		Fighting:     hero.Fighting,
		PanelAttr:    battleAttrForClient(battleAttrFromJSON(hero.PanelAttrJSON)),
		FirstGet:     firstGet,
		AwakenLevel:  hero.AwakenLevel,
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
