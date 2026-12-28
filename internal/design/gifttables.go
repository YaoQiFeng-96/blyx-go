package design

// ---------- L礼品组_GiftGroup ----------

// GiftGroupRow is one gift group config (Java
// GiftGroupAbstractCache.GiftGroupCfg).
type GiftGroupRow struct {
	ID             int32
	Type           int32
	GroupID        int32
	Level          int32
	FixationReward []Item
	RandomReward   []RandomItem
	OptionReward   []Item
}

// GiftGroupTable indexes GiftGroup.csv by (type, groupId) in file order (Java
// typeGroupIdCollector).
type GiftGroupTable struct {
	rows        []*GiftGroupRow
	byTypeGroup map[int64][]*GiftGroupRow
}

func newGiftGroupTable(raw *Table) *GiftGroupTable {
	t := &GiftGroupTable{byTypeGroup: map[int64][]*GiftGroupRow{}}
	for _, r := range raw.Rows {
		row := &GiftGroupRow{
			ID:             r.Int32("id"),
			Type:           r.Int32("type"),
			GroupID:        r.Int32("groupId"),
			Level:          r.Int32("level"),
			FixationReward: r.Items("fixationReward"),
			RandomReward:   parseRandomItems(r.raw("randomReward")),
			OptionReward:   r.Items("optionReward"),
		}
		t.rows = append(t.rows, row)
		key := pairKey(row.Type, row.GroupID)
		t.byTypeGroup[key] = append(t.byTypeGroup[key], row)
	}
	return t
}

// All returns all rows in file order.
func (t *GiftGroupTable) All() []*GiftGroupRow {
	if t == nil {
		return nil
	}
	return t.rows
}

// InTypeGroupID returns the rows of (type, groupId) in file order. The bool is
// false when the collector is missing (Java getInTypeGroupIdCollector throws
// DesignNotFoundException).
func (t *GiftGroupTable) InTypeGroupID(typeID, groupID int32) ([]*GiftGroupRow, bool) {
	if t == nil {
		return nil, false
	}
	rows, ok := t.byTypeGroup[pairKey(typeID, groupID)]
	return rows, ok
}
