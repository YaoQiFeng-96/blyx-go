package game

import (
	"context"
	"encoding/json"
	"log/slog"
	"sort"
	"time"

	"google.golang.org/protobuf/proto"

	pb "github.com/YaoQiFeng-96/blyx-go/gen/pb"
	"github.com/YaoQiFeng-96/blyx-go/internal/store"
)

// OpenfunctionType values (Java module.function.constant.OpenfunctionType).
const (
	OpenTypePlayerLevel       int32 = 1
	OpenTypeMainlineOpen      int32 = 2
	OpenTypeTrainingCampLevel int32 = 3
	OpenTypeOpenDays          int32 = 4
	OpenTypeDungeon           int32 = 5
	OpenTypeMainlineTask      int32 = 6
)

// guide mirrors Java module.function.struct.Guide.
type guide struct {
	Group int32 `json:"group"`
	Step  int32 `json:"step"`
}

type openFunctionData struct {
	row    *store.OpenFunction
	ids    map[int32]bool
	guides map[int32]*guide
}

func parseIDSet(raw string) map[int32]bool {
	out := map[int32]bool{}
	if raw == "" {
		return out
	}
	var list []int32
	if err := json.Unmarshal([]byte(raw), &list); err != nil {
		return out
	}
	for _, id := range list {
		out[id] = true
	}
	return out
}

