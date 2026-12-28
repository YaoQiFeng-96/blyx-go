package design

import "sort"

// ---------- Y妖录_EvilCatalog ----------

// EvilCatalogRow is one evil (妖傀) level config (Java
// EvilCatalogAbstractCache.EvilCatalogCfg).
type EvilCatalogRow struct {
	ID       int32
	Identity int32
	Level    int32
	CostBody int32
	Attr     []Keyv
}

// EvilCatalogTable indexes EvilCatalog.csv by (identity, level).
type EvilCatalogTable struct {
	rows  []*EvilCatalogRow
	byKey map[int64]*EvilCatalogRow
}

func newEvilCatalogTable(raw *Table) *EvilCatalogTable {
	t := &EvilCatalogTable{byKey: map[int64]*EvilCatalogRow{}}
	for _, r := range raw.Rows {
		row := &EvilCatalogRow{
			ID:       r.Int32("id"),
			Identity: r.Int32("identity"),
			Level:    r.Int32("level"),
			CostBody: r.Int32("costBody"),
			Attr:     r.Keyvs("attr"),
		}
		t.rows = append(t.rows, row)
		t.byKey[pairKey(row.Identity, row.Level)] = row
	}
	return t
}

// All returns all rows in file order.
func (t *EvilCatalogTable) All() []*EvilCatalogRow {
	if t == nil {
		return nil
	}
	return t.rows
}

// Get returns the config of (identity, level) or nil (Java
// findInIdentityLevelIndex; getInIdentityLevelIndex throws DesignNotFoundException
// when nil).
func (t *EvilCatalogTable) Get(identity, level int32) *EvilCatalogRow {
	if t == nil {
		return nil
	}
	return t.byKey[pairKey(identity, level)]
}

// ---------- Y妖傀类型_EvilType ----------

// EvilTypeRow is one evil type config (Java EvilTypeAbstractCache.EvilTypeCfg).
type EvilTypeRow struct {
	Identity int32
	Name     string
	Quality  int32
	Series   int32
}

// EvilTypeTable indexes EvilType.csv by identity.
type EvilTypeTable struct {
	rows       []*EvilTypeRow
	byIdentity map[int32]*EvilTypeRow
}

func newEvilTypeTable(raw *Table) *EvilTypeTable {
	t := &EvilTypeTable{byIdentity: map[int32]*EvilTypeRow{}}
	for _, r := range raw.Rows {
		row := &EvilTypeRow{
			Identity: r.Int32("identity"),
			Name:     r.Str("name"),
			Quality:  r.Int32("quality"),
			Series:   r.Int32("series"),
		}
		t.rows = append(t.rows, row)
		t.byIdentity[row.Identity] = row
	}
	return t
}

// All returns all rows in file order.
func (t *EvilTypeTable) All() []*EvilTypeRow {
	if t == nil {
		return nil
	}
	return t.rows
}

// Get returns the config of identity or nil (Java getOrThrow).
func (t *EvilTypeTable) Get(identity int32) *EvilTypeRow {
	if t == nil {
		return nil
	}
	return t.byIdentity[identity]
}

// ---------- Y妖傀套装_EvilSuit ----------

// EvilSuitRow is one evil suit tier config (Java
// EvilSuitAbstractCache.EvilSuitCfg).
type EvilSuitRow struct {
	ID      int32
	SuitID  int32
	SuitNum int32
	Attrs   []Keyv
}

// EvilSuitTable indexes EvilSuit.csv by suitId (collector in file order).
type EvilSuitTable struct {
	rows     []*EvilSuitRow
	bySuitID map[int32][]*EvilSuitRow
}

func newEvilSuitTable(raw *Table) *EvilSuitTable {
	t := &EvilSuitTable{bySuitID: map[int32][]*EvilSuitRow{}}
	for _, r := range raw.Rows {
		row := &EvilSuitRow{
			ID:      r.Int32("id"),
			SuitID:  r.Int32("suitId"),
			SuitNum: r.Int32("suitNum"),
			Attrs:   r.Keyvs("attrs"),
		}
		t.rows = append(t.rows, row)
		t.bySuitID[row.SuitID] = append(t.bySuitID[row.SuitID], row)
	}
	return t
}

// All returns all rows in file order.
func (t *EvilSuitTable) All() []*EvilSuitRow {
	if t == nil {
		return nil
	}
	return t.rows
}

// Collector returns the suit tiers of suitId in file order, or nil (Java
// getInSuitIdCollector throws DesignNotFoundException when nil).
func (t *EvilSuitTable) Collector(suitID int32) []*EvilSuitRow {
	if t == nil {
		return nil
	}
	return t.bySuitID[suitID]
}

// ---------- Y妖魂_EvilSoul ----------

// EvilSoulRow is one evil soul refine config (Java
// EvilSoulAbstractCache.EvilSoulCfg).
type EvilSoulRow struct {
	ID           int32
	Name         string
	Quality      int32
	RefineTime   int32 // hours
	Reward       []Item
	WeightReward []RandomItem
	RandomReward []RandomItem
}

// EvilSoulTable indexes EvilSoul.csv by id and keeps a quality-descending copy
// (Java EvilSoulCache.getSortList).
type EvilSoulTable struct {
	rows  []*EvilSoulRow
	byID  map[int32]*EvilSoulRow
	sortL []*EvilSoulRow
}

func newEvilSoulTable(raw *Table) *EvilSoulTable {
	t := &EvilSoulTable{byID: map[int32]*EvilSoulRow{}}
	for _, r := range raw.Rows {
		row := &EvilSoulRow{
			ID:           r.Int32("id"),
			Name:         r.Str("name"),
			Quality:      r.Int32("quality"),
			RefineTime:   r.Int32("refineTime"),
			Reward:       r.Items("reward"),
			WeightReward: parseRandomItems(r.raw("wightReward")),
			RandomReward: parseRandomItems(r.raw("randomReward")),
		}
		t.rows = append(t.rows, row)
		t.byID[row.ID] = row
	}
	t.sortL = append([]*EvilSoulRow(nil), t.rows...)
	sort.SliceStable(t.sortL, func(i, j int) bool { return t.sortL[i].Quality > t.sortL[j].Quality })
	return t
}

// All returns all rows in file order.
func (t *EvilSoulTable) All() []*EvilSoulRow {
	if t == nil {
		return nil
	}
	return t.rows
}

// AllSorted returns all rows sorted by quality descending (stable).
func (t *EvilSoulTable) AllSorted() []*EvilSoulRow {
	if t == nil {
		return nil
	}
	return t.sortL
}

// Get returns the config of id or nil (Java getOrThrow).
func (t *EvilSoulTable) Get(id int32) *EvilSoulRow {
	if t == nil {
		return nil
	}
	return t.byID[id]
}
