// Command backstage is the Go rewrite of the client-facing part of x1-backstage.
package main

import (
	"context"
	"database/sql"
	"flag"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/YaoQiFeng-96/blyx-go/internal/backstage"
	"github.com/YaoQiFeng-96/blyx-go/internal/config"
	"github.com/YaoQiFeng-96/blyx-go/internal/logx"
	"github.com/YaoQiFeng-96/blyx-go/internal/store"
)

func main() {
	cfgPath := flag.String("c", "configs/backstage.properties", "path to backstage properties")
	logLevel := flag.String("log", "info", "log level: debug/info/warn/error")
	flag.Parse()

	logx.Init(*logLevel)

	cfg, err := config.Load(*cfgPath)
	if err != nil {
		slog.Error("load config failed", "path", *cfgPath, "err", err)
		os.Exit(1)
	}
	if cfg.BackstageMySQLDSN == "" {
		slog.Error("backstage mysql dsn is empty: need alias \"backstage\" in database.db")
		os.Exit(1)
	}
	db, err := store.Open(cfg.BackstageMySQLDSN)
	if err != nil {
		slog.Error("open mysql failed", "err", err)
		os.Exit(1)
	}
	defer db.Close()

	var backlogDB *sql.DB
	if cfg.BacklogDSN != "" {
		backlogDB, err = store.Open(cfg.BacklogDSN)
		if err != nil {
			slog.Error("open backlog mysql failed", "err", err)
			os.Exit(1)
		}
		defer backlogDB.Close()
	}

	srv := backstage.New(cfg.HTTPPort, db, backlogDB)
	hotfixKey := cfg.BackstageKey
	if hotfixKey == "" {
		hotfixKey = "xiugouyouxi2023"
	}
	srv.SetHotfixConfig(hotfixKey, cfg.BackstageFixClazzFolder, cfg.BackstageFixDesignFolder)
	if cfg.LogMySQLDSN != "" {
		if logDB, err := store.Open(cfg.LogMySQLDSN); err != nil {
			slog.Warn("open log mysql failed", "err", err)
		} else {
			defer logDB.Close()
			srv.SetLogDB(logDB)
		}
	}
	if cfg.MySQLDSN != "" {
		if gameDB, err := store.Open(cfg.MySQLDSN); err != nil {
			slog.Warn("open game mysql failed", "err", err)
		} else {
			defer gameDB.Close()
			srv.SetGameDB(gameDB)
		}
	}
	if err := srv.Start(); err != nil {
		slog.Error("start backstage failed", "port", cfg.HTTPPort, "err", err)
		os.Exit(1)
	}
	slog.Info("backstage (go) started", "addr", srv.Addr())

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	<-ctx.Done()

	slog.Info("shutting down ...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.Warn("shutdown with error", "err", err)
	}
	slog.Info("bye")
}
