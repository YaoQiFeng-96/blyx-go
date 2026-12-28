// Command gameserver is the Go rewrite of X1GameServer.
package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/YaoQiFeng-96/blyx-go/internal/config"
	"github.com/YaoQiFeng-96/blyx-go/internal/design"
	"github.com/YaoQiFeng-96/blyx-go/internal/game"
	"github.com/YaoQiFeng-96/blyx-go/internal/gateway"
	"github.com/YaoQiFeng-96/blyx-go/internal/handler"
	"github.com/YaoQiFeng-96/blyx-go/internal/logx"
	"github.com/YaoQiFeng-96/blyx-go/internal/session"
	"github.com/YaoQiFeng-96/blyx-go/internal/store"
)

func main() {
	cfgPath := flag.String("c", "configs/gameserver.properties", "path to gameserver properties")
	logLevel := flag.String("log", "info", "log level: debug/info/warn/error")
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

	var names *design.NameRandom
	if cfg.CSVPath != "" {
		n, err := design.LoadNameRandom(cfg.CSVPath)
		if err != nil {
			slog.Warn("load NameRandom csv failed, using builtin fallback names", "csvPath", cfg.CSVPath, "err", err)
		} else {
			names = n
		}
	}

	svc := game.NewService(cfg, db, names)

	reg := handler.NewRegistry()
	handler.RegisterPlayer(reg, svc)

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
	<-ctx.Done()

	slog.Info("shutting down ...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.Warn("shutdown with error", "err", err)
	}
	slog.Info("bye")
}
