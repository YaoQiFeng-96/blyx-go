package design

// ---------- P1005限时礼包_XianShiLiBao ----------

// XianShiLiBaoRow is one limited-time gift config (Java
// XianShiLiBaoAbstractCache.XianShiLiBaoCfg).
type XianShiLiBaoRow struct {
	ID              int32
	Type            int32
	ChargeProductID int32
	VipLevel        int32
	Condition       []int32
	DiffReward      []Item
	Countdown       int32
}

// XianShiLiBaoTable indexes XianShiLiBao.csv by id and by type (file order).
type XianShiLiBaoTable struct {
	rows   []*XianShiLiBaoRow
	byID   map[int32]*XianShiLiBaoRow
	byType map[int32][]*XianShiLiBaoRow
}

func newXianShiLiBaoTable(raw *Table) *XianShiLiBaoTable {
	t := &XianShiLiBaoTable{
		byID:   map[int32]*XianShiLiBaoRow{},
		byType: map[int32][]*XianShiLiBaoRow{},
	}
	for _, r := range raw.Rows {
		row := &XianShiLiBaoRow{
			ID:              r.Int32("id"),
			Type:            r.Int32("type"),
			ChargeProductID: r.Int32("chargeProductId"),
			VipLevel:        r.Int32("vipLevel"),
			Condition:       r.Int32s("condition"),
			DiffReward:      r.Items("diffReward"),
			Countdown:       r.Int32("countdown"),
		}
		t.rows = append(t.rows, row)
		t.byID[row.ID] = row
		t.byType[row.Type] = append(t.byType[row.Type], row)
	}
	return t
}

// All returns all rows in file order.
func (t *XianShiLiBaoTable) All() []*XianShiLiBaoRow {
	if t == nil {
		return nil
	}
	return t.rows
}

// Get returns the config of id or nil.
func (t *XianShiLiBaoTable) Get(id int32) *XianShiLiBaoRow {
	if t == nil {
		return nil
	}
	return t.byID[id]
}

// FindInTypeCollector ports XianShiLiBaoAbstractCache.findInTypeCollector:
// rows of typeID in file order; ok is false when the collector is missing.
func (t *XianShiLiBaoTable) FindInTypeCollector(typeID int32) ([]*XianShiLiBaoRow, bool) {
	if t == nil {
		return nil, false
	}
	rows, ok := t.byType[typeID]
	return rows, ok
}
