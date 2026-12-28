package game

import (
	"context"
	"log/slog"

	pb "github.com/YaoQiFeng-96/blyx-go/gen/pb"
	"github.com/YaoQiFeng-96/blyx-go/internal/bizerr"
	"github.com/YaoQiFeng-96/blyx-go/internal/design"
	"github.com/YaoQiFeng-96/blyx-go/internal/eventbus"
	"github.com/YaoQiFeng-96/blyx-go/internal/store"
)

// rankTypeHeroRecruit is RankType.HERO_RECRUIT.activityId.
const chongBangHeroRecruitActivityID int32 = 1008101

// getChongBangEntity ports ChongBangService.getEntity: lazy insert with the
// active template name, then reset turns/score when the promotion control
// turns changed.
func (s *Service) getChongBangEntity(ctx context.Context, pid int64, typeID int32) (*store.ChongBangEntity, error) {
	row, err := s.chongBang.GetByKeys(ctx, pid, typeID)
	if err != nil {
		return nil, err
	}
	if row == nil {
		tmpl := s.tables.ActiveTemplate.Get(typeID)
		if tmpl == nil {
			return nil, bizerr.New(bizerr.DesignNotFound)
		}
		row = &store.ChongBangEntity{
			Pid:      pid,
			TypeID:   typeID,
			TypeName: tmpl.Name,
		}
		if err := s.chongBang.Insert(ctx, row); err != nil {
			if !store.IsDuplicateKey(err) {
				return nil, err
			}
			row, err = s.chongBang.GetByKeys(ctx, pid, typeID)
			if err != nil {
				return nil, err
			}
			if row == nil {
				return nil, bizerr.New(bizerr.RequestFailed)
			}
		}
	}
	control, err := s.promotionControls.GetByServerType(ctx, int32(s.cfg.GameServerID), typeID)
	if err != nil {
		return nil, err
	}
	if control == nil {
		return nil, bizerr.New(bizerr.RequestFailed)
	}
	if row.Turns != control.Turns {
		row.Turns = control.Turns
		row.Score = 0
		if err := s.chongBang.Update(ctx, row); err != nil {
			return nil, err
		}
	}
	return row, nil
}

// ChongBangRewardPreview ports ChongBangHandler.rewardPreview (2100801).
func (s *Service) ChongBangRewardPreview(ctx context.Context, typeID int32) (*pb.ChongBangRewardPreviewResponse, error) {
	resp := &pb.ChongBangRewardPreviewResponse{TypeId: typeID}
	for _, cfg := range s.tables.ActiveRankRewards.FindInActiveIdCollector(typeID) {
		resp.Rewards = append(resp.Rewards, &pb.PbChongBangReward{
			RankUp:   cfg.RankUp,
			RankDown: cfg.RankDown,
			Items:    buildPbItemList(cfg.Rewards),
		})
	}
	return resp, nil
}

// registerChongBangEvents wires ChongBangService.listen(RecruitNumEvent) and
// HeroRecruitRankService.listen(HeroRecruitRankEvent).
func (s *Service) registerChongBangEvents() {
	eventbus.Subscribe(s.events, func(ctx context.Context, e RecruitNumEvent) {
		typeID := chongBangHeroRecruitActivityID
		control, err := s.promotionControls.GetByServerType(ctx, int32(s.cfg.GameServerID), typeID)
		if err != nil {
			slog.Error("chong bang load control failed", "playerID", e.PlayerID, "typeId", typeID, "err", err)
			return
		}
		if control == nil || control.Stage != PromotionStageRUNNING {
			return
		}
		row, err := s.getChongBangEntity(ctx, e.PlayerID, typeID)
		if err != nil {
			slog.Error("chong bang load entity failed", "playerID", e.PlayerID, "typeId", typeID, "err", err)
			return
		}
		row.Score++
		if err := s.chongBang.Update(ctx, row); err != nil {
			slog.Error("chong bang update score failed", "playerID", e.PlayerID, "typeId", typeID, "err", err)
			return
		}
		eventbus.Post(ctx, s.events, HeroRecruitRankEvent{PlayerID: e.PlayerID, TypeID: typeID})
	})
	eventbus.Subscribe(s.events, func(ctx context.Context, e HeroRecruitRankEvent) {
		row, err := s.getChongBangEntity(ctx, e.PlayerID, chongBangHeroRecruitActivityID)
		if err != nil {
			slog.Error("hero recruit rank load entity failed", "playerID", e.PlayerID, "err", err)
			return
		}
		if err := s.updateRank(ctx, 8, row.Pid, row.Score, 0); err != nil {
			slog.Error("hero recruit rank update failed", "playerID", e.PlayerID, "err", err)
		}
	})
}

