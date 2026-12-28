package design

import "sort"

// ---------- T图鉴层级表_HandbookCatalog ----------

// HandbookCatalogRow is one handbook catalog (tier) config (Java
// HandbookCatalogCache.HandbookCatalogCfg).
type HandbookCatalogRow struct {
	ID        int32
	Type      int32 // 图鉴类型 (0 总览, 1 英雄, 2 怪物)
	Group     int32
	GroupName string
	Subtype   int32
	Quality   int32
}

// HandbookCatalogTable groups HandbookCatalog.csv rows by type.
type HandbookCatalogTable struct {
	rows   []*HandbookCatalogRow
	byID   map[int32]*HandbookCatalogRow
	byType map[int32][]*HandbookCatalogRow
}

func newHandbookCatalogTable(raw *Table) *HandbookCatalogTable {
	t := &HandbookCatalogTable{byID: map[int32]*HandbookCatalogRow{}, byType: map[int32][]*HandbookCatalogRow{}}
	for _, r := range raw.Rows {
		row := &HandbookCatalogRow{
			ID:        r.Int32("id"),
			Type:      r.Int32("type"),
			Group:     r.Int32("group"),
			GroupName: r.Str("groupName"),
			Subtype:   r.Int32("subtype"),
			Quality:   r.Int32("quality"),
		}
		t.rows = append(t.rows, row)
		t.byID[row.ID] = row
		t.byType[row.Type] = append(t.byType[row.Type], row)
	}
	return t
}

// All returns all rows in file order.
func (t *HandbookCatalogTable) All() []*HandbookCatalogRow {
	if t == nil {
		return nil
	}
	return t.rows
}

// Get returns the catalog config of id, or nil.
func (t *HandbookCatalogTable) Get(id int32) *HandbookCatalogRow {
	if t == nil {
		return nil
	}
	return t.byID[id]
}

// GetInTypeCollector returns the rows of one book type in file order
// (Java typeCollector; nil when the type is not configured).
func (t *HandbookCatalogTable) GetInTypeCollector(typ int32) []*HandbookCatalogRow {
	if t == nil {
		return nil
	}
	return t.byType[typ]
}

