// Command crossserver is the Go rewrite of X1CrossServer.
package main

import (
	"context"
	"flag"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/YaoQiFeng-96/blyx-go/internal/config"
	"github.com/YaoQiFeng-96/blyx-go/internal/crossserver"
	"github.com/YaoQiFeng-96/blyx-go/internal/design"
	"github.com/YaoQiFeng-96/blyx-go/internal/logx"
	"github.com/YaoQiFeng-96/blyx-go/internal/redisx"
	"github.com/YaoQiFeng-96/blyx-go/internal/store"
)

func main() {
	cfgPath := flag.String("c", "configs/crossserver.properties", "path to cross server properties")
	logLevel := flag.String("log", "info", "log level: debug/info/warn/error")
	flag.Parse()

	logx.Init(*logLevel)
	cfg, err := config.Load(*cfgPath)
	if err != nil {
		slog.Error("load cross config failed", "path", *cfgPath, "err", err)
		os.Exit(1)
	}
	if cfg.MySQLDSN == "" {
		slog.Error("cross mysql dsn is empty: need alias \"game\" in database.db referenced by database.config.file")
		os.Exit(1)
	}
	db, err := store.Open(cfg.MySQLDSN)
	if err != nil {
		slog.Error("cross open mysql failed", "err", err)
		os.Exit(1)
	}
	defer db.Close()

	tables, err := design.LoadTables(cfg.CSVPath)
	if err != nil {
		slog.Error("cross load design tables failed", "csvPath", cfg.CSVPath, "err", err)
		os.Exit(1)
	}
	redis := redisx.New(cfg.Redis.Host, cfg.Redis.Port, cfg.Redis.Password, cfg.Redis.DB)
	defer redis.Close()

	srv := crossserver.New(cfg, db, tables, redis)
	if err := srv.Start(); err != nil {
		slog.Error("start cross server failed", "err", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	<-ctx.Done()
	stop()
	slog.Info("cross server shutting down ...")
	done := make(chan struct{})
	go func() {
		srv.Stop()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		slog.Warn("cross server stop timeout")
	}
	slog.Info("cross server bye")
}
