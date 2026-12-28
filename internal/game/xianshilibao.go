package game

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"google.golang.org/protobuf/proto"

	pb "github.com/YaoQiFeng-96/blyx-go/gen/pb"
	"github.com/YaoQiFeng-96/blyx-go/internal/design"
	"github.com/YaoQiFeng-96/blyx-go/internal/eventbus"
	"github.com/YaoQiFeng-96/blyx-go/internal/store"
)

// XianShiLiBaoType values (module.promotions.p1005xianshilibao.strcut.
// XianShiLiBaoType).
const (
	XSLBTypeAll            int32 = 0  // 全礼包
	XSLBTypeLevel          int32 = 1  // 等级礼包
	XSLBTypeHeroLevel      int32 = 2  // 英雄等级礼包
	XSLBTypeMainlineTask   int32 = 3  // 主线任务礼包
	XSLBTypeHeroGet        int32 = 4  // 获得伙伴礼包（暂时废弃）
	XSLBTypeGold           int32 = 5  // 金币礼包
	XSLBTypeTower          int32 = 6  // 通天塔礼包
	XSLBTypeMainlineDead   int32 = 7  // 主线野外死亡礼包
	XSLBTypeDiamondRecruit int32 = 8  // 仙玉招募礼包
	XSLBTypeMLDungeonDead  int32 = 9  // 主线副本死亡礼包
	XSLBTypeDungeonDead    int32 = 10 // 秘境副本死亡礼包
	XSLBTypeTowerDead      int32 = 11 // 爬塔死亡礼包
	XSLBTypeGoldenPigDead  int32 = 12 // 黄金猪死亡礼包
)

// registerXianShiLiBaoEvents ports the @Subscribe methods of
// XianShiLiBaoService for the events posted by the migrated modules.
// Death/recruit listeners wait for those modules to be migrated.
func (s *Service) registerXianShiLiBaoEvents() {
	eventbus.Subscribe(s.events, func(ctx context.Context, e PlayerUpLevelEvent) {
		if e.Player == nil {
			return
		}
		s.checkXianShiLiBaoGiftConditions(ctx, e.Player.ID, XSLBTypeLevel)
	})
	eventbus.Subscribe(s.events, func(ctx context.Context, e HeroUpLevelEvent) {
		s.checkXianShiLiBaoGiftConditions(ctx, e.Pid, XSLBTypeHeroLevel)
	})
	eventbus.Subscribe(s.events, func(ctx context.Context, e GetNewHeroEvent) {
		s.checkXianShiLiBaoGiftConditions(ctx, e.PlayerID, XSLBTypeHeroLevel)
	})
	eventbus.Subscribe(s.events, func(ctx context.Context, e CostGoldEvent) {
		s.checkXianShiLiBaoGiftConditions(ctx, e.PlayerID, XSLBTypeGold)
	})
	eventbus.Subscribe(s.events, func(ctx context.Context, e PlayerVipUpLevelEvent) {
		if e.Player == nil {
			return
		}
		s.checkXianShiLiBaoGiftConditions(ctx, e.Player.ID, XSLBTypeAll)
	})
	eventbus.Subscribe(s.events, func(ctx context.Context, e GoldenPigLoseEvent) {
		s.checkXianShiLiBaoGiftConditions(ctx, e.PlayerID, XSLBTypeGoldenPigDead)
	})
	eventbus.Subscribe(s.events, func(ctx context.Context, e TowerWinEvent) {
		s.checkXianShiLiBaoGiftConditions(ctx, e.PlayerID, XSLBTypeTower)
	})
	eventbus.Subscribe(s.events, func(ctx context.Context, e TowerLoseEvent) {
		s.checkXianShiLiBaoGiftConditions(ctx, e.PlayerID, XSLBTypeTowerDead)
	})
	eventbus.Subscribe(s.events, func(ctx context.Context, e DungeonLoseEvent) {
		if e.DungeonType == 2 {
			// 主线副本
			s.checkXianShiLiBaoGiftConditions(ctx, e.PlayerID, XSLBTypeMLDungeonDead)
		} else {
			// 秘境副本
			s.checkXianShiLiBaoGiftConditions(ctx, e.PlayerID, XSLBTypeDungeonDead)
		}
	})
}

