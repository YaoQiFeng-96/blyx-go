package design

// ---------- Z装备表_Equip ----------

// EquipRow is one equipment config (Java EquipCache EquipCfg).
type EquipRow struct {
	EquipID     int32
	BigType     int32
	Type        int32 // 装备小类 == EquipEnum.code (1..9)
	Name        string
	Quality     int32
	Level       int32
	Attrs       []Keyv
	AttrRep     int32 // 附加属性库 stashId
	Appraise    int32 // 1 = 需要鉴定（获取时不自动鉴定）
	Score       int64
	SmeltReward []Item
	SuitID      int32
}

// EquipTable indexes Equip.csv by equipId.
type EquipTable struct {
	rows []*EquipRow
	byID map[int32]*EquipRow
}

func newEquipTable(raw *Table) *EquipTable {
	t := &EquipTable{byID: map[int32]*EquipRow{}}
	for _, r := range raw.Rows {
		row := &EquipRow{
			EquipID:     r.Int32("equipId"),
			BigType:     r.Int32("bigType"),
			Type:        r.Int32("type"),
			Name:        r.Str("name"),
			Quality:     r.Int32("quality"),
			Level:       r.Int32("level"),
			Attrs:       r.Keyvs("attrs"),
			AttrRep:     r.Int32("attrRep"),
			Appraise:    r.Int32("appraise"),
			Score:       r.Int("score"),
			SmeltReward: r.Items("smeltReward"),
			SuitID:      r.Int32("suitId"),
		}
		t.rows = append(t.rows, row)
		t.byID[row.EquipID] = row
	}
	return t
}

// All returns all equipment configs in file order.
func (t *EquipTable) All() []*EquipRow {
	if t == nil {
		return nil
	}
	return t.rows
}

// Get returns the equipment config of equipId, or nil.
func (t *EquipTable) Get(equipID int32) *EquipRow {
	if t == nil {
		return nil
	}
	return t.byID[equipID]
}

// ---------- Z装备品质概率表_EquipRate ----------

// EquipRateRow is one random quality-range row (Java EquipRateCache.EquipRateConfig).
type EquipRateRow struct {
	ID       int32
	Weight   int32
	AttrDown int32
	AttrUp   int32
}

// EquipRateTable holds EquipRate.csv in file order.
type EquipRateTable struct {
	rows []*EquipRateRow
}

func newEquipRateTable(raw *Table) *EquipRateTable {
	t := &EquipRateTable{}
	for _, r := range raw.Rows {
		t.rows = append(t.rows, &EquipRateRow{
			ID:       r.Int32("id"),
			Weight:   r.Int32("weight"),
			AttrDown: r.Int32("attrDown"),
			AttrUp:   r.Int32("attrUp"),
		})
	}
	return t
}

// All returns all rows in file order.
func (t *EquipRateTable) All() []*EquipRateRow {
	if t == nil {
		return nil
	}
	return t.rows
}

// ---------- Z装备附加属性库_EquipattrStash ----------

// EquipattrStashRow is one candidate sub attribute (Java
// EquipattrStashCache.EquipattrStashConfig).
type EquipattrStashRow struct {
	ID      int32
	StashID int32
	Type    int32 // 属性类型 attrId
	Max     int32
	Weight  int32
	Score   int32
}

// EquipattrStashTable groups EquipattrStash.csv rows by stashId.
type EquipattrStashTable struct {
	rows    []*EquipattrStashRow
	byStash map[int32][]*EquipattrStashRow
}

func newEquipattrStashTable(raw *Table) *EquipattrStashTable {
	t := &EquipattrStashTable{byStash: map[int32][]*EquipattrStashRow{}}
	for _, r := range raw.Rows {
		row := &EquipattrStashRow{
			ID:      r.Int32("id"),
			StashID: r.Int32("stashId"),
			Type:    r.Int32("type"),
			Max:     r.Int32("max"),
			Weight:  r.Int32("weight"),
			Score:   r.Int32("score"),
		}
		t.rows = append(t.rows, row)
		t.byStash[row.StashID] = append(t.byStash[row.StashID], row)
	}
	return t
}

// All returns all rows in file order.
func (t *EquipattrStashTable) All() []*EquipattrStashRow {
	if t == nil {
		return nil
	}
	return t.rows
}

// GetInStashCollector returns the rows of one stashId in file order
// (Java getInStashIdCollector; nil when the stashId is not configured).
func (t *EquipattrStashTable) GetInStashCollector(stashID int32) []*EquipattrStashRow {
	if t == nil {
		return nil
	}
	return t.byStash[stashID]
}

// ---------- Z装备套装属性表_EquipSuitAttr ----------

// EquipSuitAttrRow is one suit bonus tier (Java EquipSuitAttrCache.EquipSuitAttrCfg).
type EquipSuitAttrRow struct {
	ID      int32
	SuitID  int32
	Num     int32
	Attr    Keyv // 套装属性（attr 单值）
	HasAttr bool
}

// EquipSuitAttrTable groups EquipSuitAttr.csv rows by suitId.
type EquipSuitAttrTable struct {
	rows   []*EquipSuitAttrRow
	bySuit map[int32][]*EquipSuitAttrRow
}

func newEquipSuitAttrTable(raw *Table) *EquipSuitAttrTable {
	t := &EquipSuitAttrTable{bySuit: map[int32][]*EquipSuitAttrRow{}}
	for _, r := range raw.Rows {
		kvs := r.Keyvs("attrs")
		row := &EquipSuitAttrRow{
			ID:     r.Int32("id"),
			SuitID: r.Int32("suitId"),
			Num:    r.Int32("num"),
		}
		if len(kvs) > 0 {
			row.Attr = kvs[0]
			row.HasAttr = true
		}
		t.rows = append(t.rows, row)
		t.bySuit[row.SuitID] = append(t.bySuit[row.SuitID], row)
	}
	return t
}

// All returns all rows in file order.
func (t *EquipSuitAttrTable) All() []*EquipSuitAttrRow {
	if t == nil {
		return nil
	}
	return t.rows
}

// GetInSuitCollector returns the rows of one suitId in file order
// (Java getInSuitIdCollector; nil when the suitId is not configured).
func (t *EquipSuitAttrTable) GetInSuitCollector(suitID int32) []*EquipSuitAttrRow {
	if t == nil {
		return nil
	}
	return t.bySuit[suitID]
}

// ---------- K快捷购买表_QuickBuying ----------

// QuickBuyingRow is one quick buy config.
type QuickBuyingRow struct {
	ID   int32 // item id
	Num  int64
	Cost []Item
}

// QuickBuyingTable indexes QuickBuying.csv by item id.
type QuickBuyingTable struct {
	byID map[int32]*QuickBuyingRow
}

func newQuickBuyingTable(raw *Table) *QuickBuyingTable {
	t := &QuickBuyingTable{byID: map[int32]*QuickBuyingRow{}}
	for _, r := range raw.Rows {
		row := &QuickBuyingRow{
			ID:   r.Int32("id"),
			Num:  r.Int("num"),
			Cost: r.Items("cost"),
		}
		t.byID[row.ID] = row
	}
	return t
}

// Get returns the quick buy config of an item id, or nil.
func (t *QuickBuyingTable) Get(itemID int32) *QuickBuyingRow {
	if t == nil {
		return nil
	}
	return t.byID[itemID]
}
