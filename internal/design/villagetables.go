package design

// ---------- X仙境守卫(村庄)_Fairyland ----------

// FairylandRow is one village defense level config (Java FairylandCfg).
type FairylandRow struct {
	ID           int32
	Reward       []Item // single reward ("item#num")
	GodHP        int32
	FenceHP      int32
	FenceBuild   []Item // single cost ("item#num")
	RandomReward []int32
	ShowRewrad   []int32
}

// FairylandTable indexes Fairyland.csv by id.
type FairylandTable struct {
	rows []*FairylandRow
	byID map[int32]*FairylandRow
}

func newFairylandTable(raw *Table) *FairylandTable {
	t := &FairylandTable{byID: map[int32]*FairylandRow{}}
	for _, r := range raw.Rows {
		row := &FairylandRow{
			ID:           r.Int32("id"),
			Reward:       r.Items("reward"),
			GodHP:        r.Int32("godHP"),
			FenceHP:      r.Int32("fenceHP"),
			FenceBuild:   r.Items("fenceBuild"),
			RandomReward: r.Int32s("randomReward"),
			ShowRewrad:   r.Int32s("showRewrad"),
		}
		t.rows = append(t.rows, row)
		t.byID[row.ID] = row
	}
	return t
}

// All returns all rows in file order.
func (t *FairylandTable) All() []*FairylandRow {
	if t == nil {
		return nil
	}
	return t.rows
}

// Get returns the fairyland config of id, or nil.
func (t *FairylandTable) Get(id int32) *FairylandRow {
	if t == nil {
		return nil
	}
	return t.byID[id]
}

// ---------- X仙境守卫怪物表(村庄)_FairylandMonster ----------

// FairylandMonsterRow is one village defense wave config.
type FairylandMonsterRow struct {
	ID          int32
	Difficulty  int32
	Wave        int32
	Monsters    []Monster
	RefreshType int32
}

// FairylandMonsterTable indexes FairylandMonster.csv by (difficulty, wave)
// (later rows overwrite earlier ones like the Java HashMap) and keeps the
// difficulty collector in file order.
type FairylandMonsterTable struct {
	rows   []*FairylandMonsterRow
	byKey  map[int64]*FairylandMonsterRow
	byDiff map[int32][]*FairylandMonsterRow
}

func pairDifficultyWave(difficulty, wave int32) int64 {
	return int64(difficulty)<<32 | int64(uint32(wave))
}

func newFairylandMonsterTable(raw *Table) *FairylandMonsterTable {
	t := &FairylandMonsterTable{
		byKey:  map[int64]*FairylandMonsterRow{},
		byDiff: map[int32][]*FairylandMonsterRow{},
	}
	for _, r := range raw.Rows {
		row := &FairylandMonsterRow{
			ID:          r.Int32("id"),
			Difficulty:  r.Int32("difficulty"),
			Wave:        r.Int32("wave"),
			Monsters:    parseMonsterCell(r.Str("monsters")),
			RefreshType: r.Int32("refreshType"),
		}
		t.rows = append(t.rows, row)
		t.byKey[pairDifficultyWave(row.Difficulty, row.Wave)] = row
		t.byDiff[row.Difficulty] = append(t.byDiff[row.Difficulty], row)
	}
	return t
}

// All returns all rows in file order.
func (t *FairylandMonsterTable) All() []*FairylandMonsterRow {
	if t == nil {
		return nil
	}
	return t.rows
}

// FindInDifficultyWaveIndex returns the row of (difficulty, wave), or nil.
func (t *FairylandMonsterTable) FindInDifficultyWaveIndex(difficulty, wave int32) *FairylandMonsterRow {
	if t == nil {
		return nil
	}
	return t.byKey[pairDifficultyWave(difficulty, wave)]
}

// FindInDifficultyCollector returns the wave rows of one difficulty in file
// order, or nil.
func (t *FairylandMonsterTable) FindInDifficultyCollector(difficulty int32) []*FairylandMonsterRow {
	if t == nil {
		return nil
	}
	return t.byDiff[difficulty]
}

// ---------- X仙境排行奖励表_VillageRank ----------

// VillageRankRow is one village rank settlement reward config.
type VillageRankRow struct {
	ID      int32
	RankMax int32
	RankMin int32
	Reward  []Item
}

// VillageRankTable holds VillageRank.csv rows in file order (Java all()).
type VillageRankTable struct {
	rows []*VillageRankRow
}

func newVillageRankTable(raw *Table) *VillageRankTable {
	t := &VillageRankTable{}
	for _, r := range raw.Rows {
		t.rows = append(t.rows, &VillageRankRow{
			ID:      r.Int32("id"),
			RankMax: r.Int32("rankMax"),
			RankMin: r.Int32("rankMin"),
			Reward:  r.Items("reward"),
		})
	}
	return t
}

// All returns all rows in file order.
func (t *VillageRankTable) All() []*VillageRankRow {
	if t == nil {
		return nil
	}
	return t.rows
}

// GetRankReward ports VillageRankCache.getRankReward: the first row with
// rankMax <= rank <= rankMin, otherwise the last row's reward.
func (t *VillageRankTable) GetRankReward(rank int32) []Item {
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

// ---------- F副本工具书表_DungeonBook ----------

// DungeonBookRow is one skill book drop config.
type DungeonBookRow struct {
	ID      int32
	SkillID int32
	Weight  int32
}

// DungeonBookTable holds DungeonBook.csv rows in file order.
type DungeonBookTable struct {
	rows []*DungeonBookRow
}

func newDungeonBookTable(raw *Table) *DungeonBookTable {
	t := &DungeonBookTable{}
	for _, r := range raw.Rows {
		t.rows = append(t.rows, &DungeonBookRow{
			ID:      r.Int32("id"),
			SkillID: r.Int32("skillId"),
			Weight:  r.Int32("weight"),
		})
	}
	return t
}

// All returns all rows in file order.
func (t *DungeonBookTable) All() []*DungeonBookRow {
	if t == nil {
		return nil
	}
	return t.rows
}
