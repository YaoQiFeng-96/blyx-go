package game

import (
	"context"
	"fmt"
	"time"

	"google.golang.org/protobuf/proto"

	pb "github.com/YaoQiFeng-96/blyx-go/gen/pb"
	"github.com/YaoQiFeng-96/blyx-go/internal/bizerr"
	"github.com/YaoQiFeng-96/blyx-go/internal/store"
)

// getLoginSignEntity ports LoginSignService.getEntity
// (PlayerOneToOneResetableService): create the row when missing (daily_time =
// now, like LoginSign's field default), then run doDailyReset when
// now > daily_time (advance to nextDayOTime, reset signDay at the end of the
// SignGift list, clear both take flags). As with xslb, the fresh-time second
// check means a newly created row is immediately advanced/reset.
func (s *Service) getLoginSignEntity(ctx context.Context, pid int64) (*store.LoginSign, error) {
	row, err := s.loginSigns.Get(ctx, pid)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	if row == nil {
		row = &store.LoginSign{Pid: pid, DailyTime: now}
		if err := s.loginSigns.Insert(ctx, row); err != nil {
			if !store.IsDuplicateKey(err) {
				return nil, err
			}
			if row, err = s.loginSigns.Get(ctx, pid); err != nil {
				return nil, err
			}
			if row == nil {
				row = &store.LoginSign{Pid: pid, DailyTime: now}
			}
		}
	}
	resetNow := time.Now()
	if resetNow.After(row.DailyTime) {
		row.DailyTime = nextDayOTime(resetNow)
		if row.SignDay >= int32(len(s.tables.SignGift.All())) {
			row.SignDay = 0
		}
		row.TakeLoginReward = false
		row.TakeSignReward = false
		if err := s.loginSigns.Update(ctx, row); err != nil {
			return nil, err
		}
	}
	return row, nil
}

// PushLoginSign ports LoginSignHandler.pushInfo (DETAIL priority).
func (s *Service) PushLoginSign(ctx context.Context, playerID int64) (proto.Message, error) {
	ls, err := s.getLoginSignEntity(ctx, playerID)
	if err != nil {
		return nil, err
	}
	resp := &pb.LoginSignInfoResponse{
		LoginDay: ls.LoginDay,
		SignDay:  ls.SignDay,
	}
	if ls.TakeLoginReward {
		resp.OpenServerDay = ls.LoginDay
	} else {
		resp.OpenServerDay = ls.LoginDay + 1
	}
	if ls.TakeSignReward {
		resp.CanSignDay = 0
	} else {
		resp.CanSignDay = ls.SignDay + 1
	}
	return resp, nil
}

// LoginSignTakeLoginReward ports LoginSignHandler.takeLoginReward: one claim
// per day (LOGINSIGN_LOGIN_REWARD_TOOK), next LoginGift day must exist
// (LOGINSIGN_LOGIN_REWARD_MAX), reward granted with NoticeTips /
// GameCause.LOGINSIGN_LOGIN.
func (s *Service) LoginSignTakeLoginReward(ctx context.Context, pid int64) (*pb.LoginSignTakeLoginRewardResponse, error) {
	ls, err := s.getLoginSignEntity(ctx, pid)
	if err != nil {
		return nil, err
	}
	if ls.TakeLoginReward {
		return nil, bizerr.New(bizerr.LoginsignLoginRewardTook)
	}
	loginDay := ls.LoginDay + 1
	cfg := s.tables.LoginGift.Get(loginDay)
	if cfg == nil {
		return nil, bizerr.New(bizerr.LoginsignLoginRewardMax)
	}
	ls.LoginDay = loginDay
	ls.TakeLoginReward = true
	if err := s.loginSigns.Update(ctx, ls); err != nil {
		return nil, err
	}
	if _, err := s.ThingAddCause(ctx, pid, cfg.Reward, NoticeTips, GameCauseLoginsignLogin, ""); err != nil {
		return nil, err
	}
	return &pb.LoginSignTakeLoginRewardResponse{LoginDay: ls.LoginDay}, nil
}

// LoginSignTakeSignReward ports LoginSignHandler.takeSignReward: one claim
// per day (LOGINSIGN_SIGN_REWARD_TOOK), signDay+1 advances the SignGift row
// (Java NPE when missing -> REQUEST_FAILED), reward granted with NORMAL
// notice / GameCause.LOGINSIGN_SIGN.
func (s *Service) LoginSignTakeSignReward(ctx context.Context, pid int64) (*pb.LoginSignTakeSignRewardResponse, error) {
	ls, err := s.getLoginSignEntity(ctx, pid)
	if err != nil {
		return nil, err
	}
	if ls.TakeSignReward {
		return nil, bizerr.New(bizerr.LoginsignSignRewardTook)
	}
	signDay := ls.SignDay + 1
	cfg := s.tables.SignGift.Get(signDay)
	ls.SignDay = signDay
	ls.TakeSignReward = true
	if err := s.loginSigns.Update(ctx, ls); err != nil {
		return nil, err
	}
	// Java updates the row before dereferencing signGiftCfg.getReward(); a
	// missing config (signDay past the last SignGift row without a reset) throws
	// NPE -> REQUEST_FAILED, keeping the updated row.
	if cfg == nil {
		return nil, bizerr.New(bizerr.RequestFailed)
	}
	if _, err := s.ThingAddCause(ctx, pid, cfg.Reward, NoticeNormal, GameCauseLoginsignSign, ""); err != nil {
		return nil, fmt.Errorf("login sign reward: %w", err)
	}
	return &pb.LoginSignTakeSignRewardResponse{SignDay: ls.SignDay, CanSignDay: 0}, nil
}
