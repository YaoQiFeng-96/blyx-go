// Command gameserver is the Go rewrite of X1GameServer.
package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"google.golang.org/protobuf/proto"

	"github.com/YaoQiFeng-96/blyx-go/internal/config"
	"github.com/YaoQiFeng-96/blyx-go/internal/crossclient"
	"github.com/YaoQiFeng-96/blyx-go/internal/design"
	"github.com/YaoQiFeng-96/blyx-go/internal/game"
	"github.com/YaoQiFeng-96/blyx-go/internal/gameapi"
	"github.com/YaoQiFeng-96/blyx-go/internal/gateway"
	"github.com/YaoQiFeng-96/blyx-go/internal/handler"
	"github.com/YaoQiFeng-96/blyx-go/internal/logx"
	"github.com/YaoQiFeng-96/blyx-go/internal/protocol"
	"github.com/YaoQiFeng-96/blyx-go/internal/redisx"
	"github.com/YaoQiFeng-96/blyx-go/internal/schedule"
	"github.com/YaoQiFeng-96/blyx-go/internal/session"
	"github.com/YaoQiFeng-96/blyx-go/internal/store"
)

func main() {
	cfgPath := flag.String("c", "configs/gameserver.properties", "path to gameserver properties")
	logLevel := flag.String("log", "info", "log level: debug/info/warn/error")
	cleanInterval := flag.Duration("clean-interval", 10*time.Minute, "interval of MainlineTimer cleanBattle loop (default 10m)")
	flag.Parse()

	logx.Init(*logLevel)

	cfg, err := config.Load(*cfgPath)
	if err != nil {
		slog.Error("load config failed", "path", *cfgPath, "err", err)
		os.Exit(1)
	}
	if cfg.MySQLDSN == "" {
		slog.Error("mysql dsn is empty: need alias \"game\" in database.db referenced by database.config.file")
		os.Exit(1)
	}
	db, err := store.Open(cfg.MySQLDSN)
	if err != nil {
		slog.Error("open mysql failed", "err", err)
		os.Exit(1)
	}
	defer db.Close()

	tables, err := design.LoadTables(cfg.CSVPath)
	if err != nil {
		slog.Error("load design tables failed", "csvPath", cfg.CSVPath, "err", err)
		os.Exit(1)
	}
	tables.Maps = design.LoadMapCache(cfg.MapPath)
	slog.Info("map cache loaded", "dir", cfg.MapPath, "files", len(tables.Maps.Files))

	svc := game.NewService(cfg, db, tables)

	// Java PlayerService.start(): expose player snapshots to cross-server in
	// Redis DB (player:<serverId>:players hash).
	var redis *redisx.Client
	if cfg.Redis.Host != "" {
		redis = redisx.New(cfg.Redis.Host, cfg.Redis.Port, cfg.Redis.Password, cfg.Redis.DB)
		svc.InitPlayerSnapshotRedis(context.Background(), redis)
	}

	reg := handler.NewRegistry()
	handler.RegisterPlayer(reg, svc)
	handler.RegisterModules(reg, svc)

	idle := time.Duration(cfg.NettyIdleSec) * time.Second
	srv := gateway.New(fmt.Sprintf(":%d", cfg.Port), idle, reg, func(sess *session.Session, logoutType int32) {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		svc.Logout(ctx, sess.PlayerID(), logoutType)
	})
	if err := srv.Start(); err != nil {
		slog.Error("start gateway failed", "addr", srv.Addr(), "err", err)
		os.Exit(1)
	}
	// Tips DevTips come from YLanguageTips_LanguageTips (Java TipsHelper
	// language + LanguageTipsCache.getText).
	if tables.LanguageTips != nil {
		lang := cfg.Language
		srv.SetTipsText(func(code int32) (string, bool) {
			return tables.LanguageTips.Lookup(lang, strconv.Itoa(int(code)))
		})
	}
	// Async pushes from game services (ThingChangeMessage, ...) go to the
	// online session of the player (Java: playerContextManager.push).
	svc.SetPusher(func(playerID int64, msg proto.Message) {
		if sess := srv.OnlineSession(playerID); sess != nil {
			sess.SendPush(msg)
		}
	})
	svc.SetOnlineChecker(func(playerID int64) bool {
		return srv.OnlineSession(playerID) != nil
	})
	svc.SetOnlineLister(srv.OnlinePlayerIDs)
	svc.SetLogoutKicker(func(playerID int64, logoutType int32) {
		if sess := srv.OnlineSession(playerID); sess != nil {
			srv.RequestLogout(sess, logoutType)
		}
	})
	svc.SetForbidKicker(func(playerID int64, forbidEndTime int64) {
		if sess := srv.OnlineSession(playerID); sess != nil {
			srv.RequestLogoutForbid(sess, forbidEndTime)
		}
	})
	svc.SetBroadcaster(srv.BroadcastPush)
	// Cross-server connection (Java CrossContextManager): async player/cross
	// responses are written directly to the player's gateway session.
	svc.SetRawSender(func(playerID int64, msgID, protoID int32, payload []byte) bool {
		sess := srv.OnlineSession(playerID)
		if sess == nil {
			return false
		}
		data, err := protocol.EncodeWrapper(msgID, protoID, payload)
		if err != nil {
			return false
		}
		return sess.SendRaw(data) == nil
	})
	var crossClient *crossclient.Client
	if cfg.CrossIP != "" && cfg.CrossPort > 0 {
		crossClient = crossclient.New(net.JoinHostPort(cfg.CrossIP, strconv.Itoa(cfg.CrossPort)), int32(cfg.GameServerID), cfg.SubServerIDs)
		svc.SetCrossClient(crossClient)
		crossClient.SetHandler(svc)
		crossClient.Start()
	}
	// Embedded HTTP API (Java game server server.port): recharge callback,
	// virtual recharge and recharge product config update.
	var apiSrv *gameapi.Server
	if cfg.HTTPPort > 0 {
		apiSrv = gameapi.New(svc)
		apiSrv.SetHotfixFolders(cfg.GameFixClazzFolder, cfg.GameFixDesignFolder)
		if err := apiSrv.Start(cfg.HTTPPort); err != nil {
			slog.Error("start game api http server failed", "port", cfg.HTTPPort, "err", err)
			os.Exit(1)
		}
		slog.Info("game api http server started", "addr", apiSrv.Addr())
	}
	// Java MailSystemService.start(): mail_system rows with post_time 0 take
	// insert_time as post_time at startup.
	if err := svc.FixMailSystemPostTime(context.Background()); err != nil {
		slog.Error("fix mail_system post_time failed", "err", err)
	}
	// Java PromotionControlService.start(): init promotion_control rows for
	// every ActiveTemplate row whose logic service is registered.
	if err := svc.InitPromotions(context.Background()); err != nil {
		slog.Error("init promotions failed", "err", err)
	}
	slog.Info("gameserver (go) started",
		"port", cfg.Port,
		"serverID", cfg.GameServerID,
		"platformID", cfg.PlatformID,
		"handlers", reg.Len(),
		"idleSec", cfg.NettyIdleSec,
		"debugMode", cfg.DebugMode,
	)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	// MainlineTimer: initial delay 0 (LoopTask executes immediately), then
	// fixed delay 10 minutes.
	sched := schedule.New()
	sched.AddLoop("MainlineTimer-清理主线战斗", 0, *cleanInterval, svc.CleanBattle)
	sched.AddLoop("PromotionTimer-活动流程控制", 0, time.Second, svc.RunPromotionSchedule)
	sched.AddLoop("ServerInfoTimer-开服与心跳", 0, time.Second, svc.ServerLifecycle)
	sched.AddLoop("ServerTimer-游戏汇总统计", 0, 10*time.Second, svc.RunServerResume)
	sched.AddLoop("PlayerTimer-玩家数据统计", time.Second, time.Minute, svc.RunPlayerStatsMinute)
	sched.AddLoop("PlayerTimer-后台数据上报", time.Second, 30*time.Second, svc.RunPlayerStatsReport)
	sched.Start(ctx)
	<-ctx.Done()

	slog.Info("shutting down ...")
	sched.Wait()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	svc.PlayerStatsStop(shutdownCtx)
	svc.ServerStopReport(shutdownCtx)
	if apiSrv != nil {
		if err := apiSrv.Shutdown(shutdownCtx); err != nil {
			slog.Warn("shutdown game api with error", "err", err)
		}
	}
	if crossClient != nil {
		crossClient.Stop()
	}
	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.Warn("shutdown with error", "err", err)
	}
	if redis != nil {
		redis.Close()
	}
	slog.Info("bye")
}