// getXslbPlayerEntity ports XianShiLiBaoPlayerService.getEntity
// (PlayerOneToOneResetableService): create the row when missing, then run the
// daily reset (daily_time advances to nextDayOTime and daily_limits clears).
func (s *Service) getXslbPlayerEntity(ctx context.Context, pid int64) (*store.XianShiLiBaoPlayer, error) {
	row, err := s.xslbPlayers.Get(ctx, pid)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	if row == nil {
		row = &store.XianShiLiBaoPlayer{
			Pid:             pid,
			DailyLimitsJSON: "{}",
			DailyTime:       now,
			LifeLimitsJSON:  "{}",
		}
		if err := s.xslbPlayers.Insert(ctx, row); err != nil {
			if !store.IsDuplicateKey(err) {
				return nil, err
			}
			if row, err = s.xslbPlayers.Get(ctx, pid); err != nil {
				return nil, err
			}
			if row == nil {
				row = &store.XianShiLiBaoPlayer{
					Pid:             pid,
					DailyLimitsJSON: "{}",
					DailyTime:       now,
					LifeLimitsJSON:  "{}",
				}
			}
		}
	}
	// Java checks now.isAfter(dailyTime) with a second LocalDateTime.now(), so
	// a freshly created row (dailyTime = construction time) is immediately
	// advanced to nextDayOTime as well.
	resetNow := time.Now()
	if resetNow.After(row.DailyTime) {
		row.DailyTime = nextDayOTime(resetNow)
		row.DailyLimitsJSON = "{}"
		if err := s.xslbPlayers.Update(ctx, row); err != nil {
			return nil, err
		}
	}
	return row, nil
}

// xslbActiveGifts ports XianShiLiBaoService.getEntity(playerId, giftId)'s
// cleanup: expired rows (end_time <= now) are deleted, and the remaining rows
// are indexed by gift id (Java's first getEntity call deletes every expired
// gift of the player, later calls hit the JVM cache).
func (s *Service) xslbActiveGifts(ctx context.Context, pid int64) (map[int32]*store.XianShiLiBao, error) {
	gifts, err := s.xslb.ListByPid(ctx, pid)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	var del []int64
	active := map[int32]*store.XianShiLiBao{}
	for _, g := range gifts {
		if !g.EndTime.After(now) {
			del = append(del, g.ID)
			continue
		}
		if active[g.GiftID] == nil {
			active[g.GiftID] = g
		}
	}
	if len(del) > 0 {
		if err := s.xslb.DeleteIDs(ctx, del); err != nil {
			return nil, err
		}
	}
	return active, nil
}

func parseXSLBLimitMap(raw string) map[int32]int32 {
	out := map[int32]int32{}
	if raw != "" {
		_ = json.Unmarshal([]byte(raw), &out)
	}
	return out
}

func encodeXSLBLimitMap(m map[int32]int32) string {
	if m == nil {
		return "{}"
	}
	b, err := json.Marshal(m)
	if err != nil {
		return "{}"
	}
	return string(b)
}

