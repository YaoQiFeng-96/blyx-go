package game

import (
	"context"
	"fmt"
	"log/slog"
	"strconv"
	"time"

	"google.golang.org/protobuf/proto"

	pb "github.com/YaoQiFeng-96/blyx-go/gen/pb"
	"github.com/YaoQiFeng-96/blyx-go/internal/bizerr"
	"github.com/YaoQiFeng-96/blyx-go/internal/design"
	"github.com/YaoQiFeng-96/blyx-go/internal/store"
)

// PromotionLogicType values ported from module.promotion.constant.PromotionLogicType.
const (
	PromotionLogicZhanLingExp  int32 = 1001
	PromotionLogicZhanLingGoal int32 = 1002
	PromotionLogicChongBang    int32 = 1008
	PromotionLogicZhiGou       int32 = 1009
	PromotionLogicHuoDong      int32 = 1010
	PromotionLogicMeiRi        int32 = 1011
)

// PromotionStage string values stored in promotion_control.stage.
const (
	PromotionStageIDLE    = "IDLE"
	PromotionStageRUNNING = "RUNNING"
	PromotionStageSTILL   = "STILL"
	PromotionStageEND     = "END"
	PromotionStageSTOP    = "STOP"
)

func promotionStageValue(stage string) int32 {
	switch stage {
	case PromotionStageIDLE:
		return 0
	case PromotionStageRUNNING:
		return 1
	case PromotionStageSTILL:
		return 2
	case PromotionStageEND:
		return 3
	case PromotionStageSTOP:
		return 4
	default:
		return 0
	}
}

// promotionLogicService ports PromotionLogicService plus its abstract hooks.
type promotionLogicService interface {
	promotionLogicType() int32
	whenStart(ctx context.Context, s *Service, control *store.PromotionControl) error
	whenStill(ctx context.Context, s *Service, control *store.PromotionControl) error
	whenEnd(ctx context.Context, s *Service, control *store.PromotionControl) error
	handlePromotionEnd(ctx context.Context, s *Service, playerID int64, control *store.PromotionControl) error
	showLoginRedPoint(ctx context.Context, s *Service, playerID int64, typeID int32) (bool, error)
}

func (s *Service) registerPromotionLogics() {
	s.promotionLogics = map[int32]promotionLogicService{
		PromotionLogicZhanLingExp:  zhanLingExpPromotionService{},
		PromotionLogicZhanLingGoal: zhanLingGoalPromotionService{},
		PromotionLogicChongBang:    chongBangPromotionService{},
		PromotionLogicZhiGou:       zhiGouPromotionService{},
		PromotionLogicHuoDong:      huoDongMuBiaoPromotionService{},
		PromotionLogicMeiRi:        meiRiChongZhiPromotionService{},
	}
}

// promotionWhenInit ports PromotionLogicService.whenInit.
func (s *Service) promotionWhenInit(ctx context.Context, tmpl *design.ActiveTemplateRow) *store.PromotionControl {
	si, err := s.mainServerInfo(ctx)
	if err != nil {
		slog.Error("promotion whenInit get serverInfo failed", "err", err)
		return nil
	}
	now := time.Now()
	openOTime := theDayOTime(si.OpenTime)
	control := &store.PromotionControl{
		LogicType: tmpl.LogicType,
		TypeID:    tmpl.ID,
		Name:      tmpl.Name,
		Stage:     PromotionStageIDLE,
		ServerID:  int32(s.cfg.GameServerID),
	}
	switch tmpl.OpType {
	case 1:
		control.ConfigID = 0
		control.Turns = 1
		control.StartTime = openOTime.AddDate(0, 0, int(tmpl.OpenDay)-1)
		control.StillTime = control.StartTime.AddDate(0, 0, int(tmpl.OpenDuration))
		control.EndTime = control.StillTime
		control.NextTime = control.StillTime
	case 2:
		firstOpenOTime := openOTime.AddDate(0, 0, int(tmpl.OpenDay)-1)
		if len(tmpl.OpenPeriod) < 2 {
			control.Terminate = true
			return control
		}
		openDuration := int(tmpl.OpenPeriod[0])
		openGap := int(tmpl.OpenPeriod[1])
		nowOTime := theDayOTime(now)
		var targetTime time.Time
		for i := 0; i < 10000; i++ {
			targetTime = firstOpenOTime.AddDate(0, 0, i*(openDuration+openGap)).Add(time.Minute)
			if targetTime.After(nowOTime) {
				break
			}
		}
		control.ConfigID = 0
		control.Turns = 1
		control.StartTime = targetTime
		control.StillTime = control.StartTime.AddDate(0, 0, openDuration)
		control.EndTime = control.StillTime
		control.NextTime = control.EndTime.AddDate(0, 0, openGap)
	default:
		control.Terminate = true
	}
	return control
}

