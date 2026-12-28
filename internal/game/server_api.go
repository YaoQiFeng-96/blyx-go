package game

import (
	"context"
	"fmt"
	"log/slog"
	"runtime"
	"time"

	"github.com/YaoQiFeng-96/blyx-go/internal/backstage"
	"github.com/YaoQiFeng-96/blyx-go/internal/store"
)

// Server API response codes (pojo ServerResponseCode).
const (
	ServerCodeSuccess      int32 = 0
	ServerCodeFail         int32 = 1
	ServerCodeServerOpened int32 = 100001
)

// mutateServerInfo serializes load-modify-write updates of the main server_info
// row across the heartbeat, server API and statistics timers.
func (s *Service) mutateServerInfo(ctx context.Context, fn func(si *store.ServerInfo) bool) (*store.ServerInfo, error) {
	s.serverInfoMu.Lock()
	defer s.serverInfoMu.Unlock()
	si, err := s.mainServerInfo(ctx)
	if err != nil {
		return nil, err
	}
	if !fn(si) {
		return si, nil
	}
	if err := s.serverInfo.Update(ctx, si); err != nil {
		return nil, err
	}
	return si, nil
}

// ServerOpenNow ports game ServerApi.openNow: ignore expected open time and
// open immediately. Returns ServerCodeServerOpened when already open.
func (s *Service) ServerOpenNow(ctx context.Context) (int32, error) {
	code := ServerCodeSuccess
	_, err := s.mutateServerInfo(ctx, func(si *store.ServerInfo) bool {
		now := time.Now()
		if si.OpenTime.Before(now) || si.Opened {
			code = ServerCodeServerOpened
			return false
		}
		si.OpenTime = now
		return true
	})
	if err != nil {
		return ServerCodeFail, err
	}
	return code, nil
}

// ServerSetOpenTime ports game ServerApi.setOpenTime.
func (s *Service) ServerSetOpenTime(ctx context.Context, openTime time.Time) (int32, error) {
	code := ServerCodeSuccess
	_, err := s.mutateServerInfo(ctx, func(si *store.ServerInfo) bool {
		now := time.Now()
		if si.OpenTime.Before(now) || si.Opened {
			code = ServerCodeServerOpened
			return false
		}
		si.OpenTime = openTime.In(now.Location())
		return true
	})
	if err != nil {
		return ServerCodeFail, err
	}
	return code, nil
}

// ServerSetMaintain ports game ServerApi.maintain: update server_info.maintain
// and kick all online players with LogoutMaintain when entering maintenance.
func (s *Service) ServerSetMaintain(ctx context.Context, maintain bool) (int32, error) {
	_, err := s.mutateServerInfo(ctx, func(si *store.ServerInfo) bool {
		si.Maintain = maintain
		return true
	})
	if err != nil {
		return ServerCodeFail, err
	}
	if maintain && s.onlineLister != nil {
		for _, pid := range s.onlineLister() {
			if s.kicker != nil {
				s.kicker(pid, LogoutMaintain)
			} else {
				slog.Info("server maintain kick skipped, kicker nil", "playerID", pid)
			}
		}
	}
	slog.Info("收到服务器维护通知", "maintain", maintain)
	return ServerCodeSuccess, nil
}

// SetLogoutKicker wires the gateway's forced logout (Java
// PlayerActorPool.tell(LogoutInternalMessage)).
func (s *Service) SetLogoutKicker(fn func(playerID int64, logoutType int32)) { s.kicker = fn }

// ServerLifecycle ports ServerInfoService.runForOpen + runForHeartBeat. It is
// meant to be called once per second by the scheduler.
func (s *Service) ServerLifecycle(ctx context.Context) {
	now := time.Now()
	openedNow := false
	heartbeatNow := false
	changed := false
	var openTime time.Time
	_, err := s.mutateServerInfo(ctx, func(si *store.ServerInfo) bool {
		if !si.Opened && now.After(si.OpenTime) {
			si.Opened = true
			openedNow = true
			changed = true
		}
		// Java TimeSetting.needReset(heartBeatTime): nowTime.isAfter(resetTime)
		if now.After(si.HeartBeatTime) {
			si.HeartBeatTime = now.Add(60 * time.Second)
			heartbeatNow = true
			changed = true
		}
		openTime = si.OpenTime
		return changed
	})
	if err != nil {
		slog.Warn("server lifecycle update serverInfo failed", "err", err)
		return
	}
	if openedNow {
		slog.Info(fmt.Sprintf("服务器%d执行开服逻辑，开服时间%s", s.cfg.GameServerID, openTime.Format("2006-01-02T15:04:05")))
	}
	if heartbeatNow {
		s.reportRuntimeHeartBeat(ctx, true, false)
	}
}

// ServerStopReport ports ServerInfoService.stop(): report running=false with
// empty memory strings (backstage keeps the previous memory values).
func (s *Service) ServerStopReport(ctx context.Context) {
	s.reportRuntimeHeartBeat(ctx, false, true)
}

func (s *Service) reportRuntimeHeartBeat(ctx context.Context, running, emptyMemory bool) {
	if s.reporter == nil {
		return
	}
	form := backstage.ServerRuntimeReport{
		PlatformID: int64(s.cfg.PlatformID),
		ServerID:   int32(s.cfg.GameServerID),
		Running:    running,
	}
	if n, err := s.players.Count(ctx); err == nil {
		form.PlayerNum = int32(n)
	} else {
		slog.Warn("server heartbeat count players failed", "err", err)
	}
	if s.onlineLister != nil {
		form.OnlineNum = int32(len(s.onlineLister()))
	}
	// Java BattleManager.getTotalBattleNum/getCurrBattleNum; Go battle state is
	// per-player and not tracked in a global manager yet.
	if running && !emptyMemory {
		fillRuntimeMemory(&form)
	}
	s.reporter.ReportHeartBeat(form)
}

func fillRuntimeMemory(form *backstage.ServerRuntimeReport) {
	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)
	maxMem := int64(ms.Sys)
	total := int64(ms.HeapSys)
	free := int64(ms.HeapIdle)
	used := total - free
	if used < 0 {
		used = 0
	}
	left := maxMem - used
	if left < 0 {
		left = 0
	}
	form.MaxMemory = formatMemSize(maxMem)
	form.FreeMemory = formatMemSize(free)
	form.TotalMemory = formatMemSize(total)
	form.UsedMemory = formatMemSize(used)
	form.LeftMemory = formatMemSize(left)
}

// formatMemSize mirrors JvmUtil.formetSize (DecimalFormat "#.00" + B/K/M/G).
func formatMemSize(size int64) string {
	switch {
	case size < 1024:
		return fmt.Sprintf("%.2fB", float64(size))
	case size < 1048576:
		return fmt.Sprintf("%.2fK", float64(size)/1024)
	case size < 1073741824:
		return fmt.Sprintf("%.2fM", float64(size)/1048576)
	default:
		return fmt.Sprintf("%.2fG", float64(size)/1073741824)
	}
}