// clearRankAndDb ports AbstractRankService.clearRankAndDb: delete the rankers
// currently held by the top list from DB and clear the list.
func (s *Service) clearRankAndDb(ctx context.Context, typ int32) error {
	s.rankMu.Lock()
	defer s.rankMu.Unlock()
	top, err := s.rankTop(ctx, typ)
	if err != nil {
		return err
	}
	rankers := top.all()
	if len(rankers) > 0 {
		ids := make([]string, 0, len(rankers))
		for _, r := range rankers {
			ids = append(ids, r.ID)
		}
		if err := s.rankers.DeleteByIDs(ctx, ids); err != nil {
			return err
		}
	}
	top.clear()
	return nil
}

// chongBangPromotionService ports ChongBangPromotionService (logic 1008).
type chongBangPromotionService struct{}

func (chongBangPromotionService) promotionLogicType() int32 { return PromotionLogicChongBang }

func chongBangPromotionParams(tmpl *design.ActiveTemplateRow) (typ, rankType, mailID int32, ok bool) {
	if tmpl == nil || len(tmpl.OpenParams) < 3 {
		return 0, 0, 0, false
	}
	return tmpl.OpenParams[0], tmpl.OpenParams[1], tmpl.OpenParams[2], true
}

func (chongBangPromotionService) whenStart(ctx context.Context, s *Service, control *store.PromotionControl) error {
	tmpl := s.tables.ActiveTemplate.Get(control.TypeID)
	if tmpl == nil {
		return bizerr.New(bizerr.DesignNotFound)
	}
	typ, rankType, _, ok := chongBangPromotionParams(tmpl)
	if !ok {
		return bizerr.New(bizerr.ErrorParam)
	}
	if typ != 2 {
		return nil
	}
	rt, found := findRankType(rankType)
	if !found || !rankServiceRegistered(rt.value) {
		return nil
	}
	return s.clearRankAndDb(ctx, rt.value)
}

func (chongBangPromotionService) whenStill(_ context.Context, _ *Service, _ *store.PromotionControl) error {
	return nil
}

func (chongBangPromotionService) whenEnd(ctx context.Context, s *Service, control *store.PromotionControl) error {
	tmpl := s.tables.ActiveTemplate.Get(control.TypeID)
	if tmpl == nil {
		return bizerr.New(bizerr.DesignNotFound)
	}
	_, rankType, mailID, ok := chongBangPromotionParams(tmpl)
	if !ok {
		return bizerr.New(bizerr.ErrorParam)
	}
	rt, found := findRankType(rankType)
	if !found || !rankServiceRegistered(rt.value) {
		return nil
	}
	s.rankMu.Lock()
	top, err := s.rankTop(ctx, rt.value)
	if err != nil {
		s.rankMu.Unlock()
		return err
	}
	rankList := top.all()
	s.rankMu.Unlock()
	var mails []*store.Mail
	for i, ranker := range rankList {
		rank := int32(i + 1)
		rewardCfg, ok := s.tables.ActiveRankRewards.GetRankReward(control.TypeID, rank)
		if !ok {
			return bizerr.New(bizerr.DesignNotFound)
		}
		mail, err := s.newMail(ctx, ranker.EntityID, mailID, mailArgsOf(), mailArgsOf(rank), rewardCfg.Rewards, GameCauseKFCBRankReward)
		if err != nil {
			return err
		}
		mails = append(mails, mail)
	}
	return s.sendMails(ctx, mails, NoticeNormal)
}

func (chongBangPromotionService) handlePromotionEnd(_ context.Context, _ *Service, _ int64, _ *store.PromotionControl) error {
	return nil
}

func (chongBangPromotionService) showLoginRedPoint(_ context.Context, _ *Service, _ int64, _ int32) (bool, error) {
	return false, nil
}