// InitPromotions ports PromotionControlService.initPromotions (startup and
// ServerOpenEvent). Missing logic services are skipped with an error log.
func (s *Service) InitPromotions(ctx context.Context) error {
	si, err := s.mainServerInfo(ctx)
	if err != nil {
		return err
	}
	if !si.Opened {
		return nil
	}
	all, err := s.promotionControls.GetAll(ctx)
	if err != nil {
		return err
	}
	serverControls := map[int32]map[int32]bool{}
	for _, c := range all {
		if serverControls[c.ServerID] == nil {
			serverControls[c.ServerID] = map[int32]bool{}
		}
		serverControls[c.ServerID][c.TypeID] = true
	}
	serverID := int32(s.cfg.GameServerID)
	for _, tmpl := range s.tables.ActiveTemplate.All() {
		if serverControls[serverID][tmpl.ID] {
			continue
		}
		if s.promotionLogics[tmpl.LogicType] == nil {
			slog.Error(fmt.Sprintf("未找到逻辑类型为%d的活动实现", tmpl.LogicType))
			continue
		}
		control := s.promotionWhenInit(ctx, tmpl)
		if control == nil {
			continue
		}
		if err := s.promotionControls.Insert(ctx, control); err != nil {
			slog.Error("insert promotion control failed", "typeId", tmpl.ID, "err", err)
			continue
		}
	}
	return nil
}

// promotionWhenNext ports the base PromotionLogicService.whenNext.
func (s *Service) promotionWhenNext(ctx context.Context, control *store.PromotionControl) {
	tmpl := s.tables.ActiveTemplate.Get(control.TypeID)
	if tmpl == nil {
		return
	}
	switch tmpl.OpType {
	case 1:
		control.Terminate = true
	case 2:
		if len(tmpl.OpenPeriod) < 2 {
			control.Terminate = true
			return
		}
		openDuration := int(tmpl.OpenPeriod[0])
		openGap := int(tmpl.OpenPeriod[1])
		targetTime := time.Now()
		control.Turns++
		control.StartTime = targetTime
		control.StillTime = control.StartTime.AddDate(0, 0, openDuration)
		control.EndTime = control.StillTime
		control.NextTime = control.EndTime.AddDate(0, 0, openGap)
	default:
		control.Terminate = true
	}
}

func (s *Service) promotionCheckStart(ctx context.Context, control *store.PromotionControl, svc promotionLogicService, now time.Time) {
	if control.Stage != PromotionStageIDLE {
		return
	}
	if now.Before(control.StartTime) {
		return
	}
	tmpl := s.tables.ActiveTemplate.Get(control.TypeID)
	if tmpl == nil {
		slog.Error("promotion checkStart missing active template", "typeId", control.TypeID)
		return
	}
	if tmpl.Status == 1 {
		control.Stage = PromotionStageRUNNING
		slog.Info(fmt.Sprintf("活动%d-%s执行whenStart", control.TypeID, control.Name))
		if err := svc.whenStart(ctx, s, control); err != nil {
			slog.Error(fmt.Sprintf("活动%d-%s执行whenStart中发生异常", control.TypeID, control.Name), "err", err)
		}
	} else {
		control.Stage = PromotionStageSTOP
		slog.Info(fmt.Sprintf("活动%d-%s执行已暂停本轮", control.TypeID, control.Name))
	}
	if err := s.promotionControls.Update(ctx, control); err != nil {
		slog.Error("promotion checkStart update failed", "typeId", control.TypeID, "err", err)
	}
}

