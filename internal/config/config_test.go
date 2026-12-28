package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoad(t *testing.T) {
	dir := t.TempDir()
	dbFile := filepath.Join(dir, "database.db")
	if err := os.WriteFile(dbFile, []byte(
		`{"id":1,"alias":"game","ipPort":"127.0.0.1:3306","dbName":"x1_4_game","user":"root","password":"123456"}`+"\n"+
			`{"id":1,"alias":"log","ipPort":"127.0.0.1:3306","dbName":"x1_4_log","user":"root","password":"123456"}`+"\n",
	), 0o644); err != nil {
		t.Fatal(err)
	}
	propFile := filepath.Join(dir, "gameserver.properties")
	props := "# comment\n" +
		"game.server.id=4\n" +
		"game.server.platformid=1001\n" +
		"game.server.port=10014\n" +
		"game.debug.mode=false\n" +
		"game.netty.idle=60\n" +
		"database.config.file=file:./database.db\n" +
		"spring.redis.host=127.0.0.1\n"
	if err := os.WriteFile(propFile, []byte(props), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(propFile)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.GameServerID != 4 || cfg.PlatformID != 1001 || cfg.Port != 10014 || cfg.DebugMode {
		t.Fatalf("unexpected cfg: %+v", cfg)
	}
	if cfg.NettyIdleSec != 60 || cfg.Language != "cn" || cfg.OpenType != 1 {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}
	wantDSN := "root:123456@tcp(127.0.0.1:3306)/x1_4_game?charset=utf8mb4&parseTime=true&loc=Local"
	if cfg.MySQLDSN != wantDSN {
		t.Fatalf("MySQLDSN = %q, want %q", cfg.MySQLDSN, wantDSN)
	}
}