// checkXianShiLiBaoGiftConditions ports XianShiLiBaoService.checkGiftConditions:
// scan the configs of the trigger type, create a gift row for every condition
// met (and not already owned / expired), and push XianShiLiPushDetailMessage.
func (s *Service) checkXianShiLiBaoGiftConditions(ctx context.Context, pid int64, xslbType int32) {
	if s.tables.XianShiLiBao == nil {
		return
	}
	var cfgList []*design.XianShiLiBaoRow
	if xslbType == XSLBTypeAll {
		cfgList = s.tables.XianShiLiBao.All()
	} else {
		list, ok := s.tables.XianShiLiBao.FindInTypeCollector(xslbType)
		if !ok {
			return
		}
		cfgList = list
	}
	player, err := s.players.GetByID(ctx, pid)
	if err != nil {
		slog.Error("xian shi li bao: load player failed", "playerID", pid, "err", err)
		return
	}
	if player == nil {
		return
	}
	xslbPlayer, err := s.getXslbPlayerEntity(ctx, pid)
	if err != nil {
		slog.Error("xian shi li bao: load player data failed", "playerID", pid, "err", err)
		return
	}
	life := parseXSLBLimitMap(xslbPlayer.LifeLimitsJSON)
	daily := parseXSLBLimitMap(xslbPlayer.DailyLimitsJSON)
	active, err := s.xslbActiveGifts(ctx, pid)
	if err != nil {
		slog.Error("xian shi li bao: load gifts failed", "playerID", pid, "err", err)
		return
	}
	updateXslbPlayer := false
	now := time.Now()
	var giftList []*store.XianShiLiBao
	for _, cfg := range cfgList {
		if active[cfg.ID] != nil {
			continue
		}
		if cfg.VipLevel > player.VipLevel {
			continue
		}
		condAt := func(i int) int32 {
			if i < 0 || i >= len(cfg.Condition) {
				return 0
			}
			return cfg.Condition[i]
		}
		flag := false
		switch cfg.Type {
		case 1:
			// 等级礼包
			limitNum := life[cfg.ID]
			if limitNum <= 0 {
				flag = player.Level >= condAt(0)
				if flag {
					life[cfg.ID] = limitNum + 1
					updateXslbPlayer = true
				}
			}
		case 2:
			// 英雄等级礼包
			limitNum := life[cfg.ID]
			if limitNum <= 0 {
				hero, err := s.getHeroEntity(ctx, pid, condAt(0))
				if err != nil {
					slog.Error("xian shi li bao: load hero failed", "playerID", pid, "err", err)
					return
				}
				if hero != nil {
					flag = hero.Level >= condAt(1)
					if flag {
						life[cfg.ID] = limitNum + 1
						updateXslbPlayer = true
					}
				}
			}
		case 3:
			// 主线任务礼包
			limitNum := life[cfg.ID]
			if limitNum <= 0 {
				mp, err := s.loadMainlinePlayer(ctx, pid)
				if err != nil {
					slog.Error("xian shi li bao: load mainline player failed", "playerID", pid, "err", err)
					return
				}
				flag = mp.finish[condAt(1)]
				if flag {
					life[cfg.ID] = limitNum + 1
					updateXslbPlayer = true
				}
			}
		case 5:
			// 金币礼包
			limitNum := daily[cfg.Type]
			if limitNum < 3 && player.Gold < int64(condAt(0)) {
				daily[cfg.Type] = limitNum + 1
				updateXslbPlayer = true
				flag = true
			}
		case 6:
			// 通天塔礼包: layer of tower type condition[0] equals condition[1]
			tower, err := s.getTowerEntity(ctx, pid)
			if err != nil {
				slog.Error("xian shi li bao: load tower failed", "playerID", pid, "err", err)
				return
			}
			layer := towerLayerOf(tower, condAt(0))
			if layer == condAt(1) {
				flag = true
			}
		case 7:
			// 主线野外死亡礼包
			mp, err := s.loadMainlinePlayer(ctx, pid)
			if err != nil {
				slog.Error("xian shi li bao: load mainline player failed", "playerID", pid, "err", err)
				return
			}
			limitNum := daily[cfg.Type]
			if limitNum < 1 && mp.row.AllDeadNum >= condAt(0) {
				daily[cfg.Type] = limitNum + 1
				updateXslbPlayer = true
				flag = true
			}
		case 8:
			// 仙玉招募礼包
			limitNum := daily[cfg.Type]
			if limitNum < 3 && player.Diamond < int64(condAt(0)) {
				daily[cfg.Type] = limitNum + 1
				updateXslbPlayer = true
				flag = true
			}
		case 9, 10, 11, 12:
			if xslbType == XSLBTypeAll && cfg.VipLevel <= 0 {
				flag = false
			} else {
				flag = true
			}
		}
		if flag {
			giftList = append(giftList, &store.XianShiLiBao{
				Pid:     pid,
				GiftID:  cfg.ID,
				Buy:     false,
				EndTime: now.Add(time.Duration(cfg.Countdown) * time.Minute),
			})
		}
	}
	if updateXslbPlayer {
		xslbPlayer.DailyLimitsJSON = encodeXSLBLimitMap(daily)
		xslbPlayer.LifeLimitsJSON = encodeXSLBLimitMap(life)
		if err := s.xslbPlayers.Update(ctx, xslbPlayer); err != nil {
			slog.Error("xian shi li bao: save player data failed", "playerID", pid, "err", err)
		}
	}
	s.addXianShiLiBao(ctx, pid, giftList)
}

// addXianShiLiBao ports XianShiLiBaoService.addXianShiLiBao: insert the new
// gifts and push XianShiLiPushDetailMessage.
func (s *Service) addXianShiLiBao(ctx context.Context, pid int64, giftList []*store.XianShiLiBao) {
	if s.cfg != nil && s.cfg.GameArraignType {
		player, err := s.players.GetByID(ctx, pid)
		if err == nil && player != nil && player.LoginDeviceType == "IOS" {
			return
		}
	}
	if len(giftList) == 0 {
		return
	}
	if err := s.xslb.Insert(ctx, giftList); err != nil {
		slog.Error("xian shi li bao: insert failed", "playerID", pid, "err", err)
		return
	}
	msg := &pb.XianShiLiPushDetailMessage{}
	for _, g := range giftList {
		msg.GiftDetail = append(msg.GiftDetail, buildPbXianShiLiBao(g))
	}
	s.pushToPlayer(pid, msg)
}

func buildPbXianShiLiBao(g *store.XianShiLiBao) *pb.PbXianShiLiBao {
	return &pb.PbXianShiLiBao{
		GiftId:  g.GiftID,
		Buy:     g.Buy,
		EndTime: g.EndTime.UnixMilli(),
	}
}

// PushXianShiLiBao ports XianShiLiBaoHandler.pushInfo: XianShiLiBaoInfoResponse
// with the unexpired, unbought gifts of the player.
func (s *Service) PushXianShiLiBao(ctx context.Context, playerID int64) (proto.Message, error) {
	list, err := s.xslb.ListByPid(ctx, playerID)
	if err != nil {
		return nil, err
	}
	resp := &pb.XianShiLiBaoInfoResponse{}
	if s.cfg != nil && s.cfg.GameArraignType {
		player, err := s.players.GetByID(ctx, playerID)
		if err != nil {
			return nil, err
		}
		if player != nil && player.LoginDeviceType == "IOS" {
			return resp, nil
		}
	}
	now := time.Now()
	for _, g := range list {
		if now.After(g.EndTime) || g.Buy {
			continue
		}
		resp.GiftDetail = append(resp.GiftDetail, buildPbXianShiLiBao(g))
	}
	return resp, nil
}
