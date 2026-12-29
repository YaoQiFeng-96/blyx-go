package game

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/YaoQiFeng-96/blyx-go/internal/backstage"
	"github.com/YaoQiFeng-96/blyx-go/internal/store"
)

// playerOnlineBucket mirrors PlayerOnlineEnum: time is in seconds
// (time * ONE_MINUTE_SECOND).
var playerOnlineBuckets = []struct {
	seconds int32
	desc    string
}{
	{5 * 60, "0-5分钟"},
	{10 * 60, "5-10分钟"},
	{15 * 60, "10-15分钟"},
	{20 * 60, "15-20分钟"},
	{25 * 60, "20-25分钟"},
	{30 * 60, "25-30分钟"},
	{40 * 60, "30-40分钟"},
	{50 * 60, "40-60分钟"},
	{60 * 60, "50-60分钟"},
	{120 * 60, "1-2小时"},
	{240 * 60, "2-4小时"},
	{360 * 60, "4-6小时"},
	{480 * 60, "6-8小时"},
	{600 * 60, "8-10小时"},
	{14400 * 60, "10小时以上"},
}

// playerStatsState ports PlayerContextManager counters + PlayerService.onlineCount.
type playerStatsState struct {
	mu           sync.Mutex
	maxOnline    int32
	minOnline    int32
	createNum    int32
	loginNum     map[int64]struct{}
	maxOnline5   int32
	maxNewComer5 int32
	newComers    map[int64]struct{}
	online       map[int64]struct{}
	onlineCount  map[int64]struct{}
	freshPlayers []*store.Player
}

func newPlayerStatsState() playerStatsState {
	return playerStatsState{
		loginNum:    map[int64]struct{}{},
		newComers:   map[int64]struct{}{},
		online:      map[int64]struct{}{},
		onlineCount: map[int64]struct{}{},
	}
}

// addOnline ports PlayerContextManager.addToOnline + the login handler's
// onlineCount.put.
func (s *Service) statsAddOnline(playerID int64, isNewComer bool) {
	st := &s.stats
	st.mu.Lock()
	defer st.mu.Unlock()
	st.online[playerID] = struct{}{}
	if int32(len(st.online)) > st.maxOnline {
		st.maxOnline = int32(len(st.online))
	}
	if int32(len(st.online)) > st.maxOnline5 {
		st.maxOnline5 = int32(len(st.online))
	}
	if isNewComer {
		st.newComers[playerID] = struct{}{}
		if int32(len(st.newComers)) > st.maxNewComer5 {
			st.maxNewComer5 = int32(len(st.newComers))
		}
		st.createNum++
	}
	st.loginNum[playerID] = struct{}{}
	st.onlineCount[playerID] = struct{}{}
}

// removeOnline ports PlayerContextManager.removeFromOnline.
func (s *Service) statsRemoveOnline(playerID int64) {
	st := &s.stats
	st.mu.Lock()
	defer st.mu.Unlock()
	if _, ok := st.online[playerID]; !ok {
		return
	}
	delete(st.online, playerID)
	if int32(len(st.online)) < st.minOnline {
		st.minOnline = int32(len(st.online))
	}
	delete(st.newComers, playerID)
}

func (s *Service) statsResetCounter() {
	st := &s.stats
	st.mu.Lock()
	defer st.mu.Unlock()
	st.maxOnline = int32(len(st.online))
	st.minOnline = int32(len(st.online))
	st.createNum = 0
	st.loginNum = map[int64]struct{}{}
}

func (s *Service) statsResetCounter5() {
	st := &s.stats
	st.mu.Lock()
	defer st.mu.Unlock()
	st.maxOnline5 = int32(len(st.online))
	st.maxNewComer5 = int32(len(st.newComers))
}

func (s *Service) addFreshPlayer(p *store.Player) {
	if p == nil {
		return
	}
	st := &s.stats
	st.mu.Lock()
	st.freshPlayers = append(st.freshPlayers, p)
	st.mu.Unlock()
}

