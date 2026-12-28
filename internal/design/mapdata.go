package design

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// flexFloat accepts JSON numbers or numeric strings (the map files exported
// from the editor store every field as a string; Gson coerces them).
type flexFloat float64

func (f *flexFloat) UnmarshalJSON(b []byte) error {
	s := strings.TrimSpace(string(b))
	if s == "" || s == "null" {
		*f = 0
		return nil
	}
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		s = strings.TrimSpace(s[1 : len(s)-1])
	}
	if s == "" {
		*f = 0
		return nil
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return err
	}
	*f = flexFloat(v)
	return nil
}

// MapMonsterPoint mirrors com.xiugou.x1.battle.mapdata2.MonsterPoint: a fixed
// group of monsters placed at a world coordinate.
type MapMonsterPoint struct {
	ID      int32
	Name    string
	X       float64
	Y       float64
	MaxNum  int32
	FogArea int32
}

// MapResourcePoint mirrors mapdata2.ResourcePoint: harvestables (trees, ores).
type MapResourcePoint struct {
	ID      int32
	Name    string
	X       float64
	Y       float64
	MaxNum  int32
	FogArea int32
}

// MapSpawnPoint mirrors mapdata2.MapMonsterPoint: a dynamic spawn point.
type MapSpawnPoint struct {
	ID   int32
	Name string
	X    float64
	Y    float64
}

// MapData mirrors mapdata2.MapData2 (one map-server/*.json file).
type MapData struct {
	MonsterPoints  []MapMonsterPoint
	ResourcePoints []MapResourcePoint
	MapMonsterPts  []MapSpawnPoint
}

type rawMapMonsterPoint struct {
	ID      flexFloat `json:"id"`
	Name    string    `json:"name"`
	X       flexFloat `json:"x"`
	Y       flexFloat `json:"y"`
	MaxNum  flexFloat `json:"max_num"`
	FogArea flexFloat `json:"fog_area"`
}

type rawMapSpawnPoint struct {
	ID   flexFloat `json:"id"`
	Name string    `json:"name"`
	X    flexFloat `json:"x"`
	Y    flexFloat `json:"y"`
}

type rawMapData struct {
	MonsterPoint  []rawMapMonsterPoint `json:"monster_point"`
	ResourcePoint []rawMapMonsterPoint `json:"resource_point"`
	MapMonsterPts []rawMapSpawnPoint   `json:"map_monster_point"`
}

// ParseMapData parses one map JSON document.
func ParseMapData(data []byte) (*MapData, error) {
	var raw rawMapData
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, err
	}
	out := &MapData{}
	for _, p := range raw.MonsterPoint {
		out.MonsterPoints = append(out.MonsterPoints, MapMonsterPoint{
			ID: int32(p.ID), Name: p.Name, X: float64(p.X), Y: float64(p.Y),
			MaxNum: int32(p.MaxNum), FogArea: int32(p.FogArea),
		})
	}
	for _, p := range raw.ResourcePoint {
		out.ResourcePoints = append(out.ResourcePoints, MapResourcePoint{
			ID: int32(p.ID), Name: p.Name, X: float64(p.X), Y: float64(p.Y),
			MaxNum: int32(p.MaxNum), FogArea: int32(p.FogArea),
		})
	}
	for _, p := range raw.MapMonsterPts {
		out.MapMonsterPts = append(out.MapMonsterPts, MapSpawnPoint{
			ID: int32(p.ID), Name: p.Name, X: float64(p.X), Y: float64(p.Y),
		})
	}
	return out, nil
}

// MapCache mirrors MapCacheManager2: map file name -> parsed map data.
type MapCache struct {
	Files map[string]*MapData
}

// LoadMapCache loads every *.json file under dir. Missing dir or bad files are
// logged and skipped (Java Gson failure only skips that file).
func LoadMapCache(dir string) *MapCache {
	c := &MapCache{Files: map[string]*MapData{}}
	if dir == "" {
		return c
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		slog.Warn("load map dir failed", "dir", dir, "err", err)
		return c
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			slog.Warn("read map file failed", "file", e.Name(), "err", err)
			continue
		}
		m, err := ParseMapData(data)
		if err != nil {
			slog.Warn("parse map file failed", "file", e.Name(), "err", err)
			continue
		}
		c.Files[e.Name()] = m
	}
	return c
}

// Get returns the parsed map data of a file name, or nil.
func (c *MapCache) Get(name string) *MapData {
	if c == nil || name == "" {
		return nil
	}
	return c.Files[name]
}

// MustLoadMapCacheForTest is a tiny helper for tests.
func MustLoadMapCacheForTest(dir string) (*MapCache, error) {
	c := LoadMapCache(dir)
	if len(c.Files) == 0 {
		return nil, fmt.Errorf("no map files loaded from %s", dir)
	}
	return c, nil
}
