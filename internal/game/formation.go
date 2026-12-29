package game

import (
	"context"
	"encoding/json"
	"sort"
	"strconv"

	"google.golang.org/protobuf/proto"

	pb "github.com/YaoQiFeng-96/blyx-go/gen/pb"
	"github.com/YaoQiFeng-96/blyx-go/internal/bizerr"
	"github.com/YaoQiFeng-96/blyx-go/internal/eventbus"
	"github.com/YaoQiFeng-96/blyx-go/internal/store"
)

// BattleType values (Java module.battle.constant.BattleType).
const (
	BattleTypeMainline        int32 = 1
	BattleTypeTower           int32 = 2
	BattleTypeTowerOfStrength int32 = 3
	BattleTypeTowerOfAgility  int32 = 4
	BattleTypeTowerOfWisdom   int32 = 5
	BattleTypeGoldenPig       int32 = 6
	BattleTypePurgatory       int32 = 7
	BattleTypeVillageDefense  int32 = 8
	BattleTypeDungeon         int32 = 9
	BattleTypeArena           int32 = 10
	BattleTypeArenaDef        int32 = 11
	battleTypeCount                 = 11 // MAINLINE(1) .. ARENA_DEF(11)
)

// heroPos mirrors Java module.formation.struct.HeroPos (JSON: identity, pos).
type heroPos struct {
	Identity int32 `json:"identity"`
	Pos      int32 `json:"pos"`
}

// parseFormationPositions decodes formation.positions JSON
// ({"<identity>":{"identity":..,"pos":..}}) into a map keyed by hero identity.
func parseFormationPositions(raw string) map[int32]heroPos {
	out := map[int32]heroPos{}
	if raw == "" {
		return out
	}
	var tmp map[string]heroPos
	if err := json.Unmarshal([]byte(raw), &tmp); err != nil {
		return out
	}
	for _, p := range tmp {
		out[p.Identity] = p
	}
	return out
}

// encodeFormationPositions encodes positions back to Java-compatible JSON.
func encodeFormationPositions(pos map[int32]heroPos) string {
	if len(pos) == 0 {
		return "{}"
	}
	tmp := make(map[string]heroPos, len(pos))
	for id, p := range pos {
		tmp[strconv.Itoa(int(id))] = p
	}
	b, err := json.Marshal(tmp)
	if err != nil {
		return "{}"
	}
	return string(b)
}