// onPlayerLoginStats ports the login-path bookkeeping: addToOnline, onlineCount,
// freshPlayers (create), and PlayerLogger listeners for PlayerCreateEvent /
// PlayerLoginEvent.
func (s *Service) onPlayerLoginStats(ctx context.Context, p *store.Player, isCreate bool) {
	if p == nil {
		return
	}
	s.statsAddOnline(p.ID, isCreate)
	if s.playerStatsLogs == nil {
		return
	}
	createPay := int32(0)
	if p.CreatePay {
		createPay = 1
	}
	if isCreate {
		if err := s.playerStatsLogs.InsertCreateLog(ctx, &store.PlayerCreateLog{
			Pid:        p.ID,
			OpenID:     p.OpenID,
			Nick:       p.Nick,
			DeviceType: p.LoginDeviceType,
			BornTime:   p.InsertTime,
			IP:         p.LoginIP,
			ChannelID:  p.CreateChannel,
		}); err != nil {
			slog.Error("player create log insert failed", "playerID", p.ID, "err", err)
		}
	}
	if err := s.playerStatsLogs.InsertLoginLog(ctx, &store.PlayerLoginLog{
		Pid:        p.ID,
		OpenID:     p.OpenID,
		Nick:       p.Nick,
		Level:      p.Level,
		LoginTime:  p.LastLoginTime,
		DeviceType: p.LoginDeviceType,
		BornTime:   p.InsertTime,
		IP:         p.LoginIP,
		ChannelID:  p.CreateChannel,
		CreatePay:  createPay,
	}); err != nil {
		slog.Error("player login log insert failed", "playerID", p.ID, "err", err)
	}
}

// RunPlayerStatsMinute ports PlayerTimer task1
// (recordTimeLog/recordOnlineLog/recordeScatterLog).
func (s *Service) RunPlayerStatsMinute(ctx context.Context) {
	s.recordTimeLog(ctx)
	s.recordOnlineLog(ctx)
	s.recordeScatterLog(ctx)
}

// recordTimeLog ports PlayerService.recordTimeLog: advance online_count_time to
// the next half-hour boundary > now (step 30min, max 10 steps) when due.
func (s *Service) recordTimeLog(ctx context.Context) {
	now := time.Now()
	due := false
	_, err := s.mutateServerInfo(ctx, func(si *store.ServerInfo) bool {
		if !si.OnlineCountTime.IsZero() && now.Before(si.OnlineCountTime) {
			return false
		}
		y, m, d := now.Date()
		currHour := time.Date(y, m, d, now.Hour(), 0, 0, 0, now.Location()).UnixMilli()
		nowMs := now.UnixMilli()
		for i := 0; i < 10; i++ {
			currHour += millisPerHour() / 2
			if currHour > nowMs {
				break
			}
		}
		si.OnlineCountTime = time.UnixMilli(currHour).In(now.Location())
		due = true
		return true
	})
	if err != nil {
		slog.Warn("recordTimeLog update server_info failed", "err", err)
		return
	}
	if !due {
		return
	}
	s.saveTimeLog(ctx)
}

func (s *Service) saveTimeLog(ctx context.Context) {
	now := time.Now()
	st := &s.stats
	st.mu.Lock()
	maxOnline := st.maxOnline
	minOnline := st.minOnline
	createNum := st.createNum
	loginNum := int32(len(st.loginNum))
	st.mu.Unlock()
	if s.playerStatsLogs != nil {
		if err := s.playerStatsLogs.InsertTimeLog(ctx, &store.PlayerTimeLog{
			DateStr:    now.Format("2006-01-02"),
			TimePeriod: now.Format("15:04"),
			MinOnline:  minOnline,
			MaxOnline:  maxOnline,
			CreateNum:  createNum,
			LoginNum:   loginNum,
		}); err != nil {
			slog.Error("player time log insert failed", "err", err)
		}
	}
	s.statsResetCounter()
}

// recordOnlineLog ports PlayerService.recordOnlineLog (30 min cadence).
func (s *Service) recordOnlineLog(ctx context.Context) {
	now := time.Now()
	due := false
	_, err := s.mutateServerInfo(ctx, func(si *store.ServerInfo) bool {
		if !si.Online5minuteTime.IsZero() && now.Before(si.Online5minuteTime) {
			return false
		}
		si.Online5minuteTime = now.Add(30 * time.Minute)
		due = true
		return true
	})
	if err != nil {
		slog.Warn("recordOnlineLog update server_info failed", "err", err)
		return
	}
	if !due {
		return
	}
	s.saveOnlineLog(ctx)
}

func (s *Service) saveOnlineLog(ctx context.Context) {
	now := time.Now()
	nowMs := now.UnixMilli()
	dateStr := now.Format("2006-01-02")
	zeroTime := localDayZeroMillis(now)
	timePeriod := int32((nowMs - zeroTime) / (30 * millisPerMinute()))
	st := &s.stats
	st.mu.Lock()
	onlineNum := st.maxOnline5
	newOnlineNum := st.maxNewComer5
	st.mu.Unlock()
	if s.playerStatsLogs != nil {
		if err := s.playerStatsLogs.InsertOnlineLog(ctx, &store.PlayerOnlineLog{
			DateStr:      dateStr,
			TimePeriod:   timePeriod,
			OnlineNum:    onlineNum,
			NewOnlineNum: newOnlineNum,
		}); err != nil {
			slog.Error("player online log insert failed", "err", err)
		}
	}
	s.statsResetCounter5()
}

