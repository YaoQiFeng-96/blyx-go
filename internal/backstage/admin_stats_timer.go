package backstage

import (
	"context"
	"log/slog"
	"time"
)

// statsTimerLoop ports backstage PlayerTimer: every 10 seconds check
// system_counter remain_time / ltv_time / pay_remain_time and run the daily
// retention / LTV / pay retention aggregations.
func (s *Server) statsTimerLoop(stop <-chan struct{}) {
	timer := time.NewTimer(time.Second)
	defer timer.Stop()
	select {
	case <-stop:
		return
	case <-timer.C:
	}
	run := func() {
		ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
		defer cancel()
		s.runBackstagePlayerSchedule(ctx)
	}
	run()
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-stop:
			return
		case <-ticker.C:
			run()
		}
	}
}

func (s *Server) runBackstagePlayerSchedule(ctx context.Context) {
	sc, err := getOrCreateSystemCounter(ctx, s.store.db)
	if err != nil {
		slog.Error("backstage player timer: load system_counter failed", "err", err)
		return
	}
	now := time.Now()
	nowMs := now.UnixMilli()
	if nowMs >= sc.RemainTime {
		sc.RemainTime = tomorrowZeroMillis(now)
		if err := updateSystemCounter(ctx, s.store.db, sc); err != nil {
			slog.Error("backstage player timer: update remain_time failed", "err", err)
		} else {
			func() {
				defer func() {
					if r := recover(); r != nil {
						slog.Error("backstage remain panic", "panic", r)
					}
				}()
				_ = s.countRemain(ctx, todayZeroMillis(now))
			}()
		}
	}
	if nowMs >= sc.LtvTime {
		sc.LtvTime = nowMs + 12*millisPerHour
		if err := updateSystemCounter(ctx, s.store.db, sc); err != nil {
			slog.Error("backstage player timer: update ltv_time failed", "err", err)
		} else {
			func() {
				defer func() {
					if r := recover(); r != nil {
						slog.Error("backstage ltv panic", "panic", r)
					}
				}()
				_ = s.countLTV(ctx, todayZeroMillis(now))
			}()
		}
	}
	if nowMs >= sc.PayRemainTime {
		sc.PayRemainTime = tomorrowZeroMillis(now)
		if err := updateSystemCounter(ctx, s.store.db, sc); err != nil {
			slog.Error("backstage player timer: update pay_remain_time failed", "err", err)
		} else {
			func() {
				defer func() {
					if r := recover(); r != nil {
						slog.Error("backstage pay remain panic", "panic", r)
					}
				}()
				_ = s.countPayRemain(ctx, todayZeroMillis(now))
			}()
		}
	}
}
