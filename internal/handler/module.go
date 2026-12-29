package handler

import (
	"context"

	"google.golang.org/protobuf/proto"

	pb "github.com/YaoQiFeng-96/blyx-go/gen/pb"
	"github.com/YaoQiFeng-96/blyx-go/internal/game"
)

// RegisterModules registers the handlers of the migrated gameplay modules.
func RegisterModules(r *Registry, svc *game.Service) {
	// FormationHandler.save (1000003)
	r.Register(&pb.FormationSaveRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.FormationSaveRequest)
		f, err := svc.SaveFormation(context.Background(), ctx.Sess.PlayerID(), req.GetType(), req.GetMainHero(), req.GetPosList())
		if err != nil {
			return nil, err
		}
		return &pb.FormationSaveResponse{Formation: f}, nil
	})

	// OpenFunctionHandler.finishGuide (1100003)
	r.Register(&pb.FinishGuideRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.FinishGuideRequest)
		g, err := svc.FinishGuide(context.Background(), ctx.Sess.PlayerID(), req.GetGroup(), req.GetStep())
		if err != nil {
			return nil, err
		}
		return &pb.FinishGuideResponse{Guide: g}, nil
	})

	// HeroHandler.levelUp (700002)
	r.Register(&pb.HeroLevelUpRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.HeroLevelUpRequest)
		hero, err := svc.LevelUpHero(context.Background(), ctx.Sess.PlayerID(), req.GetIdentity())
		if err != nil {
			return nil, err
		}
		return &pb.HeroLevelUpResponse{Hero: hero}, nil
	})

	// HeroHandler.awaken (700004)
	r.Register(&pb.HeroAwakenRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.HeroAwakenRequest)
		hero, err := svc.AwakenHero(context.Background(), ctx.Sess.PlayerID(), req.GetIdentity(), req.GetItems())
		if err != nil {
			return nil, err
		}
		return &pb.HeroAwakenResponse{Hero: hero}, nil
	})

	// HomeHandler.activate (1500002)
	r.Register(&pb.HomeBuildingActivateRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.HomeBuildingActivateRequest)
		b, storeLv, producer, err := svc.HomeActivate(context.Background(), ctx.Sess.PlayerID(), req.GetBuildingId())
		if err != nil {
			return nil, err
		}
		return &pb.HomeBuildingActivateResponse{Building: b, StoreLv: storeLv, Producer: producer}, nil
	})

	// HomeHandler.levelUp (1500003)
	r.Register(&pb.HomeProducerLevelUpRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.HomeProducerLevelUpRequest)
		p, err := svc.HomeProducerLevelUp(context.Background(), ctx.Sess.PlayerID(), req.GetBuildingId())
		if err != nil {
			return nil, err
		}
		return &pb.HomeProducerLevelUpResponse{Producer: p}, nil
	})

	// HomeHandler.take (1500004)
	r.Register(&pb.HomeTakeProduceRewardRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.HomeTakeProduceRewardRequest)
		p, err := svc.HomeTake(context.Background(), ctx.Sess.PlayerID(), req.GetBuildingId())
		if err != nil {
			return nil, err
		}
		return &pb.HomeTakeProduceRewardResponse{Producer: p}, nil
	})

	// ---------- BattleHandler ----------

	// enterBattle (300001)
	r.Register(&pb.EnterBattleRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.EnterBattleRequest)
		return svc.EnterBattle(context.Background(), ctx.Sess.PlayerID(), req)
	})
	// enterZone (300002)
	r.Register(&pb.EnterZoneRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.EnterZoneRequest)
		return svc.EnterZone(context.Background(), ctx.Sess.PlayerID(), req.GetZoneId())
	})
	// zoneInfo (300003)
	r.Register(&pb.ZoneInfoRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.ZoneInfoRequest)
		return svc.ZoneInfo(context.Background(), ctx.Sess.PlayerID(), req.GetZoneId())
	})
	// revive (300006)
	r.Register(&pb.BattleReviveRequest{}, true, func(ctx *Context) (proto.Message, error) {
		return svc.BattleRevive(context.Background(), ctx.Sess.PlayerID())
	})
	// giveUp (300007)
	r.Register(&pb.BattleGiveUpRequest{}, true, func(ctx *Context) (proto.Message, error) {
		return svc.BattleGiveUp(context.Background(), ctx.Sess.PlayerID())
	})
	// killSprite (300008)
	r.Register(&pb.BattleKillSpriteRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.BattleKillSpriteRequest)
		return svc.BattleKillSprite(context.Background(), ctx.Sess.PlayerID(), req)
	})
	// syncKillMonster (300009)
	r.Register(&pb.BattleSyncKillMonsterRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.BattleSyncKillMonsterRequest)
		return svc.BattleSyncKillMonster(context.Background(), ctx.Sess.PlayerID(), req)
	})
	// rebornSprite (300011)
	r.Register(&pb.BattleRebornSpriteRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.BattleRebornSpriteRequest)
		return svc.BattleRebornSprite(context.Background(), ctx.Sess.PlayerID(), req)
	})
	// settle (300012)
	r.Register(&pb.BattleSettleRequest{}, true, func(ctx *Context) (proto.Message, error) {
		return svc.BattleSettle(context.Background(), ctx.Sess.PlayerID())
	})
	// switchHero (300101)
	r.Register(&pb.SwitchBattleHeroRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.SwitchBattleHeroRequest)
		return svc.SwitchBattleHero(context.Background(), ctx.Sess.PlayerID(), req)
	})

	// ---------- MainlineHandler ----------

	// fogOpen (400004)
	r.Register(&pb.MainlineFogOpenRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.MainlineFogOpenRequest)
		return svc.MainlineFogOpen(context.Background(), ctx.Sess.PlayerID(), req.GetFogId())
	})
	// teleportOpen (400005)
	r.Register(&pb.MainlineTeleportOpenRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.MainlineTeleportOpenRequest)
		return svc.MainlineTeleportOpen(context.Background(), ctx.Sess.PlayerID(), req.GetTeleportId())
	})
	// npcOpen (400006)
	r.Register(&pb.MainlineNpcOpenRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.MainlineNpcOpenRequest)
		return svc.MainlineNpcOpen(context.Background(), ctx.Sess.PlayerID(), req.GetNpcId())
	})
	// setPortal (400007)
	r.Register(&pb.MainlineSetPortalRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.MainlineSetPortalRequest)
		return svc.MainlineSetPortal(context.Background(), ctx.Sess.PlayerID(), req.GetPortalX(), req.GetPortalY())
	})
	// usePortal (400008)
	r.Register(&pb.MainlineUsePortalRequest{}, true, func(ctx *Context) (proto.Message, error) {
		return svc.MainlineUsePortal(context.Background(), ctx.Sess.PlayerID())
	})
	// harvest (400010)
	r.Register(&pb.MainlineHarvestRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.MainlineHarvestRequest)
		return svc.MainlineHarvest(context.Background(), ctx.Sess.PlayerID(), req.GetZoneId(), req.GetHarvestId())
	})
	// taskReward (400011)
	r.Register(&pb.MainlineTaskRewardRequest{}, true, func(ctx *Context) (proto.Message, error) {
		return svc.MainlineTaskReward(context.Background(), ctx.Sess.PlayerID())
	})
	// boxInfo (400013)
	r.Register(&pb.MainlineBoxInfoRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.MainlineBoxInfoRequest)
		return svc.MainlineBoxInfo(context.Background(), ctx.Sess.PlayerID(), req.GetBoxType())
	})
	// takeBox (400014)
	r.Register(&pb.MainlineTakeBoxRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.MainlineTakeBoxRequest)
		return svc.MainlineTakeBox(context.Background(), ctx.Sess.PlayerID(), req.GetBoxType(), req.GetWatchAd())
	})
	// refreshBox (400015)
	r.Register(&pb.MainlineRefreshBoxRequest{}, true, func(ctx *Context) (proto.Message, error) {
		return svc.MainlineRefreshBox(context.Background(), ctx.Sess.PlayerID())
	})
	// startCamp (400016)
	r.Register(&pb.MainlineStartCampRequest{}, true, func(ctx *Context) (proto.Message, error) {
		return svc.MainlineStartCamp(context.Background(), ctx.Sess.PlayerID())
	})
	// endCamp (400017)
	r.Register(&pb.MainlineEndCampRequest{}, true, func(ctx *Context) (proto.Message, error) {
		return svc.MainlineEndCamp(context.Background(), ctx.Sess.PlayerID())
	})
	// challengeBoss (400018)
	r.Register(&pb.MainlineChallengeBossRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.MainlineChallengeBossRequest)
		return svc.MainlineChallengeBoss(context.Background(), ctx.Sess.PlayerID(), req.GetBossId())
	})
	// openCampAdv (400019)
	r.Register(&pb.MainlineOpenCampAdvRequest{}, true, func(ctx *Context) (proto.Message, error) {
		return svc.MainlineOpenCampAdv(context.Background(), ctx.Sess.PlayerID())
	})
	// killNum (400020)
	r.Register(&pb.MainlineKillMonsterNumRequest{}, true, func(ctx *Context) (proto.Message, error) {
		return svc.MainlineKillNum(context.Background(), ctx.Sess.PlayerID())
	})
	// takeHangReward (400022)
	r.Register(&pb.MainlineTakeHangRewardRequest{}, true, func(ctx *Context) (proto.Message, error) {
		return svc.MainlineTakeHangReward(context.Background(), ctx.Sess.PlayerID())
	})
	// timeBoxFaraway (400023)
	r.Register(&pb.MainlineTimeBoxFarawayRequest{}, true, func(ctx *Context) (proto.Message, error) {
		return svc.MainlineTimeBoxFaraway(context.Background(), ctx.Sess.PlayerID())
	})

	// ---------- EquipHandler ----------

	// change (1200003)
	r.Register(&pb.EquipChangeRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.EquipChangeRequest)
		return svc.EquipChange(context.Background(), ctx.Sess.PlayerID(), req.GetEquipId())
	})
	// verify (1200004)
	r.Register(&pb.EquipVerifyRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.EquipVerifyRequest)
		return svc.EquipVerify(context.Background(), ctx.Sess.PlayerID(), req.GetEquipId())
	})
	// lock (1200005)
	r.Register(&pb.EquipLockRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.EquipLockRequest)
		return svc.EquipLock(context.Background(), ctx.Sess.PlayerID(), req.GetEquipId())
	})
	// oneClick (1200006)
	r.Register(&pb.EquipOneClickRequest{}, true, func(ctx *Context) (proto.Message, error) {
		return svc.EquipOneClick(context.Background(), ctx.Sess.PlayerID())
	})
	// salvage (1200007)
	r.Register(&pb.EquipSalvageRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.EquipSalvageRequest)
		return svc.EquipSalvage(context.Background(), ctx.Sess.PlayerID(), req.GetEquipId())
	})
	// batchSalvage (1200008)
	r.Register(&pb.EquipBatchSalvageRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.EquipBatchSalvageRequest)
		return svc.EquipBatchSalvage(context.Background(), ctx.Sess.PlayerID(), req.GetEquipId())
	})

	// ---------- TrainingCampHandler ----------

	// activate (900002)
	r.Register(&pb.TrainingCampActivateTalentRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.TrainingCampActivateTalentRequest)
		return svc.TrainingCampActivate(context.Background(), ctx.Sess.PlayerID(), req.GetType())
	})

	// ---------- HandbookHandler ----------

	// levelUp (3900002)
	r.Register(&pb.HandbookLevelUpRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.HandbookLevelUpRequest)
		return svc.HandbookLevelUp(context.Background(), ctx.Sess.PlayerID(), req.GetBookIdentity(), req.GetEleIdentity())
	})
	// takeReward (3900003)
	r.Register(&pb.HandbookTakeRewardRequest{}, true, func(ctx *Context) (proto.Message, error) {
		return svc.HandbookTakeReward(context.Background(), ctx.Sess.PlayerID())
	})
	// identityReward (3900004)
	r.Register(&pb.HandbookIdentityRewardRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.HandbookIdentityRewardRequest)
		return svc.HandbookIdentityReward(context.Background(), ctx.Sess.PlayerID(), req.GetBookIdentity(), req.GetEleIdentity())
	})
	// activeSuit (3900005)
	r.Register(&pb.HandbookSuitActiveRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.HandbookSuitActiveRequest)
		return svc.HandbookSuitActive(context.Background(), ctx.Sess.PlayerID(), req.GetSuitId())
	})

	// ---------- RefineEvilHandler ----------

	// addSoul (2500002)
	r.Register(&pb.RefineEvilSoulRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.RefineEvilSoulRequest)
		return svc.EvilAddSoul(context.Background(), ctx.Sess.PlayerID(), req.GetEvilSoulId())
	})
	// reward (2500003)
	r.Register(&pb.RefineEvilRewardRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.RefineEvilRewardRequest)
		return svc.EvilReward(context.Background(), ctx.Sess.PlayerID(), req.GetPosition())
	})
	// onclick (2500004)
	r.Register(&pb.RefineEvilOnclickRequest{}, true, func(ctx *Context) (proto.Message, error) {
		return svc.EvilOnclick(context.Background(), ctx.Sess.PlayerID())
	})
	// uplevel (2500005)
	r.Register(&pb.RefineEvilUpLevelRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.RefineEvilUpLevelRequest)
		return svc.EvilUpLevel(context.Background(), ctx.Sess.PlayerID(), req.GetIdentity())
	})
	// speedUp (2500006)
	r.Register(&pb.RefineEvilSpeedUpRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.RefineEvilSpeedUpRequest)
		return svc.EvilSpeedUp(context.Background(), ctx.Sess.PlayerID(), req.GetType(), req.GetBuyTime())
	})

	// ---------- BagHandler ----------

	// useItem (500003)
	r.Register(&pb.BagUseItemRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.BagUseItemRequest)
		return svc.BagUseItem(context.Background(), ctx.Sess.PlayerID(), req.GetItemId(), req.GetNum(), req.GetOption())
	})
	// quickBuying (500004)
	r.Register(&pb.QuickBuyingRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.QuickBuyingRequest)
		return svc.BagQuickBuying(context.Background(), ctx.Sess.PlayerID(), req.GetItem(), req.GetNum())
	})

	// ---------- PlayerSpaceHandler ----------

	// useCode (210001)
	r.Register(&pb.GiftCodeUseRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.GiftCodeUseRequest)
		if err := svc.GiftCodeUse(context.Background(), ctx.Sess.PlayerID(), req.GetCode()); err != nil {
			return nil, err
		}
		return &pb.GiftCodeUseResponse{}, nil
	})

	// ---------- LoginSignHandler ----------

	// takeLoginReward (3300002)
	r.Register(&pb.LoginSignTakeLoginRewardRequest{}, true, func(ctx *Context) (proto.Message, error) {
		return svc.LoginSignTakeLoginReward(context.Background(), ctx.Sess.PlayerID())
	})
	// takeSignReward (3300003)
	r.Register(&pb.LoginSignTakeSignRewardRequest{}, true, func(ctx *Context) (proto.Message, error) {
		return svc.LoginSignTakeSignReward(context.Background(), ctx.Sess.PlayerID())
	})

	// ---------- VipHandler ----------

	// buyVipGift (3100002)
	r.Register(&pb.VipBuyGiftRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.VipBuyGiftRequest)
		return svc.VipBuyGift(context.Background(), ctx.Sess.PlayerID(), req.GetVipLevel())
	})

	// ---------- MailHandler ----------

	// receiveOne (600002)
	r.Register(&pb.MailReceiveOneRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.MailReceiveOneRequest)
		return svc.MailReceiveOne(context.Background(), ctx.Sess.PlayerID(), req.GetId())
	})
	// receiveBatch (600003)
	r.Register(&pb.MailReceiveBatchRequest{}, true, func(ctx *Context) (proto.Message, error) {
		return svc.MailReceiveBatch(context.Background(), ctx.Sess.PlayerID())
	})
	// deleteBatch (600004)
	r.Register(&pb.MailDeleteBatchRequest{}, true, func(ctx *Context) (proto.Message, error) {
		return svc.MailDeleteBatch(context.Background(), ctx.Sess.PlayerID())
	})
	// deleteOne (600005)
	r.Register(&pb.MailDeleteOneRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.MailDeleteOneRequest)
		return svc.MailDeleteOne(context.Background(), ctx.Sess.PlayerID(), req.GetId())
	})
	// read (600006)
	r.Register(&pb.MailReadRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.MailReadRequest)
		return svc.MailRead(context.Background(), ctx.Sess.PlayerID(), req.GetId())
	})

	// ---------- DailyWeeklyHandler ----------

	// dailyWeeklyReward (1400002)
	r.Register(&pb.DailyWeeklyRewardRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.DailyWeeklyRewardRequest)
		return svc.DailyWeeklyReward(context.Background(), ctx.Sess.PlayerID(), req.GetType())
	})
	// dailyWeeklyBox (1400003)
	r.Register(&pb.DailyWeeklyBoxRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.DailyWeeklyBoxRequest)
		return svc.DailyWeeklyBox(context.Background(), ctx.Sess.PlayerID(), req.GetType())
	})

	// ---------- AchievementHandler ----------

	// taskReward (3700002)
	r.Register(&pb.AchievementTaskRewardRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.AchievementTaskRewardRequest)
		return svc.AchievementTaskReward(context.Background(), ctx.Sess.PlayerID(), req.GetTaskId())
	})
	// pointReward (3700003)
	r.Register(&pb.AchievementPointRewardRequest{}, true, func(ctx *Context) (proto.Message, error) {
		return svc.AchievementPointReward(context.Background(), ctx.Sess.PlayerID())
	})

	// ---------- ChatHandler ----------

	// channelInfo (3600001)
	r.Register(&pb.ChatChannelInfoRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.ChatChannelInfoRequest)
		resp, err := svc.ChatChannelInfo(context.Background(), ctx.Sess.PlayerID(), ctx.Req.ID, req.GetChannel(), req.GetTargetId())
		if err != nil || resp == nil {
			return nil, err
		}
		return resp, nil
	})
	// chatTo (3600002)
	r.Register(&pb.ChatToRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.ChatToRequest)
		return svc.ChatSend(context.Background(), ctx.Sess.PlayerID(), req.GetChannel(), req.GetTargetId(), req.GetContent())
	})

	// ---------- ArenaHandler (竞技场) ----------

	// topInfo (3800001): async response via cross server.
	r.Register(&pb.ArenaTopInfoRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.ArenaTopInfoRequest)
		if err := svc.ArenaTopInfo(context.Background(), ctx.Sess.PlayerID(), ctx.Req.ID, req); err != nil {
			return nil, err
		}
		return nil, nil
	})
	// resumeInfo (3800002)
	r.Register(&pb.ArenaResumeInfoRequest{}, true, func(ctx *Context) (proto.Message, error) {
		if err := svc.ArenaResumeInfo(context.Background(), ctx.Sess.PlayerID(), ctx.Req.ID); err != nil {
			return nil, err
		}
		return nil, nil
	})
	// info (3800003)
	r.Register(&pb.ArenaInfoRequest{}, true, func(ctx *Context) (proto.Message, error) {
		if err := svc.ArenaInfo(context.Background(), ctx.Sess.PlayerID(), ctx.Req.ID); err != nil {
			return nil, err
		}
		return nil, nil
	})
	// challenge (3800004)
	r.Register(&pb.ArenaChallengeRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.ArenaChallengeRequest)
		if err := svc.ArenaChallenge(context.Background(), ctx.Sess.PlayerID(), ctx.Req.ID, req); err != nil {
			return nil, err
		}
		return nil, nil
	})
	// refresh (3800005)
	r.Register(&pb.ArenaRefreshRequest{}, true, func(ctx *Context) (proto.Message, error) {
		if err := svc.ArenaRefresh(context.Background(), ctx.Sess.PlayerID(), ctx.Req.ID); err != nil {
			return nil, err
		}
		return nil, nil
	})
	// record (3800006)
	r.Register(&pb.ArenaRecordRequest{}, true, func(ctx *Context) (proto.Message, error) {
		return svc.ArenaRecord(context.Background(), ctx.Sess.PlayerID())
	})

	// ---------- FriendHandler ----------

	// info (3500001): @PlayerCmd(forwardTo="cross") but Java never uses
	// getForwardTo; the handler body is empty (no response).
	r.Register(&pb.FriendInfoRequest{}, true, func(ctx *Context) (proto.Message, error) {
		return nil, nil
	})

	// ---------- ShopHandler (ExchangeShop) ----------

	// exchange (2400002)
	r.Register(&pb.ExchangeShopExchangeRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.ExchangeShopExchangeRequest)
		return svc.ExchangeShopExchange(context.Background(), ctx.Sess.PlayerID(), req.GetShopId(), req.GetProductId(), req.GetExchangeNum())
	})

	// ---------- PrivilegeNormalHandler (普通特权) ----------

	// takeReward (3400002)
	r.Register(&pb.PrivilegeNormalTakeRewardRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.PrivilegeNormalTakeRewardRequest)
		return svc.PrivilegeNormalTakeReward(context.Background(), ctx.Sess.PlayerID(), req.GetPrivilegeId())
	})
	// takeExp (3400003)
	r.Register(&pb.PrivilegeNormalTakeExpRequest{}, true, func(ctx *Context) (proto.Message, error) {
		return svc.PrivilegeNormalTakeExp(context.Background(), ctx.Sess.PlayerID())
	})

	// ---------- RechargeHandler ----------

	// order (1900002)
	r.Register(&pb.RechargeOrderRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.RechargeOrderRequest)
		return svc.RechargeOrder(context.Background(), ctx.Sess.PlayerID(), req.GetProductId(), req.GetProductData())
	})
	// voucherOrder (1900003)
	r.Register(&pb.RechargeVoucherOrderRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.RechargeVoucherOrderRequest)
		return svc.RechargeVoucherOrder(context.Background(), ctx.Sess.PlayerID(), req.GetProductId(), req.GetProductData())
	})

	// ---------- FirstRechargeHandler (首充) ----------
	r.Register(&pb.FirstRechargeRewardRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.FirstRechargeRewardRequest)
		return svc.FirstRechargeReward(context.Background(), ctx.Sess.PlayerID(), req.GetRechargeId())
	})

	// ---------- DayRechargeHandler (每日首充) ----------
	r.Register(&pb.DayRechargeRewardRequest{}, true, func(ctx *Context) (proto.Message, error) {
		return svc.DayRechargeReward(context.Background(), ctx.Sess.PlayerID())
	})

	// ---------- RecruitHandler (招募/酒馆) ----------

	// info (1600001)
	r.Register(&pb.RecruitInfoRequest{}, true, func(ctx *Context) (proto.Message, error) {
		return svc.RecruitInfo(context.Background(), ctx.Sess.PlayerID())
	})
	// recruit (1600002)
	r.Register(&pb.RecruitHeroRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.RecruitHeroRequest)
		return svc.RecruitHero(context.Background(), ctx.Sess.PlayerID(), req.GetMultiple())
	})
	// refresh (1600003)
	r.Register(&pb.RecruitRefreshRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.RecruitRefreshRequest)
		return svc.RecruitRefresh(context.Background(), ctx.Sess.PlayerID(), req.GetCostType())
	})

	// ---------- TreasureHandler (珍宝阁) ----------

	// takeReward (3000003)
	r.Register(&pb.TreasureTakeRewardRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.TreasureTakeRewardRequest)
		return svc.TreasureTakeReward(context.Background(), ctx.Sess.PlayerID(), req.GetShopId(), req.GetRewardId())
	})

	// ---------- RankHandler (排行榜) ----------

	// info (2300001)
	r.Register(&pb.RankRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.RankRequest)
		return svc.RankInfo(context.Background(), ctx.Sess.PlayerID(), req.GetRankType(), req.GetPage())
	})
	// receiveReward (2300002)
	r.Register(&pb.RankRewardRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.RankRewardRequest)
		return svc.RankRewardClaim(context.Background(), ctx.Sess.PlayerID(), req.GetRankType(), req.GetRewardId())
	})

	// ---------- VillageDefenseHandler (仙境守卫/村庄保卫) ----------

	// sweep (2700002)
	r.Register(&pb.VillageSweepRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.VillageSweepRequest)
		return svc.VillageSweep(context.Background(), ctx.Sess.PlayerID(), req.GetLevel())
	})
	// confirmHero (2700003)
	r.Register(&pb.VillageConfirmHeroRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.VillageConfirmHeroRequest)
		return svc.VillageConfirmHero(context.Background(), ctx.Sess.PlayerID(), req.GetHeroId())
	})
	// build (2700004)
	r.Register(&pb.VillageBuildRequest{}, true, func(ctx *Context) (proto.Message, error) {
		return svc.VillageBuild(context.Background(), ctx.Sess.PlayerID())
	})

	// ---------- PurgatoryHandler (炼狱轮回) ----------

	// buyRefineItem (2600005)
	r.Register(&pb.PurgatoryBuyRefineItemRequest{}, true, func(ctx *Context) (proto.Message, error) {
		return svc.PurgatoryBuyRefineItem(context.Background(), ctx.Sess.PlayerID())
	})
	// buyPlusTimes (2600002)
	r.Register(&pb.PurgatoryBuyPlusTimesRequest{}, true, func(ctx *Context) (proto.Message, error) {
		return svc.PurgatoryBuyPlusTimes(context.Background(), ctx.Sess.PlayerID())
	})
	// refine (2600003)
	r.Register(&pb.PurgatoryRefineRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.PurgatoryRefineRequest)
		return svc.PurgatoryRefine(context.Background(), ctx.Sess.PlayerID(), req.GetLevel(), req.GetStatus())
	})

	// ---------- TongTianTaTeQuanHandler (通天塔特权) ----------

	// info (2100401)
	r.Register(&pb.TongTianTaTeQuanRequest{}, true, func(ctx *Context) (proto.Message, error) {
		return svc.TongTianTaTeQuanInfo(context.Background(), ctx.Sess.PlayerID())
	})
	// takeReward (2100402)
	r.Register(&pb.TTTTQTakeRewardRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.TTTTQTakeRewardRequest)
		return svc.TTTTQTakeReward(context.Background(), ctx.Sess.PlayerID(), req.GetTowerType())
	})

	// ---------- ChengZhangJiJinHandler (成长基金) ----------

	// info (2100601)
	r.Register(&pb.ChengZhangJiJinRequest{}, true, func(ctx *Context) (proto.Message, error) {
		return svc.ChengZhangJiJinInfo(context.Background(), ctx.Sess.PlayerID())
	})
	// takeReward (2100602)
	r.Register(&pb.CZJJTakeRewardRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.CZJJTakeRewardRequest)
		return svc.CZJJTakeReward(context.Background(), ctx.Sess.PlayerID(), req.GetRewardId())
	})

	// ---------- ZhiGouHandler (直购活动) ----------

	// info (2100901)
	r.Register(&pb.ZhiGouInfoRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.ZhiGouInfoRequest)
		return svc.ZhiGouInfo(context.Background(), ctx.Sess.PlayerID(), req.GetTypeId())
	})
	// cfgs (2100903)
	r.Register(&pb.ZhiGouCfgRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.ZhiGouCfgRequest)
		return svc.ZhiGouCfgs(context.Background(), req.GetTypeId())
	})
	// takeFree (2100904)
	r.Register(&pb.ZhiGouTakeFreeRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.ZhiGouTakeFreeRequest)
		return svc.ZhiGouTakeFree(context.Background(), ctx.Sess.PlayerID(), req.GetTypeId(), req.GetId())
	})
	// ---------- ZhanLingExpHandler (经验类战令) ----------

	// info (2100101)
	r.Register(&pb.ZhanLingExpInfoRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.ZhanLingExpInfoRequest)
		return svc.ZhanLingExpInfo(context.Background(), ctx.Sess.PlayerID(), req.GetTypeId())
	})
	// reward (2100102)
	r.Register(&pb.ZhanLingExpRewardRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.ZhanLingExpRewardRequest)
		return svc.ZhanLingExpReward(context.Background(), ctx.Sess.PlayerID(), req.GetTypeId())
	})
	// buyLevel (2100103)
	r.Register(&pb.ZhanLingExpBuyLevelRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.ZhanLingExpBuyLevelRequest)
		return svc.ZhanLingExpBuyLevel(context.Background(), ctx.Sess.PlayerID(), req.GetTypeId(), req.GetBuyLevel())
	})
	// cfg (2100104)
	r.Register(&pb.ZhanLingExpCfgRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.ZhanLingExpCfgRequest)
		return svc.ZhanLingExpCfg(context.Background(), req.GetTypeId())
	})

	// ---------- ZhanLingGoalHandler (目标类战令) ----------

	// info (2100201)
	r.Register(&pb.ZhanLingGoalInfoRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.ZhanLingGoalInfoRequest)
		return svc.ZhanLingGoalInfo(context.Background(), ctx.Sess.PlayerID(), req.GetTypeId())
	})
	// reward (2100202)
	r.Register(&pb.ZhanLingGoalRewardRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.ZhanLingGoalRewardRequest)
		return svc.ZhanLingGoalReward(context.Background(), ctx.Sess.PlayerID(), req.GetTypeId())
	})
	// cfg (2100203)
	r.Register(&pb.ZhanLingGoalCfgRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.ZhanLingGoalCfgRequest)
		return svc.ZhanLingGoalCfg(context.Background(), req.GetTypeId())
	})

	// ---------- QiRiMuBiaoHandler (七日目标) ----------

	// taskReward (2100702)
	r.Register(&pb.QRMBTakeTaskRewardRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.QRMBTakeTaskRewardRequest)
		return svc.QRMBTakeTaskReward(context.Background(), ctx.Sess.PlayerID(), req.GetTaskId())
	})
	// finalReward (2100703)
	r.Register(&pb.QRMBTakeFinalRewardRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.QRMBTakeFinalRewardRequest)
		return svc.QRMBTakeFinalReward(context.Background(), ctx.Sess.PlayerID(), req.GetStageId())
	})

	// ---------- ChongBangHandler (冲榜) ----------

	// rewardPreview (2100801)
	r.Register(&pb.ChongBangRewardPreviewRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.ChongBangRewardPreviewRequest)
		return svc.ChongBangRewardPreview(context.Background(), req.GetTypeId())
	})

	// ---------- HuoDongMuBiaoHandler (活动目标) ----------

	// info (2101001)
	r.Register(&pb.HuoDongMuBiaoInfoRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.HuoDongMuBiaoInfoRequest)
		return svc.HuoDongMuBiaoInfo(context.Background(), ctx.Sess.PlayerID(), req.GetTypeId())
	})
	// takeReward (2101002)
	r.Register(&pb.HuoDongMuBiaoTakeRewardRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.HuoDongMuBiaoTakeRewardRequest)
		return svc.HuoDongMuBiaoTakeReward(context.Background(), ctx.Sess.PlayerID(), req.GetTypeId(), req.GetTaskId(), req.GetSelectItem())
	})
	// cfg (2101003)
	r.Register(&pb.HuoDongMuBiaoCfgRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.HuoDongMuBiaoCfgRequest)
		return svc.HuoDongMuBiaoCfg(context.Background(), req.GetTypeId())
	})

	// ---------- MeiRiChongZhiHandler (每日充值) ----------

	// info (2101101)
	r.Register(&pb.MeiRiChongZhiInfoRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.MeiRiChongZhiInfoRequest)
		return svc.MeiRiChongZhiInfo(context.Background(), ctx.Sess.PlayerID(), req.GetTypeId())
	})
	// takeReward (2101102)
	r.Register(&pb.MeiRiChongZhiTakeRewardRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.MeiRiChongZhiTakeRewardRequest)
		return svc.MeiRiChongZhiTakeReward(context.Background(), ctx.Sess.PlayerID(), req.GetTypeId(), req.GetTaskId(), req.GetSelectItem())
	})
	// cfgs (2101103)
	r.Register(&pb.MeiRiChongZhiCfgRequest{}, true, func(ctx *Context) (proto.Message, error) {
		req := ctx.Msg().(*pb.MeiRiChongZhiCfgRequest)
		return svc.MeiRiChongZhiCfg(context.Background(), ctx.Sess.PlayerID(), req.GetTypeId())
	})
}
