package design

// ---------- C成就任务表_AchievementTask / C成就点数奖励表_AchievementPoints ----------

// AchievementTaskRow is one achievement task config (Java
// AchievementTaskAbstractCache.AchievementTaskCfg; AchievementTaskCache.
// AchievementTaskConfig adds ITaskConfig: identity=taskType,
// needConditions=taskParams, targetNum=taskTargetNum).
type AchievementTaskRow struct {
	ID            int32
	PreTask       int32
	TaskType      string
	TaskParams    []int64
	TaskTargetNum int64
	Rewards       []Item
}

// AchievementTaskTable indexes AchievementTask.csv by id, preTask and taskType.
type AchievementTaskTable struct {
	rows              []*AchievementTaskRow
	byID              map[int32]*AchievementTaskRow
	preTaskIndex      map[int32]*AchievementTaskRow
	taskTypeCollector map[string][]*AchievementTaskRow
	taskTypeOrder     []string
}

func newAchievementTaskTable(raw *Table) *AchievementTaskTable {
	t := &AchievementTaskTable{
		byID:              make(map[int32]*AchievementTaskRow, len(raw.Rows)),
		preTaskIndex:      make(map[int32]*AchievementTaskRow, len(raw.Rows)),
		taskTypeCollector: map[string][]*AchievementTaskRow{},
	}
	for _, r := range raw.Rows {
		row := &AchievementTaskRow{
			ID:            r.Int32("id"),
			PreTask:       r.Int32("preTask"),
			TaskType:      r.Str("taskType"),
			TaskParams:    r.Ints("taskParams"),
			TaskTargetNum: r.Int("taskTargetNum"),
			Rewards:       r.Items("rewards"),
		}
		t.rows = append(t.rows, row)
		t.byID[row.ID] = row
		// Java preTaskIndex is a HashMap put in file order: the last row with
		// the same preTask wins.
		t.preTaskIndex[row.PreTask] = row
		if _, ok := t.taskTypeCollector[row.TaskType]; !ok {
			t.taskTypeOrder = append(t.taskTypeOrder, row.TaskType)
		}
		t.taskTypeCollector[row.TaskType] = append(t.taskTypeCollector[row.TaskType], row)
	}
	return t
}

// All returns all task configs in file order.
func (t *AchievementTaskTable) All() []*AchievementTaskRow {
	if t == nil {
		return nil
	}
	return t.rows
}

// Get returns a task config by id, or nil (Java getOrThrow turns nil into
// DesignNotFoundException).
func (t *AchievementTaskTable) Get(id int32) *AchievementTaskRow {
	if t == nil {
		return nil
	}
	return t.byID[id]
}

// FindByPreTask ports findInPreTaskIndex: the row whose preTask equals the
// argument (last row in file order on duplicates), or nil.
func (t *AchievementTaskTable) FindByPreTask(preTask int32) *AchievementTaskRow {
	if t == nil {
		return nil
	}
	return t.preTaskIndex[preTask]
}

// TaskTypes returns the taskType keys in first-seen file order. Java iterates
// the taskTypeCollector HashMap with unspecified order; Go uses the CSV order
// so the AchievementInfoResponse task list is deterministic.
func (t *AchievementTaskTable) TaskTypes() []string {
	if t == nil {
		return nil
	}
	return t.taskTypeOrder
}

// Collector returns the configs of a taskType in file order, or nil (Java
// getInTaskTypeCollector throws DesignNotFoundException when absent).
func (t *AchievementTaskTable) Collector(taskType string) []*AchievementTaskRow {
	if t == nil {
		return nil
	}
	return t.taskTypeCollector[taskType]
}

// AchievementPointsRow is one achievement point reward config (Java
// AchievementPointsAbstractCache.AchievementPointsCfg).
type AchievementPointsRow struct {
	ID        int32
	NeedPoint int32
	Rewards   []Item
}

// AchievementPointsTable indexes AchievementPoints.csv by id.
type AchievementPointsTable struct {
	rows []*AchievementPointsRow
	byID map[int32]*AchievementPointsRow
}

func newAchievementPointsTable(raw *Table) *AchievementPointsTable {
	t := &AchievementPointsTable{
		byID: make(map[int32]*AchievementPointsRow, len(raw.Rows)),
	}
	for _, r := range raw.Rows {
		row := &AchievementPointsRow{
			ID:        r.Int32("id"),
			NeedPoint: r.Int32("needPoint"),
			Rewards:   r.Items("rewards"),
		}
		t.rows = append(t.rows, row)
		t.byID[row.ID] = row
	}
	return t
}

// All returns all point reward configs in file order.
func (t *AchievementPointsTable) All() []*AchievementPointsRow {
	if t == nil {
		return nil
	}
	return t.rows
}

// Get returns a point reward config by id, or nil (Java getOrNull).
func (t *AchievementPointsTable) Get(id int32) *AchievementPointsRow {
	if t == nil {
		return nil
	}
	return t.byID[id]
}
