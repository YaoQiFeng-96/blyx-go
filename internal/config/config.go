package config

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// RedisConfig mirrors spring.redis.* in application.properties.
type RedisConfig struct {
	Host     string
	Port     int
	Password string
	DB       int
}

// Config is the Go counterpart of the Java ApplicationSettings
// (game/config/application.properties).
type Config struct {
	GameServerID    int
	SubServerIDs    []int32 // game.server.merge.ids (non-zero values)
	PlatformID      int
	Port            int
	HTTPPort        int
	ChannelIdentity string
	Language        string
	OpenType        int
	DebugMode       bool
	GameArraignType bool
	NettyIdleSec    int
	CSVPath         string
	MapPath         string
	CrossIP         string
	CrossPort       int
	CrossServerID   int
	CrossLanguage   string
	BackstageURL    string
	BackstageKey    string
	// 热更文件夹（游戏服 game.fix.* / 后台服 fix.upload.*）
	GameFixDesignFolder      string
	GameFixClazzFolder       string
	BackstageFixDesignFolder string
	BackstageFixClazzFolder  string
	MySQLDSN                 string
	LogMySQLDSN              string
	// BackstageMySQLDSN is the "backstage" alias (x1_backstage) used by cmd/backstage.
	BackstageMySQLDSN string
	BacklogDSN        string
	Redis             RedisConfig
	props             map[string]string
}

// Load reads a Java-style .properties file and the referenced database.db.
func Load(path string) (*Config, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	props, err := parseProperties(abs)
	if err != nil {
		return nil, err
	}
	dir := filepath.Dir(abs)
	c := &Config{props: props}
	c.GameServerID = getInt(props, "game.server.id", 1)
	c.SubServerIDs = parseServerIDs(getStr(props, "game.server.merge.ids", "0,0,0"))
	c.PlatformID = getInt(props, "game.server.platformid", 1001)
	c.Port = getInt(props, "game.server.port", 10004)
	c.HTTPPort = getInt(props, "server.port", 20004)
	c.ChannelIdentity = getStr(props, "game.channel.identity", "other")
	c.Language = getStr(props, "game.language", "cn")
	c.OpenType = getInt(props, "game.open.type", 1)
	c.DebugMode = getBool(props, "game.debug.mode", false)
	c.GameArraignType = getBool(props, "game.arraign.type", false)
	c.NettyIdleSec = getInt(props, "game.netty.idle", 60)
	c.CSVPath = resolveDir(dir, getStr(props, "csv.file.path", ""))
	c.MapPath = resolveDir(dir, getStr(props, "map.file.path", ""))
	c.CrossIP = getStr(props, "cross.server.ip", "127.0.0.1")
	c.CrossPort = getInt(props, "cross.server.port", 41001)
	if v, ok := props["corss.server.port"]; ok && strings.TrimSpace(v) != "" {
		c.CrossPort = getInt(props, "corss.server.port", c.CrossPort)
	}
	c.CrossServerID = getInt(props, "cross.server.id", 1)
	c.CrossLanguage = getStr(props, "cross.language", "cn")
	c.BackstageURL = getStr(props, "backstage.url", "")
	c.BackstageKey = getStr(props, "backstage.key", "")
	c.GameFixDesignFolder = getStr(props, "game.fix.design.folder", "/uploadfiles/design/")
	c.GameFixClazzFolder = getStr(props, "game.fix.clazzs.folder", "/uploadfiles/clazzs/")
	c.BackstageFixDesignFolder = getStr(props, "fix.upload.design.folder", "/uploadfiles/design/")
	c.BackstageFixClazzFolder = getStr(props, "fix.upload.clazzs.folder", "/uploadfiles/clazzs/")
	c.Redis = RedisConfig{
		Host:     getStr(props, "spring.redis.host", "127.0.0.1"),
		Port:     getInt(props, "spring.redis.port", 6379),
		Password: getStr(props, "spring.redis.password", ""),
		DB:       getInt(props, "spring.redis.database", 0),
	}

	dbFile := getStr(props, "database.config.file", "")
	dbFile = strings.TrimPrefix(dbFile, "file:")
	if dbFile != "" {
		if !filepath.IsAbs(dbFile) {
			dbFile = filepath.Join(dir, dbFile)
		}
		dsns, err := parseDatabaseFile(dbFile)
		if err != nil {
			return nil, fmt.Errorf("parse database config %s: %w", dbFile, err)
		}
		c.MySQLDSN = dsns["game"]
		c.LogMySQLDSN = dsns["log"]
		c.BackstageMySQLDSN = dsns["backstage"]
		c.BacklogDSN = dsns["backlog"]
	}
	if v := os.Getenv("BLYX_DSN"); v != "" {
		c.MySQLDSN = v
	}
	if v := os.Getenv("BLYX_BACKSTAGE_DSN"); v != "" {
		c.BackstageMySQLDSN = v
	}
	return c, nil
}

// Get returns a raw property value.
func (c *Config) Get(key string) (string, bool) {
	v, ok := c.props[key]
	return v, ok
}

func parseProperties(path string) (map[string]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	props := make(map[string]string)
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "!") {
			continue
		}
		i := strings.IndexAny(line, "=:")
		if i < 0 {
			continue
		}
		key := strings.TrimSpace(line[:i])
		val := strings.TrimSpace(line[i+1:])
		props[key] = val
	}
	return props, sc.Err()
}

type dbEntry struct {
	Alias    string `json:"alias"`
	IPPort   string `json:"ipPort"`
	DBName   string `json:"dbName"`
	User     string `json:"user"`
	Password string `json:"password"`
}

// parseDatabaseFile parses the JSON-lines database.db used by the Java server:
//
//	{"id":1,"alias":"game","ipPort":"127.0.0.1:3306","dbName":"x1_4_game","user":"root","password":"123456",...}
func parseDatabaseFile(path string) (map[string]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	out := make(map[string]string)
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		var e dbEntry
		if err := json.Unmarshal([]byte(line), &e); err != nil {
			return nil, err
		}
		if e.Alias == "" {
			continue
		}
		out[e.Alias] = fmt.Sprintf("%s:%s@tcp(%s)/%s?charset=utf8mb4&parseTime=true&loc=Local",
			e.User, e.Password, e.IPPort, e.DBName)
	}
	return out, sc.Err()
}

func resolveDir(base, p string) string {
	if p == "" || filepath.IsAbs(p) {
		return p
	}
	return filepath.Join(base, p)
}

func getStr(props map[string]string, key, def string) string {
	if v, ok := props[key]; ok && v != "" {
		return v
	}
	return def
}

func getInt(props map[string]string, key string, def int) int {
	v, ok := props[key]
	if !ok || v == "" {
		return def
	}
	n, err := strconv.Atoi(strings.TrimSpace(v))
	if err != nil {
		return def
	}
	return n
}

func parseServerIDs(raw string) []int32 {
	var out []int32
	for _, part := range strings.Split(raw, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		n, err := strconv.Atoi(part)
		if err != nil || n <= 0 {
			continue
		}
		out = append(out, int32(n))
	}
	return out
}

func getBool(props map[string]string, key string, def bool) bool {
	v, ok := props[key]
	if !ok || v == "" {
		return def
	}
	b, err := strconv.ParseBool(strings.TrimSpace(v))
	if err != nil {
		return def
	}
	return b
}
