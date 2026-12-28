package design

// ---------- T通天塔_Tower ----------

// TowerRow is one tower layer config (Java TowerCfg).
type TowerRow struct {
	ID           int32
	Type         int32
	Layer        int32
	Rewards      []Item    // pass reward
	Monster      []Monster // spawn entries ("pos#monsterId#num")
	RefreshType  int32
	DailyRewards []Item // daily mail reward
}

// TowerTable indexes Tower.csv by (type, layer) (later rows overwrite earlier
// ones) and keeps all rows in file order.
type TowerTable struct {
	rows  []*TowerRow
	byKey map[[2]int32]*TowerRow
}

func newTowerTable(raw *Table) *TowerTable {
	t := &TowerTable{byKey: map[[2]int32]*TowerRow{}}
	for _, r := range raw.Rows {
		row := &TowerRow{
			ID:           r.Int32("id"),
			Type:         r.Int32("type"),
			Layer:        r.Int32("layer"),
			Rewards:      r.Items("rewards"),
			Monster:      parseMonsterCell(r.Str("monster")),
			RefreshType:  r.Int32("refreshType"),
			DailyRewards: r.Items("dailyRewards"),
		}
		t.rows = append(t.rows, row)
		t.byKey[[2]int32{row.Type, row.Layer}] = row
	}
	return t
}

func (t *TowerTable) All() []*TowerRow {
	if t == nil {
		return nil
	}
	return t.rows
}

// FindInTypeLayerIndex ports TowerCache.findInTypeLayerIndex: returns nil when
// the (type, layer) row does not exist.
func (t *TowerTable) FindInTypeLayerIndex(towerType, layer int32) *TowerRow {
	if t == nil {
		return nil
	}
	return t.byKey[[2]int32{towerType, layer}]
}

// GetInTypeLayerIndex ports TowerCache.getInTypeLayerIndex: callers wrap a
// nil result into DesignNotFound, matching the Java getOrThrow exception.
func (t *TowerTable) GetInTypeLayerIndex(towerType, layer int32) *TowerRow {
	return t.FindInTypeLayerIndex(towerType, layer)
}