func (s *Service) promotionCheckStill(ctx context.Context, control *store.PromotionControl, svc promotionLogicService, now time.Time) {
	if control.Stage != PromotionStageRUNNING {
		return
	}
	if now.Before(control.StillTime) {
		return
	}
	control.Stage = PromotionStageSTILL
	slog.Info(fmt.Sprintf("活动%d-%s执行whenStill逻辑", control.TypeID, control.Name))
	if err := svc.whenStill(ctx, s, control); err != nil {
		slog.Error(fmt.Sprintf("活动%d-%s执行whenStill中发生异常", control.TypeID, control.Name), "err", err)
	}
	if err := s.promotionControls.Update(ctx, control); err != nil {
		slog.Error("promotion checkStill update failed", "typeId", control.TypeID, "err", err)
	}
}

func (s *Service) promotionCheckEnd(ctx context.Context, control *store.PromotionControl, svc promotionLogicService, now time.Time) {
	if control.Stage != PromotionStageSTILL {
		return
	}
	if now.Before(control.EndTime) {
		return
	}
	control.Stage = PromotionStageEND
	control.SettleTurns = control.Turns
	control.Turns++
	slog.Info(fmt.Sprintf("活动%d-%s执行whenEnd逻辑", control.TypeID, control.Name))
	endErr := svc.whenEnd(ctx, s, control)
	if endErr != nil {
		slog.Error(fmt.Sprintf("活动%d-%s执行whenEnd中发生异常", control.TypeID, control.Name), "err", endErr)
	} else if s.onlineLister != nil {
		for _, pid := range s.onlineLister() {
			player, err := s.players.GetByID(ctx, pid)
			if err != nil || player == nil {
				continue
			}
			if player.ServerID != control.ServerID {
				continue
			}
			if err := svc.handlePromotionEnd(ctx, s, pid, control); err != nil {
				slog.Error(fmt.Sprintf("活动%d-%s处理玩家%d结束逻辑发生异常", control.TypeID, control.Name, pid), "err", err)
			}
		}
	}
	if err := s.promotionControls.Update(ctx, control); err != nil {
		slog.Error("promotion checkEnd update failed", "typeId", control.TypeID, "err", err)
	}
}

func (s *Service) promotionCheckNext(ctx context.Context, control *store.PromotionControl, svc promotionLogicService, now time.Time) {
	if control.Stage != PromotionStageEND {
		return
	}
	if now.Before(control.NextTime) {
		return
	}
	control.Stage = PromotionStageIDLE
	slog.Info(fmt.Sprintf("活动%d-%s执行whenNext逻辑", control.TypeID, control.Name))
	s.promotionWhenNext(ctx, control)
	if err := s.promotionControls.Update(ctx, control); err != nil {
		slog.Error("promotion checkNext update failed", "typeId", control.TypeID, "err", err)
	}
}

func (s *Service) promotionCheckStop(ctx context.Context, control *store.PromotionControl, svc promotionLogicService, now time.Time) {
	if control.Stage != PromotionStageSTOP {
		return
	}
	if now.Before(control.NextTime) {
		return
	}
	control.Stage = PromotionStageIDLE
	slog.Info(fmt.Sprintf("活动%d-%s执行从STOP状态执行whenNext逻辑", control.TypeID, control.Name))
	s.promotionWhenNext(ctx, control)
	if err := s.promotionControls.Update(ctx, control); err != nil {
		slog.Error("promotion checkStop update failed", "typeId", control.TypeID, "err", err)
	}
}