func sortedIDs(m map[int32]bool) []int32 {
	out := make([]int32, 0, len(m))
	for id := range m {
		out = append(out, id)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

func parseGuides(raw string) map[int32]*guide {
	out := map[int32]*guide{}
	if raw == "" {
		return out
	}
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		return map[int32]*guide{}
	}
	for k, g := range out {
		if g == nil {
			delete(out, k)
		}
	}
	return out
}

// loadOpenFunction ports OpenFunctionService.getEntity/createWhenNull.
func (s *Service) loadOpenFunction(ctx context.Context, playerID int64) (*openFunctionData, error) {
	of, err := s.openFunctions.Get(ctx, playerID)
	if err != nil {
		return nil, err
	}
	if of == nil {
		of = &store.OpenFunction{Pid: playerID, FunctionIDsJSON: "[]", GuidesJSON: "{}"}
		if err := s.openFunctions.Insert(ctx, of); err != nil {
			if !store.IsDuplicateKey(err) {
				return nil, err
			}
			if of, err = s.openFunctions.Get(ctx, playerID); err != nil {
				return nil, err
			}
			if of == nil {
				of = &store.OpenFunction{Pid: playerID, FunctionIDsJSON: "[]", GuidesJSON: "{}"}
			}
		}
	}
	d := &openFunctionData{
		row:    of,
		ids:    parseIDSet(jsonOr(of.FunctionIDsJSON, "[]")),
		guides: parseGuides(jsonOr(of.GuidesJSON, "{}")),
	}
	return d, nil
}

func (s *Service) saveOpenFunction(ctx context.Context, d *openFunctionData) error {
	d.row.FunctionIDsJSON = encodeJSON(sortedIDs(d.ids), "[]")
	d.row.GuidesJSON = encodeJSON(d.guides, "{}")
	return s.openFunctions.Update(ctx, d.row)
}

func buildPbGuide(g *guide) *pb.PbGuide {
	return &pb.PbGuide{Group: g.Group, Step: g.Step}
}

// functionConditionMet evaluates one openCondition keyv (Java
// FunctionCondition.functionOpenOrNot). Unknown condition types are treated as
// not open.
func (s *Service) functionConditionMet(ctx context.Context, playerID int64, kind int32, cond int64) bool {
	switch kind {
	case OpenTypePlayerLevel:
		p, err := s.players.GetByID(ctx, playerID)
		if err != nil || p == nil {
			return false
		}
		return p.Level >= int32(cond)
	case OpenTypeMainlineOpen:
		// 这个条件已经废弃，Java 直接返回 true
		return true
	case OpenTypeTrainingCampLevel:
		// TrainingCampCondition.functionOpenOrNot
		tc, err := s.getTrainingCampEntity(ctx, playerID)
		if err != nil || tc == nil {
			return false
		}
		return tc.ExpertLevel >= int32(cond)
	case OpenTypeOpenDays:
		si, err := s.mainServerInfo(ctx)
		if err != nil {
			return false
		}
		return s.openedDay(si, time.Now()) >= int32(cond)
	case OpenTypeDungeon:
		// DungeonCondition.functionOpenOrNot
		cfg := s.tables.Dungeon.Get(int32(cond))
		if cfg == nil {
			return false
		}
		if cfg.Type == 1 {
			d, err := s.getDungeonEntity(ctx, playerID)
			if err != nil {
				return false
			}
			return contains32(parseNormalDungeons(d.NormalDungeonsJSON), int32(cond))
		} else if cfg.Type == 2 {
			scene, err := s.mainlineScenes.GetByPidAndIdentity(ctx, playerID, cfg.MainlineID)
			if err != nil || scene == nil {
				return false
			}
			return contains32(parseInt32List(jsonOr(scene.DungeonsJSON, "[]")), int32(cond))
		}
		return true
	case OpenTypeMainlineTask:
		mp, err := s.loadMainlinePlayer(ctx, playerID)
		if err != nil {
			return false
		}
		task := mp.task()
		if task.ID == int32(cond) {
			return true
		}
		_, exists := mp.parallelTasks()[int32(cond)]
		return !exists
	}
	return false
}

// checkAndGetNewFunctions ports OpenFunctionService.checkAndGetNewFunctions:
// opens every configured function whose conditions are met.
func (s *Service) checkAndGetNewFunctions(ctx context.Context, playerID int64, d *openFunctionData) ([]int32, error) {
	var newIDs []int32
	for _, cfg := range s.tables.FunctionOpen.All() {
		if d.ids[cfg.ID] {
			continue
		}
		open := true
		for _, kv := range cfg.OpenCondition {
			if !s.functionConditionMet(ctx, playerID, kv.Key, kv.Value) {
				open = false
				break
			}
		}
		if open {
			d.ids[cfg.ID] = true
			newIDs = append(newIDs, cfg.ID)
		}
	}
	if len(newIDs) > 0 {
		if err := s.saveOpenFunction(ctx, d); err != nil {
			return nil, err
		}
		for _, id := range newIDs {
			s.onFunctionOpen(ctx, playerID, id)
		}
	}
	return newIDs, nil
}

// openFunctionOfflineBenefits ports FunctionEnum.OFFLINE_BENEFITS (10055).
const openFunctionOfflineBenefits int32 = 10055

// openFunctionGoldenPig ports FunctionEnum.GOLDEN_PIG (10029).
const openFunctionGoldenPig int32 = 10029

// openFunctionSevenDayGoal ports FunctionEnum.SEVEN_DAY_GOAL (10054).
const openFunctionSevenDayGoal int32 = 10054

// onFunctionOpen ports OpenFunctionModuleService.onFunctionOpen: module hooks
// invoked once when a function is newly opened. Only hooks whose modules are
// migrated so far are handled.
func (s *Service) onFunctionOpen(ctx context.Context, playerID int64, functionID int32) {
	switch functionID {
	case openFunctionSevenDayGoal:
		// QiRiMuBiaoOpenFunctionService.onFunctionOpen
		s.openQiRiMuBiaoFunction(ctx, playerID)
	case openFunctionOfflineBenefits:
		// MainlineHangOpenFunctionService.onFunctionOpen
		mp, err := s.loadMainlinePlayer(ctx, playerID)
		if err != nil {
			return
		}
		if !mp.row.HangOpened {
			mp.row.HangOpened = true
			_ = s.mainlinePlayers.Update(ctx, mp.row)
		}
	case openFunctionGoldenPig:
		// GoldenPigFunctionOpenService.onFunctionOpen
		gp, err := s.getGoldenPigEntity(ctx, playerID)
		if err != nil {
			slog.Error("golden pig function open: load entity failed", "playerID", playerID, "err", err)
			return
		}
		if !gp.InitTicket {
			gp.InitTicket = true
			if err := s.goldenPigs.Update(ctx, gp); err != nil {
				slog.Error("golden pig function open: save entity failed", "playerID", playerID, "err", err)
				return
			}
			bt := s.tables.BattleType.Get(BattleTypeGoldenPig)
			if bt == nil {
				return
			}
			if _, err := s.ThingAddCause(ctx, playerID, bt.FreeTicket, NoticeTips, GameCauseGoldenPigTicket, ""); err != nil {
				slog.Error("golden pig function open: add free ticket failed", "playerID", playerID, "err", err)
			}
		}
	}
}

// filterFunctionByDevice ports OpenFunctionService.filterFunctionByDevice.
// applicationSettings.isGameArraignType() is always false in the current
// deployment, so nothing is filtered; kept for parity.
func (s *Service) filterFunctionByDevice(deviceType string, ids []int32) []int32 {
	return ids
}

// PushOpenFunction ports OpenFunctionHandler.pushInfo: OpenFunctionInfoResponse.
func (s *Service) PushOpenFunction(ctx context.Context, playerID int64) (proto.Message, error) {
	d, err := s.loadOpenFunction(ctx, playerID)
	if err != nil {
		return nil, err
	}
	resp := &pb.OpenFunctionInfoResponse{}
	resp.OpenFunctionIds = s.filterFunctionByDevice("", sortedIDs(d.ids))
	newIDs, err := s.checkAndGetNewFunctions(ctx, playerID, d)
	if err != nil {
		return nil, err
	}
	resp.NewOpenFunctionIds = s.filterFunctionByDevice("", newIDs)
	for _, g := range d.guides {
		resp.Guides = append(resp.Guides, buildPbGuide(g))
	}
	return resp, nil
}

// FinishGuide ports OpenFunctionHandler.finishGuide.
func (s *Service) FinishGuide(ctx context.Context, playerID int64, group, step int32) (*pb.PbGuide, error) {
	if !s.tables.Guide.Has(group, step) {
		return &pb.PbGuide{}, nil
	}
	d, err := s.loadOpenFunction(ctx, playerID)
	if err != nil {
		return nil, err
	}
	g := d.guides[group]
	if g == nil {
		g = &guide{Group: group}
		d.guides[group] = g
	}
	if step > g.Step {
		g.Step = step
		if err := s.saveOpenFunction(ctx, d); err != nil {
			return nil, err
		}
		// TODO: guideDotLogger.addGuideDot(playerID, group, step)
	}
	return buildPbGuide(g), nil
}
