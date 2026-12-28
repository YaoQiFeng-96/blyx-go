package design

import "strings"

// ---------- Z战斗类型表_BattleType ----------

// BattleTypeRow is one battle type config (Java BattleTypeCfg).
type BattleTypeRow struct {
	ID           int32
	Name         string
	MapData      string
	BattleTime   int64 // battle duration in milliseconds
	SumKill      int32
	CanAuto      int32
	FreeTicket   []Item // daily free ticket reward (single "item#num")
	DefaultScene int32
}

// BattleTypeTable indexes BattleType.csv by id.
type BattleTypeTable struct {
	rows  []*BattleTypeRow
	byKey map[int32]*BattleTypeRow
}

func newBattleTypeTable(raw *Table) *BattleTypeTable {
	t := &BattleTypeTable{byKey: map[int32]*BattleTypeRow{}}
	for _, r := range raw.Rows {
		row := &BattleTypeRow{
			ID:           r.Int32("id"),
			Name:         r.Str("name"),
			MapData:      r.Str("mapData"),
			BattleTime:   r.Int("battleTime"),
			SumKill:      r.Int32("sumKill"),
			CanAuto:      r.Int32("canAuto"),
			FreeTicket:   r.Items("freeTicket"),
			DefaultScene: r.Int32("defaultScene"),
		}
		t.rows = append(t.rows, row)
		t.byKey[row.ID] = row
	}
	return t
}

// All returns all rows in file order.
func (t *BattleTypeTable) All() []*BattleTypeRow {
	if t == nil {
		return nil
	}
	return t.rows
}

// Get returns the battle type config of id, or nil.
func (t *BattleTypeTable) Get(id int32) *BattleTypeRow {
	if t == nil {
		return nil
	}
	return t.byKey[id]
}

// ---------- H黄金猪挑战难度表_GoldenPigStage ----------

// Monster mirrors com.xiugou.x1.design.struct.Monster ("pos#monsterId#num").
type Monster struct {
	Pos       int32
	MonsterID int32
	Num       int32
}

func parseMonsterCell(raw string) []Monster {
	s := strings.TrimSpace(raw)
	if s == "" {
		return nil
	}
	var out []Monster
	for _, obj := range strings.Split(s, "|") {
		obj = strings.TrimSpace(obj)
		if obj == "" {
			continue
		}
		parts := strings.Split(obj, "#")
		if len(parts) < 2 {
			continue
		}
		m := Monster{
			Pos:       int32(parseInt(strings.TrimSpace(parts[0]))),
			MonsterID: int32(parseInt(strings.TrimSpace(parts[1]))),
		}
		if len(parts) > 2 {
			m.Num = int32(parseInt(strings.TrimSpace(parts[2])))
		}
		out = append(out, m)
	}
	return out
}

// GoldenPigStageRow is one GoldenPigStage difficulty config.
type GoldenPigStageRow struct {
	ID          int32
	Reward      []Item // pass reward (single "item#num")
	Monsters    []Monster
	RefreshType int32
	SceneID     int32
}

// GoldenPigStageTable indexes GoldenPigStage.csv by id.
type GoldenPigStageTable struct {
	rows []*GoldenPigStageRow
	byID map[int32]*GoldenPigStageRow
}

func newGoldenPigStageTable(raw *Table) *GoldenPigStageTable {
	t := &GoldenPigStageTable{byID: map[int32]*GoldenPigStageRow{}}
	for _, r := range raw.Rows {
		row := &GoldenPigStageRow{
			ID:          r.Int32("id"),
			Reward:      r.Items("reward"),
			Monsters:    parseMonsterCell(r.Str("monsters")),
			RefreshType: r.Int32("refreshType"),
			SceneID:     r.Int32("sceneId"),
		}
		t.rows = append(t.rows, row)
		t.byID[row.ID] = row
	}
	return t
}

// All returns all stage rows in file order.
func (t *GoldenPigStageTable) All() []*GoldenPigStageRow {
	if t == nil {
		return nil
	}
	return t.rows
}

// Get returns the stage config of id, or nil.
func (t *GoldenPigStageTable) Get(id int32) *GoldenPigStageRow {
	if t == nil {
		return nil
	}
	return t.byID[id]
}