// recordeScatterLog ports PlayerService.recordeScatterLog (daily 05:05).
func (s *Service) recordeScatterLog(ctx context.Context) {
	now := time.Now()
	due := false
	_, err := s.mutateServerInfo(ctx, func(si *store.ServerInfo) bool {
		if !si.OnlineScatterTime.IsZero() && now.Before(si.OnlineScatterTime) {
			return false
		}
		si.OnlineScatterTime = nextDayOTime(now).Add(5 * time.Minute)
		due = true
		return true
	})
	if err != nil {
		slog.Warn("recordeScatterLog update server_info failed", "err", err)
		return
	}
	if !due {
		return
	}
	s.saveScatterLog(ctx)
}

func (s *Service) saveScatterLog(ctx context.Context) {
	now := time.Now()
	st := &s.stats
	st.mu.Lock()
	ids := make([]int64, 0, len(st.onlineCount))
	for pid := range st.onlineCount {
		ids = append(ids, pid)
	}
	onlineBase := int32(len(st.onlineCount))
	st.onlineCount = map[int64]struct{}{}
	st.mu.Unlock()

	counts := map[int]int32{}
	for _, pid := range ids {
		p, err := s.players.GetByID(ctx, pid)
		if err != nil {
			slog.Warn("saveScatterLog load player failed", "playerID", pid, "err", err)
			continue
		}
		if p == nil {
			continue
		}
		// Java PlayerService.getEntity resets dailyOnline when dailyTime passed.
		if !p.DailyTime.IsZero() && now.After(p.DailyTime) {
			p.DailyTime = nextDayOTime(now)
			p.DailyOnline = 0
			if err := s.players.Update(ctx, p); err != nil {
				slog.Warn("saveScatterLog reset daily online failed", "playerID", pid, "err", err)
			}
		}
		for i, b := range playerOnlineBuckets {
			if p.DailyOnline < b.seconds {
				counts[i]++
				break
			}
		}
	}
	yesterday := now.Add(-24 * time.Hour)
	date := int32(yesterday.Year()*10000 + int(yesterday.Month())*100 + yesterday.Day())
	logs := make([]*store.PlayerScatterLog, 0, len(counts))
	for i, b := range playerOnlineBuckets {
		if n := counts[i]; n > 0 {
			logs = append(logs, &store.PlayerScatterLog{
				Date:           date,
				TimePeriod:     b.seconds,
				TimePeriodText: b.desc,
				OnlineNum:      n,
				OnlineBase:     onlineBase,
			})
		}
	}
	if s.playerStatsLogs != nil {
		if err := s.playerStatsLogs.InsertScatterLogs(ctx, logs); err != nil {
			slog.Error("player scatter log insert failed", "err", err)
		}
	}
}

// RunPlayerStatsReport ports PlayerTimer task2: reportCreateTiming (and
// reportToBackstage; player snapshots are already sent immediately by
// reportPlayer).
func (s *Service) RunPlayerStatsReport(ctx context.Context) {
	s.reportCreateTiming()
}

func (s *Service) reportCreateTiming() {
	st := &s.stats
	st.mu.Lock()
	fresh := st.freshPlayers
	st.freshPlayers = nil
	st.mu.Unlock()
	if len(fresh) == 0 || s.reporter == nil {
		return
	}
	table := backstage.LoginTimingTable{Datas: make([]backstage.LoginTimingData, 0, len(fresh))}
	for _, p := range fresh {
		var t int64
		if !p.InsertTime.IsZero() {
			t = p.InsertTime.UnixMilli()
		}
		table.Datas = append(table.Datas, backstage.LoginTimingData{
			ChannelID: p.CreateChannel,
			OpenID:    p.OpenID,
			Timing:    18,
			Time:      t,
		})
	}
	s.reporter.ReportLoginTiming(table)
	slog.Info("向后台上报创号打点数量", "count", len(table.Datas))
}

// PlayerStatsStop ports PlayerService.stop: save pending counters and report
// fresh players before process exit.
func (s *Service) PlayerStatsStop(ctx context.Context) {
	s.saveTimeLog(ctx)
	s.saveScatterLog(ctx)
	s.saveOnlineLog(ctx)
	s.reportCreateTiming()
}

