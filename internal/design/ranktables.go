package design

// ---------- P排行榜奖励表_RankReward ----------

// RankRewardRow is one rank achievement reward config.
type RankRewardRow struct {
	ID        int32
	Type      int32
	RewardID  int32
	Condition int64
	Reward    []Item
	Tex       string
}

type rankRewardKey struct {
	typ      int32
	rewardID int32
}

// RankRewardTable holds RankReward.csv rows in file order with the
// (type, rewardId) index and type collector of Java RankRewardAbstractCache.
type RankRewardTable struct {
	rows      []*RankRewardRow
	byKey     map[rankRewardKey]*RankRewardRow
	collector map[int32][]*RankRewardRow
}

func newRankRewardTable(raw *Table) *RankRewardTable {
	t := &RankRewardTable{
		byKey:     map[rankRewardKey]*RankRewardRow{},
		collector: map[int32][]*RankRewardRow{},
	}
	for _, r := range raw.Rows {
		row := &RankRewardRow{
			ID:        r.Int32("id"),
			Type:      r.Int32("type"),
			RewardID:  r.Int32("rewardId"),
			Condition: int64(r.Int("condition")),
			Reward:    r.Items("reward"),
			Tex:       r.Str("tex"),
		}
		t.rows = append(t.rows, row)
		t.byKey[rankRewardKey{row.Type, row.RewardID}] = row
		t.collector[row.Type] = append(t.collector[row.Type], row)
	}
	return t
}

// All returns all rows in file order.
func (t *RankRewardTable) All() []*RankRewardRow {
	if t == nil {
		return nil
	}
	return t.rows
}

// GetInTypeRewardIdIndex ports RankRewardCache.getInTypeRewardIdIndex
// (DesignNotFound when the type or rewardId is missing).
func (t *RankRewardTable) GetInTypeRewardIdIndex(typ, rewardID int32) (*RankRewardRow, bool) {
	if t == nil {
		return nil, false
	}
	row, ok := t.byKey[rankRewardKey{typ, rewardID}]
	return row, ok
}

// FindInTypeRewardIdIndex ports findInTypeRewardIdIndex.
func (t *RankRewardTable) FindInTypeRewardIdIndex(typ, rewardID int32) *RankRewardRow {
	row, _ := t.GetInTypeRewardIdIndex(typ, rewardID)
	return row
}

// GetInTypeCollector ports getInTypeCollector.
func (t *RankRewardTable) GetInTypeCollector(typ int32) ([]*RankRewardRow, bool) {
	if t == nil {
		return nil, false
	}
	rows, ok := t.collector[typ]
	return rows, ok
}

// FindInTypeCollector ports findInTypeCollector.
func (t *RankRewardTable) FindInTypeCollector(typ int32) []*RankRewardRow {
	rows, _ := t.GetInTypeCollector(typ)
	return rows
}
