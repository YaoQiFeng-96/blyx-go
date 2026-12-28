package game

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"google.golang.org/protobuf/proto"

	pb "github.com/YaoQiFeng-96/blyx-go/gen/pb"
	"github.com/YaoQiFeng-96/blyx-go/internal/bizerr"
	"github.com/YaoQiFeng-96/blyx-go/internal/design"
	"github.com/YaoQiFeng-96/blyx-go/internal/eventbus"
	"github.com/YaoQiFeng-96/blyx-go/internal/store"
)

// VipFuncType.GOLDEN_PIG_TIME (103).
const VipFuncTypeGoldenPigTime int32 = 103

// getGoldenPigEntity ports GoldenPigService.getEntity
// (PlayerOneToOneResetableService): create the row when missing (daily_time=now,
// max_stage=0, challenge_num=0, init_ticket=false), then run the daily reset
// when now > daily_time: advance daily_time to nextDayOTime, clear challenge_num
// and grant free tickets (1 + boostTimes(GOLDEN_PIG_TIME) capped at the
// remaining challenge count, merged by item id, NoticeType.SLIENT). A freshly
// inserted row is immediately advanced to next 05:00 like the other resetable
// services.
func (s *Service) getGoldenPigEntity(ctx context.Context, pid int64) (*store.GoldenPig, error) {
	row, err := s.goldenPigs.Get(ctx, pid)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	if row == nil {
		row = &store.GoldenPig{Pid: pid, DailyTime: now}
		if err := s.goldenPigs.Insert(ctx, row); err != nil {
			if !store.IsDuplicateKey(err) {
				return nil, err
			}
			if row, err = s.goldenPigs.Get(ctx, pid); err != nil {
				return nil, err
			}
			if row == nil {
				return nil, fmt.Errorf("golden_pig row missing after duplicate insert")
			}
		}
	}
	resetNow := time.Now()
	if resetNow.After(row.DailyTime) {
		row.DailyTime = nextDayOTime(resetNow)
		if row.ChallengeNum != 0 {
			n := row.ChallengeNum
			row.ChallengeNum = 0
			bt := s.tables.BattleType.Get(BattleTypeGoldenPig)
			if bt == nil {
				return nil, bizerr.New(bizerr.DesignNotFound)
			}
			var free design.Item
			if len(bt.FreeTicket) > 0 {
				free = bt.FreeTicket[0]
			}
			tickets := []design.Item{free}
			n--
			if n > 0 {
				times, err := s.vipBoostTimes(ctx, pid, VipFuncTypeGoldenPigTime)
				if err != nil {
					return nil, err
				}
				m := times
				if n < m {
					m = n
				}
				tickets = append(tickets, design.Item{Item: free.Item, Num: free.Num * int64(m)})
			}
			if _, err := s.ThingAddCause(ctx, pid, mergeItems(tickets), NoticeSilent, GameCauseGoldenPigTicket, ""); err != nil {
				return nil, err
			}
		}
		if err := s.goldenPigs.Update(ctx, row); err != nil {
			return nil, err
		}
	}
	return row, nil
}

// PushGoldenPig ports GoldenPigHandler.pushInfo: GoldenPigInfoResponse (DETAIL).
func (s *Service) PushGoldenPig(ctx context.Context, playerID int64) (proto.Message, error) {
	gp, err := s.getGoldenPigEntity(ctx, playerID)
	if err != nil {
		return nil, err
	}
	return &pb.GoldenPigInfoResponse{
		ChallengeNum: gp.ChallengeNum,
		MaxStage:     gp.MaxStage,
		DailyTime:    gp.DailyTime.UnixMilli(),
	}, nil
}

// onGoldenPigLogout ports BaseBattleProcessor.listen(PlayerLogoutEvent) for
// GoldenPigBattleProcessor (BattleType.GOLDEN_PIG cleanOnLogout=true).
func (s *Service) onGoldenPigLogout(pid int64) {
	s.battleMu.Lock()
	defer s.battleMu.Unlock()
	delete(s.goldenPigCtx, pid)
	if bc := s.currBattle[pid]; bc != nil && bc.battleType == BattleTypeGoldenPig {
		delete(s.currBattle, pid)
	}
}

