package design

// ---------- M秘境副本配置表_Dungeon ----------

// DungeonRow is one dungeon config (Java DungeonCfg).
type DungeonRow struct {
	ID            int32
	Name          string
	Type          int32 // 1 = normal dungeon, 2 = mainline dungeon
	MainlineID    int32
	Fighting      int32
	EnterCost     []Item // single cost ("item#num")
	SceneID       int32
	FirstDrop     []int32
	FirstBossDrop []int32
	Drop          []int32
	BossDrop      []int32
	NeedLevel     int32
	PreCopy       int32
	Aid           []int32
}

// DungeonTable indexes Dungeon.csv by id.
type DungeonTable struct {
	rows  []*DungeonRow
	byKey map[int32]*DungeonRow
}

func newDungeonTable(raw *Table) *DungeonTable {
	t := &DungeonTable{byKey: map[int32]*DungeonRow{}}
	for _, r := range raw.Rows {
		row := &DungeonRow{
			ID:            r.Int32("id"),
			Name:          r.Str("name"),
			Type:          r.Int32("type"),
			MainlineID:    r.Int32("mainlineId"),
			Fighting:      r.Int32("fighting"),
			EnterCost:     r.Items("enterCost"),
			SceneID:       r.Int32("sceneId"),
			FirstDrop:     r.Int32s("firstDrop"),
			FirstBossDrop: r.Int32s("firstBossDrop"),
			Drop:          r.Int32s("drop"),
			BossDrop:      r.Int32s("bossDrop"),
			NeedLevel:     r.Int32("needLevel"),
			PreCopy:       r.Int32("precopy"),
			Aid:           r.Int32s("aid"),
		}
		t.rows = append(t.rows, row)
		t.byKey[row.ID] = row
	}
	return t
}

func (t *DungeonTable) All() []*DungeonRow {
	if t == nil {
		return nil
	}
	return t.rows
}

func (t *DungeonTable) Get(id int32) *DungeonRow {
	if t == nil {
		return nil
	}
	return t.byKey[id]
}

// ---------- M秘境副本刷怪表_DungeonMonster ----------

// DungeonMonsterRow is one dungeon spawn config (Java DungeonMonsterCfg).
type DungeonMonsterRow struct {
	ID          int32
	SceneID     int32 // dungeon id
	ZoneID      int32
	RefreshID   int32
	MonsterID   int32
	RefreshType int32
	Num         int32
}

// DungeonMonsterTable indexes rows by (sceneId, zoneId, refreshId) (later
// rows overwrite earlier ones).
type DungeonMonsterTable struct {
	rows  []*DungeonMonsterRow
	byKey map[[3]int32]*DungeonMonsterRow
}

func newDungeonMonsterTable(raw *Table) *DungeonMonsterTable {
	t := &DungeonMonsterTable{byKey: map[[3]int32]*DungeonMonsterRow{}}
	for _, r := range raw.Rows {
		row := &DungeonMonsterRow{
			ID:          r.Int32("id"),
			SceneID:     r.Int32("sceneId"),
			ZoneID:      r.Int32("zoneId"),
			RefreshID:   r.Int32("refreshId"),
			MonsterID:   r.Int32("monsterId"),
			RefreshType: r.Int32("refreshType"),
			Num:         r.Int32("num"),
		}
		t.rows = append(t.rows, row)
		t.byKey[[3]int32{row.SceneID, row.ZoneID, row.RefreshID}] = row
	}
	return t
}

func (t *DungeonMonsterTable) All() []*DungeonMonsterRow {
	if t == nil {
		return nil
	}
	return t.rows
}

func (t *DungeonMonsterTable) FindInSceneIdZoneIdRefreshIdIndex(sceneID, zoneID, refreshID int32) *DungeonMonsterRow {
	if t == nil {
		return nil
	}
	return t.byKey[[3]int32{sceneID, zoneID, refreshID}]
}
