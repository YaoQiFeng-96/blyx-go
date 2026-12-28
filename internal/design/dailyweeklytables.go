package design

// ---------- R日常周常任务表_DailyWeeklyTask / R日常周常活跃宝箱_DailyWeeklyGiftBox ----------

// DailyWeeklyTaskRow is one daily/weekly task config (Java
// DailyWeeklyTaskAbstractCache.DailyWeeklyTaskCfg; DailyWeeklyTaskCache.
// DailyWeeklyTaskConfig adds ITaskConfig: identity=taskType,
// needConditions=taskParams, targetNum=taskTargetNum).
type DailyWeeklyTaskRow struct {
	ID            int32
	Type          int32 // 1 daily, 2 weekly
	TaskType      string
	TaskParams    []int64
	TaskTargetNum int64
	RewardPoints  []Item
}

// DailyWeeklyTaskTable indexes DailyWeeklyTask.csv by id and type.
type DailyWeeklyTaskTable struct {
	rows   []*DailyWeeklyTaskRow
	byID   map[int32]*DailyWeeklyTaskRow
	byType map[int32][]*DailyWeeklyTaskRow
}

func newDailyWeeklyTaskTable(raw *Table) *DailyWeeklyTaskTable {
	t := &DailyWeeklyTaskTable{
		byID:   make(map[int32]*DailyWeeklyTaskRow, len(raw.Rows)),
		byType: map[int32][]*DailyWeeklyTaskRow{},
	}
	for _, r := range raw.Rows {
		row := &DailyWeeklyTaskRow{
			ID:            r.Int32("id"),
			Type:          r.Int32("type"),
			TaskType:      r.Str("taskType"),
			TaskParams:    r.Ints("taskParams"),
			TaskTargetNum: r.Int("taskTargetNum"),
			RewardPoints:  r.Items("rewardPoints"),
		}
		t.rows = append(t.rows, row)
		t.byID[row.ID] = row
		t.byType[row.Type] = append(t.byType[row.Type], row)
	}
	return t
}

// All returns all task configs in file order.
func (t *DailyWeeklyTaskTable) All() []*DailyWeeklyTaskRow {
	if t == nil {
		return nil
	}
	return t.rows
}

// Get returns a task config by id, or nil (Java getOrThrow turns nil into
// DesignNotFoundException).
func (t *DailyWeeklyTaskTable) Get(id int32) *DailyWeeklyTaskRow {
	if t == nil {
		return nil
	}
	return t.byID[id]
}

// Collector returns the configs of a type in file order, or nil (Java
// DailyWeeklyTaskCache.getInTypeCollector throws DesignNotFoundException when
// the type has no rows).
func (t *DailyWeeklyTaskTable) Collector(typ int32) []*DailyWeeklyTaskRow {
	if t == nil {
		return nil
	}
	return t.byType[typ]
}

// DailyWeeklyGiftBoxRow is one activity-point gift box config (Java
// DailyWeeklyGiftBoxAbstractCache.DailyWeeklyGiftBoxCfg).
type DailyWeeklyGiftBoxRow struct {
	ID        int32
	Type      int32
	RewardNum int32
	Points    int32 // activity points required
	Rewards   []Item
}

// DailyWeeklyGiftBoxTable indexes DailyWeeklyGiftBox.csv by id and type.
type DailyWeeklyGiftBoxTable struct {
	rows   []*DailyWeeklyGiftBoxRow
	byID   map[int32]*DailyWeeklyGiftBoxRow
	byType map[int32][]*DailyWeeklyGiftBoxRow
	byNum  map[int64]*DailyWeeklyGiftBoxRow
}

func newDailyWeeklyGiftBoxTable(raw *Table) *DailyWeeklyGiftBoxTable {
	t := &DailyWeeklyGiftBoxTable{
		byID:   make(map[int32]*DailyWeeklyGiftBoxRow, len(raw.Rows)),
		byType: map[int32][]*DailyWeeklyGiftBoxRow{},
		byNum:  map[int64]*DailyWeeklyGiftBoxRow{},
	}
	for _, r := range raw.Rows {
		row := &DailyWeeklyGiftBoxRow{
			ID:        r.Int32("id"),
			Type:      r.Int32("type"),
			RewardNum: r.Int32("rewardNum"),
			Points:    r.Int32("points"),
			Rewards:   r.Items("rewards"),
		}
		t.rows = append(t.rows, row)
		t.byID[row.ID] = row
		t.byType[row.Type] = append(t.byType[row.Type], row)
		t.byNum[int64(row.Type)<<32|int64(uint32(row.RewardNum))] = row
	}
	return t
}

// All returns all gift box configs in file order.
func (t *DailyWeeklyGiftBoxTable) All() []*DailyWeeklyGiftBoxRow {
	if t == nil {
		return nil
	}
	return t.rows
}

// Get returns a gift box config by id, or nil.
func (t *DailyWeeklyGiftBoxTable) Get(id int32) *DailyWeeklyGiftBoxRow {
	if t == nil {
		return nil
	}
	return t.byID[id]
}

// Collector returns the gift box configs of a type in file order, or nil
// (Java DailyWeeklyGiftBoxCache.getInTypeCollector throws DesignNotFoundException
// when the type has no rows).
func (t *DailyWeeklyGiftBoxTable) Collector(typ int32) []*DailyWeeklyGiftBoxRow {
	if t == nil {
		return nil
	}
	return t.byType[typ]
}

// FindByTypeRewardNum ports findInTypeRewardNumIndex: the row of (type,
// rewardNum) or nil.
func (t *DailyWeeklyGiftBoxTable) FindByTypeRewardNum(typ, rewardNum int32) *DailyWeeklyGiftBoxRow {
	if t == nil {
		return nil
	}
	return t.byNum[int64(typ)<<32|int64(uint32(rewardNum))]
}
