package design

// ---------- L炼狱轮回_Purgatory ----------

// PurgatoryRow is one purgatory level config (Java PurgatoryCfg).
type PurgatoryRow struct {
	ID        int32
	SceneID   int32
	BoostDrop []int32
	BossDrop  []int32
	AttrStash int32
	PlusCost  []Item // single cost ("item#num")
}

// PurgatoryTable indexes Purgatory.csv by id.
type PurgatoryTable struct {
	rows  []*PurgatoryRow
	byKey map[int32]*PurgatoryRow
}

func newPurgatoryTable(raw *Table) *PurgatoryTable {
	t := &PurgatoryTable{byKey: map[int32]*PurgatoryRow{}}
	for _, r := range raw.Rows {
		row := &PurgatoryRow{
			ID:        r.Int32("id"),
			SceneID:   r.Int32("sceneId"),
			BoostDrop: r.Int32s("boostDrop"),
			BossDrop:  r.Int32s("bossDrop"),
			AttrStash: r.Int32("attrStash"),
			PlusCost:  r.Items("plusCost"),
		}
		t.rows = append(t.rows, row)
		t.byKey[row.ID] = row
	}
	return t
}

func (t *PurgatoryTable) All() []*PurgatoryRow {
	if t == nil {
		return nil
	}
	return t.rows
}

func (t *PurgatoryTable) Get(id int32) *PurgatoryRow {
	if t == nil {
		return nil
	}
	return t.byKey[id]
}

// ---------- L炼狱属性库_PurgatoryAttr ----------

// PurgatoryAttrRow is one weighted attr candidate of a stash (Java
// PurgatoryAttrCfg).
type PurgatoryAttrRow struct {
	ID      int32
	StashID int32
	Attr    Keyv // single attr field ("attrId#value")
	Weight  int32
}

// PurgatoryAttrTable groups PurgatoryAttr.csv rows by stashId in file order.
type PurgatoryAttrTable struct {
	rows    []*PurgatoryAttrRow
	byStash map[int32][]*PurgatoryAttrRow
}

func newPurgatoryAttrTable(raw *Table) *PurgatoryAttrTable {
	t := &PurgatoryAttrTable{byStash: map[int32][]*PurgatoryAttrRow{}}
	for _, r := range raw.Rows {
		row := &PurgatoryAttrRow{
			ID:      r.Int32("id"),
			StashID: r.Int32("stashId"),
			Weight:  r.Int32("weight"),
		}
		if kvs := r.Keyvs("attr"); len(kvs) > 0 {
			row.Attr = kvs[0]
		}
		t.rows = append(t.rows, row)
		t.byStash[row.StashID] = append(t.byStash[row.StashID], row)
	}
	return t
}

func (t *PurgatoryAttrTable) All() []*PurgatoryAttrRow {
	if t == nil {
		return nil
	}
	return t.rows
}

// InStashCollector returns the rows of a stash in file order (nil when none).
func (t *PurgatoryAttrTable) InStashCollector(stashID int32) []*PurgatoryAttrRow {
	if t == nil {
		return nil
	}
	rows := t.byStash[stashID]
	if len(rows) == 0 {
		return nil
	}
	return rows
}

// ---------- L炼狱轮回怪物表_PurgatoryMonster ----------

// PurgatoryMonsterRow is one purgatory spawn config (Java PurgatoryMonsterCfg).
type PurgatoryMonsterRow struct {
	ID          int32
	Difficulty  int32
	ZoneID      int32
	RefreshID   int32
	Monster     []Keyv // monster id -> count
	RefreshType int32
	Time        int32
}

// PurgatoryMonsterTable indexes rows by (difficulty, zoneId, refreshId)
// (later rows overwrite earlier ones) and keeps the difficulty collector in
// file order.
type PurgatoryMonsterTable struct {
	rows   []*PurgatoryMonsterRow
	byKey  map[[3]int32]*PurgatoryMonsterRow
	byDiff map[int32][]*PurgatoryMonsterRow
}