// RunPromotionSchedule ports PromotionControlService.runInSchedule (Java
// PromotionTimer loop).
func (s *Service) RunPromotionSchedule(ctx context.Context) {
	all, err := s.promotionControls.GetAll(ctx)
	if err != nil {
		slog.Error("promotion schedule load controls failed", "err", err)
		return
	}
	for _, control := range all {
		svc := s.promotionLogics[control.LogicType]
		if svc == nil {
			continue
		}
		if control.Terminate {
			// Faithful Java quirk: `return` stops processing all remaining controls.
			return
		}
		now := time.Now()
		s.promotionCheckStart(ctx, control, svc, now)
		s.promotionCheckStill(ctx, control, svc, now)
		s.promotionCheckEnd(ctx, control, svc, now)
		s.promotionCheckNext(ctx, control, svc, now)
		s.promotionCheckStop(ctx, control, svc, now)
	}
}

// promotionIsRunning ports PromotionControlService.isRunning.
func (s *Service) promotionIsRunning(ctx context.Context, serverID, typeID int32) (bool, error) {
	control, err := s.promotionControls.GetByServerType(ctx, serverID, typeID)
	if err != nil {
		return false, err
	}
	if control == nil {
		return false, nil
	}
	now := time.Now()
	return now.After(control.StartTime) && now.Before(control.StillTime) && control.Stage == PromotionStageRUNNING, nil
}

// assertPromotionRunning ports PromotionControlService.assertRunning.
func (s *Service) assertPromotionRunning(ctx context.Context, serverID, typeID int32) error {
	ok, err := s.promotionIsRunning(ctx, serverID, typeID)
	if err != nil {
		return err
	}
	if !ok {
		return bizerr.New(bizerr.PromotionNotRunning, strconv.Itoa(int(typeID)))
	}
	return nil
}

// promotionIsOpening ports PromotionControlService.isOpening: now strictly
// between start_time and end_time regardless of stage.
func (s *Service) promotionIsOpening(ctx context.Context, serverID, typeID int32) (bool, error) {
	control, err := s.promotionControls.GetByServerType(ctx, serverID, typeID)
	if err != nil {
		return false, err
	}
	if control == nil {
		return false, nil
	}
	now := time.Now()
	return now.After(control.StartTime) && now.Before(control.EndTime), nil
}

// assertPromotionOpening ports PromotionControlService.assertOpening.
func (s *Service) assertPromotionOpening(ctx context.Context, serverID, typeID int32) error {
	ok, err := s.promotionIsOpening(ctx, serverID, typeID)
	if err != nil {
		return err
	}
	if !ok {
		return bizerr.New(bizerr.PromotionNotOpening, strconv.Itoa(int(typeID)))
	}
	return nil
}

// PushPromotion ports PromotionHandler.pushInfo (DETAIL push 2100001).
func (s *Service) PushPromotion(ctx context.Context, playerID int64) (proto.Message, error) {
	player, err := s.players.GetByID(ctx, playerID)
	if err != nil {
		return nil, err
	}
	resp := &pb.PromotionInfoResponse{}
	if player == nil {
		return resp, nil
	}
	controls, err := s.promotionControls.ListByServerID(ctx, player.ServerID)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	for _, control := range controls {
		if now.Before(control.StartTime) || now.After(control.EndTime) {
			continue
		}
		tmpl := s.tables.ActiveTemplate.Get(control.TypeID)
		if tmpl == nil || player.Level < tmpl.MinLevel {
			continue
		}
		if s.cfg != nil && s.cfg.GameArraignType && player.LoginDeviceType == "IOS" && tmpl.Hide == 1 {
			continue
		}
		redPoint := false
		if svc := s.promotionLogics[control.LogicType]; svc != nil {
			rp, err := svc.showLoginRedPoint(ctx, s, playerID, control.TypeID)
			if err != nil {
				return nil, err
			}
			redPoint = rp
		}
		resp.PromotionControls = append(resp.PromotionControls, &pb.PbPromotionControl{
			Stage:     promotionStageValue(control.Stage),
			TypeId:    control.TypeID,
			StartTime: control.StartTime.UnixMilli(),
			StillTime: control.StillTime.UnixMilli(),
			EndTime:   control.EndTime.UnixMilli(),
			RedPoint:  redPoint,
		})
	}
	return resp, nil
}
