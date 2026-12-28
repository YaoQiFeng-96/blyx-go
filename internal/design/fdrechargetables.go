package design

// ---------- S首充奖励_firstRecharge ----------

// FirstRechargeRow is one first-recharge daily reward config (Java
// FirstRechargeAbstractCache.FirstRechargeCfg).
type FirstRechargeRow struct {
	ID         int32
	RechargeID int32
	Day        int32
	Reward     []Item
}

// FirstRechargeTable holds FirstRecharge.csv rows in file order and indexes
// them by rechargeId -> day (Java #index rechargeId day).
type FirstRechargeTable struct {
	rows          []*FirstRechargeRow
	byRechargeDay map[int32]map[int32]*FirstRechargeRow
}

func newFirstRechargeTable(raw *Table) *FirstRechargeTable {
	t := &FirstRechargeTable{byRechargeDay: map[int32]map[int32]*FirstRechargeRow{}}
	for _, r := range raw.Rows {
		row := &FirstRechargeRow{
			ID:         r.Int32("id"),
			RechargeID: r.Int32("rechargeId"),
			Day:        r.Int32("day"),
			Reward:     r.Items("reward"),
		}
		t.rows = append(t.rows, row)
		layer := t.byRechargeDay[row.RechargeID]
		if layer == nil {
			layer = map[int32]*FirstRechargeRow{}
			t.byRechargeDay[row.RechargeID] = layer
		}
		layer[row.Day] = row
	}
	return t
}

// All returns all configs in file order.
func (t *FirstRechargeTable) All() []*FirstRechargeRow {
	if t == nil {
		return nil
	}
	return t.rows
}

// GetInRechargeIDDayIndex returns the config of (rechargeId, day); ok=false
// mirrors Java DesignNotFound.
func (t *FirstRechargeTable) GetInRechargeIDDayIndex(rechargeID, day int32) (*FirstRechargeRow, bool) {
	if t == nil {
		return nil, false
	}
	row := t.byRechargeDay[rechargeID][day]
	if row == nil {
		return nil, false
	}
	return row, true
}

// FindInRechargeIDDayIndex returns the config of (rechargeId, day) or nil.
func (t *FirstRechargeTable) FindInRechargeIDDayIndex(rechargeID, day int32) *FirstRechargeRow {
	row, _ := t.GetInRechargeIDDayIndex(rechargeID, day)
	return row
}

// ---------- M每日充值_DayRecharge ----------

// DayRechargeRow is one everyday-recharge product entry (Java
// DayRechargeAbstractCache.DayRechargeCfg).
type DayRechargeRow struct {
	ID        int32
	Round     int32
	ProductID int32
}

// DayRechargeTable holds DayRecharge.csv rows in file order and indexes them
// by productId and by round collector (Java #index productId / #collector round).
type DayRechargeTable struct {
	rows        []*DayRechargeRow
	byProductID map[int32]*DayRechargeRow
	byRound     map[int32][]*DayRechargeRow
}

func newDayRechargeTable(raw *Table) *DayRechargeTable {
	t := &DayRechargeTable{
		byProductID: map[int32]*DayRechargeRow{},
		byRound:     map[int32][]*DayRechargeRow{},
	}
	for _, r := range raw.Rows {
		row := &DayRechargeRow{
			ID:        r.Int32("id"),
			Round:     r.Int32("round"),
			ProductID: r.Int32("productId"),
		}
		t.rows = append(t.rows, row)
		t.byProductID[row.ProductID] = row
		t.byRound[row.Round] = append(t.byRound[row.Round], row)
	}
	return t
}

// All returns all configs in file order.
func (t *DayRechargeTable) All() []*DayRechargeRow {
	if t == nil {
		return nil
	}
	return t.rows
}

// GetInProductIDIndex returns the config of a productId; ok=false mirrors
// Java DesignNotFound. Last row wins on duplicate productId.
func (t *DayRechargeTable) GetInProductIDIndex(productID int32) (*DayRechargeRow, bool) {
	if t == nil {
		return nil, false
	}
	row := t.byProductID[productID]
	if row == nil {
		return nil, false
	}
	return row, true
}

// GetInRoundCollector returns the rows of a round in file order; ok=false
// mirrors Java DesignNotFound.
func (t *DayRechargeTable) GetInRoundCollector(round int32) ([]*DayRechargeRow, bool) {
	if t == nil {
		return nil, false
	}
	rows, ok := t.byRound[round]
	return rows, ok
}

// FindInRoundCollector returns the rows of a round or nil.
func (t *DayRechargeTable) FindInRoundCollector(round int32) []*DayRechargeRow {
	if t == nil {
		return nil
	}
	return t.byRound[round]
}
