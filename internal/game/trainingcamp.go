package game

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"google.golang.org/protobuf/proto"

	pb "github.com/YaoQiFeng-96/blyx-go/gen/pb"
	"github.com/YaoQiFeng-96/blyx-go/internal/bizerr"
	"github.com/YaoQiFeng-96/blyx-go/internal/store"
)

// TrainingCampType values (Java module.trainingCamp.constant.TrainingCampType).
const (
	TrainingCampTypeGeneral int32 = 1 // 普通训练营
	TrainingCampTypeExpert  int32 = 2 // 高级训练营
)

// 高级训练营配置 type: 1加成属性 2开启功能 3增加出战人数
const (
	trainingExpertTypeAttr   int32 = 1
	trainingExpertTypeOpen   int32 = 2
	trainingExpertTypePeople int32 = 3
)

// getTrainingCampEntity ports TrainingCampService.getEntity/createWhenNull:
// loads the player's training_camp row, inserting a default one (daily_time =
// now) when missing.
func (s *Service) getTrainingCampEntity(ctx context.Context, pid int64) (*store.TrainingCamp, error) {
	tc, err := s.trainingCamp.Get(ctx, pid)
	if err != nil {
		return nil, err
	}
	if tc != nil {
		return tc, nil
	}
	tc = &store.TrainingCamp{Pid: pid, DailyTime: time.Now()}
	if err := s.trainingCamp.Insert(ctx, tc); err != nil {
		if store.IsDuplicateKey(err) {
			return s.trainingCamp.Get(ctx, pid)
		}
		return nil, err
	}
	return tc, nil
}

func (s *Service) troopInitNum() int32 {
	return int32(s.tables.BattleConst.Int("troop_init_num"))
}

// getMaxTroopNum ports TrainingCampService.getMaxTroopNum:
// max_peoples + battleConst.troop_init_num.
func (s *Service) getMaxTroopNum(ctx context.Context, pid int64) (int32, error) {
	tc, err := s.getTrainingCampEntity(ctx, pid)
	if err != nil {
		return 0, err
	}
	return tc.MaxPeoples + s.troopInitNum(), nil
}

// trainingCampAttrSystem ports TrainingCampAttrService (FightingScope.
// TRAINING_CAMP): general/expert training camp attrs contribute to troop attr.
type trainingCampAttrSystem struct{}

func (trainingCampAttrSystem) scope() fightingScope { return scopeTrainingCamp }

func (trainingCampAttrSystem) calculateAttr(context.Context, *Service, *store.Hero, *pb.PbBattleAttr) {
}

func (trainingCampAttrSystem) calculateTroopAttr(ctx context.Context, s *Service, playerID int64, out *pb.PbBattleAttr) {
	tc, err := s.getTrainingCampEntity(ctx, playerID)
	if err != nil {
		slog.Error("training camp troop attr: load failed", "playerID", playerID, "err", err)
		return
	}
	// 普通训练营
	if cfg := s.tables.TrainingGeneralCamp.Get(tc.Level); cfg != nil {
		battleAttrAddKeyvs(out, cfg.LevelAttr)
	}
	// 高级训练营
	if cfg := s.tables.TrainingExpertCamp.Get(tc.ExpertLevel); cfg != nil && cfg.HasLevelAttr {
		battleAttrAddKeyvs(out, cfg.LevelAttr)
	}
	// 对基础属性进行结算
	settleBaseAttr(out)
}

// PushTrainingCamp ports TrainingCampHandler.pushInfo: TrainingCampInfoResponse
// (900001, DETAIL).
func (s *Service) PushTrainingCamp(ctx context.Context, playerID int64) (proto.Message, error) {
	tc, err := s.getTrainingCampEntity(ctx, playerID)
	if err != nil {
		return nil, err
	}
	return &pb.TrainingCampInfoResponse{
		TrainLevel:       tc.Level,
		ExpertTrainLevel: tc.ExpertLevel,
		MaxPeoples:       tc.MaxPeoples + s.troopInitNum(),
	}, nil
}

// TrainingCampActivate ports TrainingCampHandler.activate (900002):
// activates one general (1) or expert (2) training camp talent level.
func (s *Service) TrainingCampActivate(ctx context.Context, pid int64, campType int32) (*pb.TrainingCampActivateTalentResponse, error) {
	tc, err := s.getTrainingCampEntity(ctx, pid)
	if err != nil {
		return nil, err
	}
	switch campType {
	case TrainingCampTypeGeneral:
		// GeneralTrainingCamp.handle
		cfg := s.tables.TrainingGeneralCamp.Get(tc.Level + 1)
		if cfg == nil {
			return nil, bizerr.New(bizerr.DesignNotFound)
		}
		player, err := s.players.GetByID(ctx, pid)
		if err != nil {
			return nil, err
		}
		if player == nil {
			return nil, bizerr.New(bizerr.PlayerNotExist, fmt.Sprint(pid))
		}
		if player.Level < cfg.Level {
			return nil, bizerr.New(bizerr.LevelNotEnough)
		}
		if _, err := s.ThingCost(ctx, pid, cfg.CostThing, NoticeSilent); err != nil {
			return nil, err
		}
		tc.Level++
		if err := s.trainingCamp.Update(ctx, tc); err != nil {
			return nil, err
		}
	case TrainingCampTypeExpert:
		// ExpertTrainingCamp.handle
		cfg := s.tables.TrainingExpertCamp.Get(tc.ExpertLevel + 1)
		if cfg == nil {
			return nil, bizerr.New(bizerr.DesignNotFound)
		}
		player, err := s.players.GetByID(ctx, pid)
		if err != nil {
			return nil, err
		}
		if player == nil {
			return nil, bizerr.New(bizerr.PlayerNotExist, fmt.Sprint(pid))
		}
		if player.Level < cfg.Level {
			return nil, bizerr.New(bizerr.LevelNotEnough)
		}
		if _, err := s.ThingCost(ctx, pid, cfg.CostThing, NoticeSilent); err != nil {
			return nil, err
		}
		tc.ExpertLevel++
		// 1加成属性 2开启功能 3增加出战人数
		if cfg.Type == trainingExpertTypePeople {
			// 每次升级类型3的高级训练营都重新计算出战人数
			var peopleNum int32
			for _, tempCfg := range s.tables.TrainingExpertCamp.All() {
				if tempCfg.Type != trainingExpertTypePeople {
					continue
				}
				if tc.ExpertLevel >= tempCfg.ID {
					peopleNum += tempCfg.Num
				}
			}
			tc.MaxPeoples = peopleNum
		}
		if err := s.trainingCamp.Update(ctx, tc); err != nil {
			return nil, err
		}
		if cfg.Type == trainingExpertTypeOpen {
			s.checkAndPushNewFunctions(ctx, pid)
		}
	default:
		// Java: TrainingCampType.valueOf 返回 null 后 NPE
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	// 刷新属性
	if err := s.calculateAllHeroAttr(ctx, pid, GameCauseCampActivateTalent); err != nil {
		return nil, err
	}
	// 训练营升级事件: TRAININGCAMP_UP_LEVEL + TROOP_NUM
	s.emitTaskChanges(ctx, pid, []taskChange{
		taskChangeOfDefault(TaskTrainingCampUpLevel),
		taskChangeOfDefault(TaskTroopNum),
	})
	return &pb.TrainingCampActivateTalentResponse{
		TrainLevel:       tc.Level,
		ExpertTrainLevel: tc.ExpertLevel,
		MaxPeoples:       tc.MaxPeoples + s.troopInitNum(),
	}, nil
}