// goldenPigRefreshMonster ports GoldenPigBattleProcessor.refreshMonster:
// spawn the monsters of the current stage whose pos matches the spawn point
// (one sprite per matching Monster entry; num is ignored like getSpriteList).
func (s *Service) goldenPigRefreshMonster(c *battleContext, mp design.MapSpawnPoint) ([]*battleSprite, error) {
	cfg := s.tables.GoldenPigStage.Get(c.stage)
	if cfg == nil {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	var out []*battleSprite
	for _, m := range cfg.Monsters {
		if m.Pos != mp.ID {
			continue
		}
		mc := s.tables.Monster.Get(m.MonsterID)
		if mc == nil {
			slog.Error("未找到怪物", "monsterPoint", mp.ID, "monster", m.MonsterID)
			continue
		}
		sp := s.spawnMonster(c, mc, teamDef, cfg.RefreshType, int32(mp.X), int32(mp.Y))
		out = append(out, sp)
	}
	return out, nil
}

// goldenPigOnKillSprite ports GoldenPigBattleProcessor.onKillSprite: marks the
// requested sprites dead (no side filtering, no drops) and returns
// RebornTime=-1.
func (s *Service) goldenPigOnKillSprite(c *battleContext, spriteIDs []int32) []*pb.PbKillSprite {
	result := make([]*pb.PbKillSprite, 0, len(spriteIDs))
	for _, sid := range spriteIDs {
		sp := c.allSprites[sid]
		if sp == nil {
			continue
		}
		sp.Alive = false
		result = append(result, &pb.PbKillSprite{Id: sp.ID, RebornTime: -1})
	}
	return result
}

func isTeamAllDeadNoReborn(team *battleTeam) bool {
	for _, sp := range team.all {
		if sp.Alive {
			return false
		}
	}
	return true
}

// checkGoldenPigBattleEnd ports GoldenPigBattleProcessor.checkBattleEnd.
func (s *Service) checkGoldenPigBattleEnd(ctx context.Context, c *battleContext) (*pb.PbBattleEndData, error) {
	bt := s.tables.BattleType.Get(BattleTypeGoldenPig)
	if bt == nil {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	endTime := c.startTime + bt.BattleTime
	if isTeamAllDeadNoReborn(c.atkTeam) || time.Now().UnixMilli() > endTime {
		s.removeGoldenPigContext(c.playerID)
		s.returnToMainlineScene(c.playerID)
		eventbus.Post(ctx, s.events, GoldenPigLoseEvent{PlayerID: c.playerID})
		return &pb.PbBattleEndData{Status: pb.PbBattleEndStatus_FAIL}, nil
	}
	if !isTeamAllDeadNoReborn(c.defTeam) {
		return &pb.PbBattleEndData{Status: pb.PbBattleEndStatus_BATTLING}, nil
	}
	// 扣门票
	if _, err := s.ThingCost(ctx, c.playerID, s.tables.BattleConst.Items("gold_pid_ticket"), NoticeSilent); err != nil {
		return nil, err
	}
	gp, err := s.getGoldenPigEntity(ctx, c.playerID)
	if err != nil {
		return nil, err
	}
	if c.stage > gp.MaxStage {
		gp.MaxStage = c.stage
	}
	gp.ChallengeNum++
	if err := s.goldenPigs.Update(ctx, gp); err != nil {
		return nil, err
	}
	stageCfg := s.tables.GoldenPigStage.Get(c.stage)
	if stageCfg == nil {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	receipt, err := s.ThingAddCause(ctx, c.playerID, stageCfg.Reward, NoticeSilent, GameCauseGoldenPigPass, "")
	if err != nil {
		return nil, err
	}
	eventbus.Post(ctx, s.events, ChallengeGoldenPigEvent{PlayerID: c.playerID})
	// 战斗结束的时候移除上下文信息
	s.removeGoldenPigContext(c.playerID)
	s.returnToMainlineScene(c.playerID)

	result := &pb.PbGoldenPigBattleResult{
		ChallengeNum: gp.ChallengeNum,
		MaxStage:     gp.MaxStage,
	}
	for _, d := range receipt.details {
		result.Rewards = append(result.Rewards, &pb.PbThing{Identity: d.ThingID, Num: d.Num, Data: d.Extra})
	}
	data, _ := proto.Marshal(result)
	return &pb.PbBattleEndData{Status: pb.PbBattleEndStatus_WIN, Data: data}, nil
}