func buildPbFormation(f *store.Formation) *pb.PbFormation {
	out := &pb.PbFormation{
		Type:             f.Type,
		MainHeroIdentity: f.MainHeroIdentity,
		Fighting:         f.Fighting,
		EquipFighting:    f.EquipFighting,
		ManualChange:     f.ManualChange,
	}
	pos := parseFormationPositions(f.PositionsJSON)
	ids := make([]int32, 0, len(pos))
	for id := range pos {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	for _, id := range ids {
		p := pos[id]
		out.PosList = append(out.PosList, &pb.PbFormationPos{Pos: p.Pos, Identity: p.Identity})
	}
	return out
}

// formationLimit ports TrainingCampService.getMaxTroopNum:
// trainingCamp.maxPeoples + battleConst.troop_init_num.
func (s *Service) formationLimit(ctx context.Context, playerID int64) int32 {
	limit, err := s.getMaxTroopNum(ctx, playerID)
	if err != nil {
		return 0
	}
	return limit
}

// formationLimitForBattle ports BaseBattleProcessor.getFormationLimit for a
// battle type: VILLAGE_DEFENSE overrides it to 4, every other processor
// inherits trainingCampService.getMaxTroopNum. Used by createFormation /
// canAutoIntoFormation (checkFormation still uses the training camp limit).
func (s *Service) formationLimitForBattle(ctx context.Context, playerID int64, battleType int32) int32 {
	if battleType == BattleTypeVillageDefense {
		return 4
	}
	return s.formationLimit(ctx, playerID)
}

// createFormation ports FormationService.createFormation: auto-fill the
// formation with the player's strongest heroes.
func (s *Service) createFormation(ctx context.Context, playerID int64, battleType int32) (*store.Formation, error) {
	f := &store.Formation{Pid: playerID, Type: battleType, PositionsJSON: "{}"}
	heroes, err := s.heroes.ListByPid(ctx, playerID)
	if err != nil {
		return nil, err
	}
	sort.SliceStable(heroes, func(i, j int) bool { return heroes[i].Fighting > heroes[j].Fighting })
	limit := s.formationLimitForBattle(ctx, playerID, battleType)
	pos := map[int32]heroPos{}
	var fighting int64
	index := int32(1)
	for i := 0; i < len(heroes) && int32(i) < limit; i++ {
		h := heroes[i]
		// BaseBattleProcessor.canAutoIntoFormation
		if _, ok := pos[h.Identity]; ok {
			continue
		}
		if int32(len(pos)) >= limit {
			continue
		}
		// BaseTowerBattleProcessor.canAutoIntoFormation: element restriction
		if allow := towerAllowElementForBattle(battleType); allow != 0 {
			ht := s.tables.HeroType.Get(h.Identity)
			if ht == nil {
				return nil, bizerr.New(bizerr.DesignNotFound)
			}
			if ht.Element != allow {
				continue
			}
		}
		if f.MainHeroIdentity == 0 {
			f.MainHeroIdentity = h.Identity
		}
		fighting += h.Fighting
		pos[h.Identity] = heroPos{Identity: h.Identity, Pos: index}
		index++
	}
	f.Fighting = fighting
	f.MaxFighting = fighting // Formation.setFighting updates maxFighting
	f.PositionsJSON = encodeFormationPositions(pos)
	return f, nil
}

// getFormationEntity ports FormationService.getEntity: load the formation of
// (playerID, battleType), creating and inserting it when missing.
func (s *Service) getFormationEntity(ctx context.Context, playerID int64, battleType int32) (*store.Formation, error) {
	f, err := s.formations.GetByType(ctx, playerID, battleType)
	if err != nil {
		return nil, err
	}
	if f != nil {
		return f, nil
	}
	f, err = s.createFormation(ctx, playerID, battleType)
	if err != nil {
		return nil, err
	}
	if err := s.formations.Insert(ctx, f); err != nil {
		if store.IsDuplicateKey(err) {
			if cur, e2 := s.formations.GetByType(ctx, playerID, battleType); e2 == nil && cur != nil {
				return cur, nil
			}
		}
		return nil, err
	}
	return f, nil
}

// PushFormation ports FormationHandler.pushInfo: FormationInfoResponse with
// one PbFormation per BattleType (creating missing ones like getEntities).
func (s *Service) PushFormation(ctx context.Context, playerID int64) (proto.Message, error) {
	list, err := s.formations.ListByPid(ctx, playerID)
	if err != nil {
		return nil, err
	}
	byType := make(map[int32]*store.Formation, len(list))
	for _, f := range list {
		byType[f.Type] = f
	}
	resp := &pb.FormationInfoResponse{}
	for t := int32(1); t <= battleTypeCount; t++ {
		f, ok := byType[t]
		if !ok {
			f, err = s.getFormationEntity(ctx, playerID, t)
			if err != nil {
				return nil, err
			}
		}
		resp.Formations = append(resp.Formations, buildPbFormation(f))
	}
	return resp, nil
}

type heroAndPos struct {
	hero *store.Hero
	pos  int32
}

// buildFormationResult ports FormationService.buildFormationResult: validates
// the requested heroes/positions, drops unowned heroes, sorts by pos and
// defaults the main hero to the first one.
func (s *Service) buildFormationResult(ctx context.Context, playerID int64, mainHero int32, posList []*pb.PbFormationPos) ([]heroAndPos, int32, error) {
	if len(posList) == 0 {
		return nil, 0, bizerr.New(bizerr.BattleHeroEmpty)
	}
	heroes, err := s.heroes.ListByPid(ctx, playerID)
	if err != nil {
		return nil, 0, err
	}
	heroMap := make(map[int32]*store.Hero, len(heroes))
	for _, h := range heroes {
		heroMap[h.Identity] = h
	}
	heroSet := map[int32]bool{}
	posSet := map[int32]bool{}
	var result []heroAndPos
	resultMain := int32(0)
	for _, pbPos := range posList {
		if heroSet[pbPos.GetIdentity()] {
			return nil, 0, bizerr.New(bizerr.BattleHeroCantRepeat)
		}
		if posSet[pbPos.GetPos()] {
			return nil, 0, bizerr.New(bizerr.BattlePosCantRepeat)
		}
		hero := heroMap[pbPos.GetIdentity()]
		if hero == nil {
			continue
		}
		result = append(result, heroAndPos{hero: hero, pos: pbPos.GetPos()})
		heroSet[pbPos.GetIdentity()] = true
		posSet[pbPos.GetPos()] = true
		if pbPos.GetIdentity() == mainHero {
			resultMain = pbPos.GetIdentity()
		}
	}
	if len(result) == 0 {
		return nil, 0, bizerr.New(bizerr.BattleHeroEmpty)
	}
	sort.SliceStable(result, func(i, j int) bool { return result[i].pos < result[j].pos })
	if resultMain == 0 {
		resultMain = result[0].hero.Identity
	}
	return result, resultMain, nil
}

// saveFormationResult ports FormationService.saveFormation: stores the
// formation when it changed (or has never been manually edited).
func (s *Service) saveFormationResult(ctx context.Context, playerID int64, battleType int32, resultMain int32, result []heroAndPos) (*store.Formation, error) {
	f, err := s.getFormationEntity(ctx, playerID, battleType)
	if err != nil {
		return nil, err
	}
	needUpdate := false
	oldPos := parseFormationPositions(f.PositionsJSON)
	if f.MainHeroIdentity != resultMain || len(result) != len(oldPos) {
		needUpdate = true
	} else {
		sorted := make([]heroPos, 0, len(oldPos))
		for _, p := range oldPos {
			sorted = append(sorted, p)
		}
		sort.Slice(sorted, func(i, j int) bool { return sorted[i].Pos < sorted[j].Pos })
		for i, hp := range result {
			if sorted[i].Identity != hp.hero.Identity || sorted[i].Pos != hp.pos {
				needUpdate = true
				break
			}
		}
	}
	if !f.ManualChange {
		needUpdate = true
	}
	if needUpdate {
		f.ManualChange = true
		f.MainHeroIdentity = resultMain
		newPos := make(map[int32]heroPos, len(result))
		var fighting int64
		for _, hp := range result {
			fighting += hp.hero.Fighting
			newPos[hp.hero.Identity] = heroPos{Identity: hp.hero.Identity, Pos: hp.pos}
		}
		f.PositionsJSON = encodeFormationPositions(newPos)
		f.Fighting = fighting
		if fighting > f.MaxFighting {
			f.MaxFighting = fighting
		}
		if err := s.formations.Update(ctx, f); err != nil {
			return nil, err
		}
	}
	return f, nil
}

// checkAndUpdate ports FormationService.checkAndUpdate: saves the formation,
// posts MainlineFormationChangeEvent (task FORMATION_NUM) for the mainline
// formation and pushes FormationChangeMessage(1000002).
func (s *Service) checkAndUpdateFormation(ctx context.Context, playerID int64, battleType int32, resultMain int32, result []heroAndPos) (*store.Formation, error) {
	f, err := s.saveFormationResult(ctx, playerID, battleType, resultMain, result)
	if err != nil {
		return nil, err
	}
	if battleType == BattleTypeMainline {
		num := int64(len(parseFormationPositions(f.PositionsJSON)))
		eventbus.Post(ctx, s.events, MainlineFormationChangeEvent{
			Pid:       playerID,
			Num:       int32(num),
			Fighting:  f.Fighting,
			Leader:    f.MainHeroIdentity,
			GameCause: GameCauseBattleEnter,
		})
		s.emitTaskChanges(ctx, playerID, []taskChange{taskChangeOf(TaskFormationNum, nil, num)})
	}
	msg := &pb.FormationChangeMessage{Formations: []*pb.PbFormation{buildPbFormation(f)}}
	s.pushToPlayer(playerID, msg)
	return f, nil
}

// SaveFormation ports FormationHandler.save: validates the requested
// formation and persists it, returning the saved PbFormation.
func (s *Service) SaveFormation(ctx context.Context, playerID int64, battleType int32, mainHero int32, posList []*pb.PbFormationPos) (*pb.PbFormation, error) {
	if battleType < 1 || battleType > battleTypeCount {
		return nil, bizerr.New(bizerr.BattleTypeWrong)
	}
	result, resultMain, err := s.buildFormationResult(ctx, playerID, mainHero, posList)
	if err != nil {
		return nil, err
	}
	f, err := s.saveFormationResult(ctx, playerID, battleType, resultMain, result)
	if err != nil {
		return nil, err
	}
	return buildPbFormation(f), nil
}
