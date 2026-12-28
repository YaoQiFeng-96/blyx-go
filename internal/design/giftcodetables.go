package design

// ---------- D兑换码礼包表_GiftCode ----------

// GiftCodeRow is one gift code reward config (Java GiftCodeAbstractCache.
// GiftCodeCfg). StartTime/EndTime are kept as raw strings ("2024-1-1") because
// the handler parses them with Java's lenient yyyy-MM-dd parser.
type GiftCodeRow struct {
	ID        int32
	Name      string
	StartTime string
	EndTime   string
	Rewards   []Item
}

// GiftCodeTable indexes GiftCode.csv by id.
type GiftCodeTable struct {
	rows []*GiftCodeRow
	byID map[int32]*GiftCodeRow
}

func newGiftCodeTable(raw *Table) *GiftCodeTable {
	t := &GiftCodeTable{byID: make(map[int32]*GiftCodeRow, len(raw.Rows))}
	for _, r := range raw.Rows {
		row := &GiftCodeRow{
			ID:        r.Int32("id"),
			Name:      r.Str("name"),
			StartTime: r.Str("startTime"),
			EndTime:   r.Str("endTime"),
			Rewards:   r.Items("rewards"),
		}
		t.rows = append(t.rows, row)
		t.byID[row.ID] = row
	}
	return t
}

// All returns all rows in file order.
func (t *GiftCodeTable) All() []*GiftCodeRow {
	if t == nil {
		return nil
	}
	return t.rows
}

// Get returns the config of id or nil.
func (t *GiftCodeTable) Get(id int32) *GiftCodeRow {
	if t == nil {
		return nil
	}
	return t.byID[id]
}