// RunServerResume ports ServerTimer task2 / ServerInfoService.runForResume.
// It is meant to be called every 10 seconds by the scheduler.
func (s *Service) RunServerResume(ctx context.Context) {
	now := time.Now()
	due := false
	_, err := s.mutateServerInfo(ctx, func(si *store.ServerInfo) bool {
		if !si.ResumeCountTime.IsZero() && !now.After(si.ResumeCountTime) {
			return false
		}
		y, m, d := now.Date()
		si.ResumeCountTime = time.Date(y, m, d, 0, 0, 0, 0, now.Location()).AddDate(0, 0, 1)
		due = true
		return true
	})
	if err != nil {
		slog.Warn("runForResume update server_info failed", "err", err)
		return
	}
	if !due {
		return
	}
	s.resumeCount(ctx, now)
}

// resumeCount ports ServerInfoService.resumeCount: aggregate yesterday's
// player/login/recharge stats into server_resume_log.
func (s *Service) resumeCount(ctx context.Context, millisTime time.Time) {
	loc := millisTime.Location()
	dateStr := millisTime.Add(-24 * time.Hour).Format("20060102")
	y, m, d := millisTime.Date()
	todayZero := time.Date(y, m, d, 0, 0, 0, 0, loc)
	yesterdayZero := todayZero.AddDate(0, 0, -1)

	var playerNum, newPlayerNum int64
	if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM player WHERE insert_time <= ?", todayZero).Scan(&playerNum); err != nil {
		slog.Error("resumeCount count player failed", "err", err)
		return
	}
	if err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM player WHERE insert_time >= ? AND insert_time <= ?", yesterdayZero, todayZero).Scan(&newPlayerNum); err != nil {
		slog.Error("resumeCount count new player failed", "err", err)
		return
	}
	var loginPlayerNum, loginNum int64
	table := "player_login_log_" + yesterdayZero.Format("200601")
	if s.playerStatsLogs != nil {
		var err error
		loginPlayerNum, loginNum, err = s.playerStatsLogs.CountLoginLogs(ctx, table, yesterdayZero, todayZero)
		if err != nil {
			slog.Error("resumeCount count login logs failed", "table", table, "err", err)
			return
		}
	}
	oldLoginNum := loginPlayerNum - newPlayerNum

	rows, err := s.db.QueryContext(ctx, "SELECT COALESCE(player_id,0), COALESCE(pay_money,0), COALESCE(product_id,0) FROM recharge WHERE status = 1 AND COALESCE(`test`,'false') <> 'true' AND insert_time >= ? AND insert_time <= ?", yesterdayZero, todayZero)
	if err != nil {
		slog.Error("resumeCount query recharge failed", "err", err)
		return
	}
	defer rows.Close()
	playerSet := map[int64]struct{}{}
	var rechargeNum, rechargeForDiamond int64
	for rows.Next() {
		var pid, payMoney int64
		var productID int32
		if err := rows.Scan(&pid, &payMoney, &productID); err != nil {
			slog.Error("resumeCount scan recharge failed", "err", err)
			return
		}
		playerSet[pid] = struct{}{}
		rechargeNum += payMoney
		if s.tables != nil && s.tables.RechargeProduct != nil {
			if cfg := s.tables.RechargeProduct.Get(productID); cfg != nil && cfg.ProductType == RechargeProductTypeNormal {
				rechargeForDiamond += payMoney
			}
		}
	}
	if err := rows.Err(); err != nil {
		slog.Error("resumeCount iterate recharge failed", "err", err)
		return
	}
	if s.playerStatsLogs == nil {
		return
	}
	if err := s.playerStatsLogs.UpsertResumeLog(ctx, &store.ServerResumeLog{
		DateStr:            dateStr,
		PlayerNum:          playerNum,
		NewPlayerNum:       newPlayerNum,
		LoginPlayerNum:     loginPlayerNum,
		LoginNum:           loginNum,
		OldLoginNum:        oldLoginNum,
		RechargeNum:        rechargeNum,
		RechargePlayerNum:  int64(len(playerSet)),
		RechargeForDiamond: rechargeForDiamond,
	}); err != nil {
		slog.Error("resumeCount upsert resume log failed", "err", err)
		return
	}
	slog.Info("统计游戏汇总数据完成", "date", dateStr)
}

func localDayZeroMillis(now time.Time) int64 {
	y, m, d := now.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, now.Location()).UnixMilli()
}

func millisPerHour() int64   { return 60 * 60 * 1000 }
func millisPerMinute() int64 { return 60 * 1000 }