// Types returns the configured book types in ascending order (Java
// getTypes returns the typeCollector key set).
func (t *HandbookCatalogTable) Types() []int32 {
	if t == nil {
		return nil
	}
	out := make([]int32, 0, len(t.byType))
	for k := range t.byType {
		out = append(out, k)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

// ---------- T图鉴列表配置表_HandbookIdentity ----------

// HandbookIdentityRow is one handbook element config (Java
// HandbookIdentityCache.HandbookIdentityCfg).
type HandbookIdentityRow struct {
	ID      int32 // 图鉴ID (英雄/怪物 identity)
	Quality int32
	UpType  int32 // 1 英雄等级 2 道具消耗
	Catalog int32
	Suit    int32
}

// HandbookIdentityTable indexes HandbookIdentity.csv by catalog and suit.
type HandbookIdentityTable struct {
	rows      []*HandbookIdentityRow
	byID      map[int32]*HandbookIdentityRow
	byCatalog map[int32][]*HandbookIdentityRow
	bySuit    map[int32][]*HandbookIdentityRow
}

func newHandbookIdentityTable(raw *Table) *HandbookIdentityTable {
	t := &HandbookIdentityTable{
		byID:      map[int32]*HandbookIdentityRow{},
		byCatalog: map[int32][]*HandbookIdentityRow{},
		bySuit:    map[int32][]*HandbookIdentityRow{},
	}
	for _, r := range raw.Rows {
		row := &HandbookIdentityRow{
			ID:      r.Int32("id"),
			Quality: r.Int32("quality"),
			UpType:  r.Int32("upType"),
			Catalog: r.Int32("catalog"),
			Suit:    r.Int32("suit"),
		}
		t.rows = append(t.rows, row)
		t.byID[row.ID] = row
		t.byCatalog[row.Catalog] = append(t.byCatalog[row.Catalog], row)
		t.bySuit[row.Suit] = append(t.bySuit[row.Suit], row)
	}
	return t
}

// All returns all rows in file order.
func (t *HandbookIdentityTable) All() []*HandbookIdentityRow {
	if t == nil {
		return nil
	}
	return t.rows
}

// Get returns the element config of id, or nil.
func (t *HandbookIdentityTable) Get(id int32) *HandbookIdentityRow {
	if t == nil {
		return nil
	}
	return t.byID[id]
}

// FindInCatalogCollector returns the elements of one catalog in file order
// (Java findInCatalogCollector; nil when the catalog is not configured).
func (t *HandbookIdentityTable) FindInCatalogCollector(catalog int32) []*HandbookIdentityRow {
	if t == nil {
		return nil
	}
	return t.byCatalog[catalog]
}

// FindInSuitCollector returns the elements of one suit in file order
// (Java findInSuitCollector; nil when the suit is not configured).
func (t *HandbookIdentityTable) FindInSuitCollector(suit int32) []*HandbookIdentityRow {
	if t == nil {
		return nil
	}
	return t.bySuit[suit]
}

// ---------- T图鉴等级表_HandbookLevel ----------

// HandbookLevelRow is one handbook level config (Java
// HandbookLevelCache.HandbookLevelCfg).
type HandbookLevelRow struct {
	ID        int32
	Quality   int32
	UpType    int32
	Level     int32
	NeedLevel int32
	NeedCost  int32
	Point     int32
	Attrs     []Keyv
}

// HandbookLevelTable indexes HandbookLevel.csv by (quality, upType, level).
type HandbookLevelTable struct {
	rows []*HandbookLevelRow
	idx  map[int64]map[int64]map[int64]*HandbookLevelRow
}

func newHandbookLevelTable(raw *Table) *HandbookLevelTable {
	t := &HandbookLevelTable{idx: map[int64]map[int64]map[int64]*HandbookLevelRow{}}
	for _, r := range raw.Rows {
		row := &HandbookLevelRow{
			ID:        r.Int32("id"),
			Quality:   r.Int32("quality"),
			UpType:    r.Int32("upType"),
			Level:     r.Int32("level"),
			NeedLevel: r.Int32("needLevel"),
			NeedCost:  r.Int32("needCost"),
			Point:     r.Int32("point"),
			Attrs:     r.Keyvs("attrs"),
		}
		t.rows = append(t.rows, row)
		l1 := t.idx[int64(row.Quality)]
		if l1 == nil {
			l1 = map[int64]map[int64]*HandbookLevelRow{}
			t.idx[int64(row.Quality)] = l1
		}
		l2 := l1[int64(row.UpType)]
		if l2 == nil {
			l2 = map[int64]*HandbookLevelRow{}
			l1[int64(row.UpType)] = l2
		}
		l2[int64(row.Level)] = row
	}
	return t
}

// All returns all rows in file order.
func (t *HandbookLevelTable) All() []*HandbookLevelRow {
	if t == nil {
		return nil
	}
	return t.rows
}

// Find returns the level config of (quality, upType, level), or nil (Java
// findInQualityUpTypeLevelIndex).
func (t *HandbookLevelTable) Find(quality, upType, level int32) *HandbookLevelRow {
	if t == nil {
		return nil
	}
	l1 := t.idx[int64(quality)]
	if l1 == nil {
		return nil
	}
	l2 := l1[int64(upType)]
	if l2 == nil {
		return nil
	}
	return l2[int64(level)]
}

// ---------- T图鉴套装属性表_HandbookSuit ----------

// HandbookSuitRow is one handbook suit bonus (Java HandbookSuitCache.HandbookSuitCfg).
type HandbookSuitRow struct {
	ID       int32
	Attrs    []Keyv
	Describe string
}

// HandbookSuitTable indexes HandbookSuit.csv by id.
type HandbookSuitTable struct {
	rows []*HandbookSuitRow
	byID map[int32]*HandbookSuitRow
}

func newHandbookSuitTable(raw *Table) *HandbookSuitTable {
	t := &HandbookSuitTable{byID: map[int32]*HandbookSuitRow{}}
	for _, r := range raw.Rows {
		row := &HandbookSuitRow{
			ID:       r.Int32("id"),
			Attrs:    r.Keyvs("attrs"),
			Describe: r.Str("describe"),
		}
		t.rows = append(t.rows, row)
		t.byID[row.ID] = row
	}
	return t
}

// All returns all rows in file order.
func (t *HandbookSuitTable) All() []*HandbookSuitRow {
	if t == nil {
		return nil
	}
	return t.rows
}

// Get returns the suit config of id, or nil.
func (t *HandbookSuitTable) Get(id int32) *HandbookSuitRow {
	if t == nil {
		return nil
	}
	return t.byID[id]
}

// ---------- T图鉴收集进度奖励表_HandbookProcessor ----------

// HandbookProcessorRow is one total point reward tier (Java
// HandbookProcessorCache.HandbookProcessorCfg).
type HandbookProcessorRow struct {
	Level     int32
	NeedPoint int32
	Rewards   []Item
}

// HandbookProcessorTable indexes HandbookProcessor.csv by level.
type HandbookProcessorTable struct {
	rows    []*HandbookProcessorRow
	byLevel map[int32]*HandbookProcessorRow
}

func newHandbookProcessorTable(raw *Table) *HandbookProcessorTable {
	t := &HandbookProcessorTable{byLevel: map[int32]*HandbookProcessorRow{}}
	for _, r := range raw.Rows {
		row := &HandbookProcessorRow{
			Level:     r.Int32("level"),
			NeedPoint: r.Int32("needPoint"),
			Rewards:   r.Items("rewards"),
		}
		t.rows = append(t.rows, row)
		t.byLevel[row.Level] = row
	}
	return t
}

// All returns all rows in file order.
func (t *HandbookProcessorTable) All() []*HandbookProcessorRow {
	if t == nil {
		return nil
	}
	return t.rows
}

// Get returns the reward tier of a level, or nil.
func (t *HandbookProcessorTable) Get(level int32) *HandbookProcessorRow {
	if t == nil {
		return nil
	}
	return t.byLevel[level]
}