func newPurgatoryMonsterTable(raw *Table) *PurgatoryMonsterTable {
	t := &PurgatoryMonsterTable{
		byKey:  map[[3]int32]*PurgatoryMonsterRow{},
		byDiff: map[int32][]*PurgatoryMonsterRow{},
	}
	for _, r := range raw.Rows {
		row := &PurgatoryMonsterRow{
			ID:          r.Int32("id"),
			Difficulty:  r.Int32("difficulty"),
			ZoneID:      r.Int32("zoneId"),
			RefreshID:   r.Int32("refreshId"),
			Monster:     r.Keyvs("monster"),
			RefreshType: r.Int32("refreshType"),
			Time:        r.Int32("time"),
		}
		t.rows = append(t.rows, row)
		t.byKey[[3]int32{row.Difficulty, row.ZoneID, row.RefreshID}] = row
		t.byDiff[row.Difficulty] = append(t.byDiff[row.Difficulty], row)
	}
	return t
}

func (t *PurgatoryMonsterTable) All() []*PurgatoryMonsterRow {
	if t == nil {
		return nil
	}
	return t.rows
}

func (t *PurgatoryMonsterTable) FindInDifficultyZoneIdRefreshIdIndex(difficulty, zoneID, refreshID int32) *PurgatoryMonsterRow {
	if t == nil {
		return nil
	}
	return t.byKey[[3]int32{difficulty, zoneID, refreshID}]
}

func (t *PurgatoryMonsterTable) FindInDifficultyCollector(difficulty int32) []*PurgatoryMonsterRow {
	if t == nil {
		return nil
	}
	rows := t.byDiff[difficulty]
	if len(rows) == 0 {
		return nil
	}
	return rows
}

// ---------- L炼狱洗练消耗_PurgatoryRefine ----------

// PurgatoryRefineRow is one refine cost config (Java PurgatoryRefineCfg),
// keyed by times.
type PurgatoryRefineRow struct {
	Times    int32
	PassCost []Item // single cost
	Cost     []Item // single cost
}

// PurgatoryRefineTable indexes PurgatoryRefine.csv by times.
type PurgatoryRefineTable struct {
	rows  []*PurgatoryRefineRow
	byKey map[int32]*PurgatoryRefineRow
}

func newPurgatoryRefineTable(raw *Table) *PurgatoryRefineTable {
	t := &PurgatoryRefineTable{byKey: map[int32]*PurgatoryRefineRow{}}
	for _, r := range raw.Rows {
		row := &PurgatoryRefineRow{
			Times:    r.Int32("times"),
			PassCost: r.Items("passCost"),
			Cost:     r.Items("cost"),
		}
		t.rows = append(t.rows, row)
		t.byKey[row.Times] = row
	}
	return t
}

func (t *PurgatoryRefineTable) All() []*PurgatoryRefineRow {
	if t == nil {
		return nil
	}
	return t.rows
}

func (t *PurgatoryRefineTable) Get(times int32) *PurgatoryRefineRow {
	if t == nil {
		return nil
	}
	return t.byKey[times]
}

// ---------- L炼狱排行奖励_PurgatoryRank ----------

// PurgatoryRankRow is one rank reward band (Java PurgatoryRankCfg).
type PurgatoryRankRow struct {
	ID      int32
	RankMax int32
	RankMin int32
	Reward  []Item
}

// PurgatoryRankTable holds PurgatoryRank.csv rows in file order.
type PurgatoryRankTable struct {
	rows []*PurgatoryRankRow
}

func newPurgatoryRankTable(raw *Table) *PurgatoryRankTable {
	t := &PurgatoryRankTable{}
	for _, r := range raw.Rows {
		t.rows = append(t.rows, &PurgatoryRankRow{
			ID:      r.Int32("id"),
			RankMax: r.Int32("rankMax"),
			RankMin: r.Int32("rankMin"),
			Reward:  r.Items("reward"),
		})
	}
	return t
}

func (t *PurgatoryRankTable) All() []*PurgatoryRankRow {
	if t == nil {
		return nil
	}
	return t.rows
}

// GetRankReward ports PurgatoryRankCache.getRankReward: the first row with
// rankMax <= rank <= rankMin, otherwise the last row's reward.
func (t *PurgatoryRankTable) GetRankReward(rank int32) []Item {
	if t == nil || len(t.rows) == 0 {
		return nil
	}
	for _, r := range t.rows {
		if r.RankMax <= rank && rank <= r.RankMin {
			return r.Reward
		}
	}
	return t.rows[len(t.rows)-1].Reward
}
