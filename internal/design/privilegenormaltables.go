package design

// ---------- P普通特权表_PrivilegeNormal ----------

// PrivilegeNormalRow is one normal privilege config (Java
// PrivilegeNormalAbstractCache.PrivilegeNormalCfg).
type PrivilegeNormalRow struct {
	ID              int32
	RechargeID      int32
	Days            int32
	Active          int32
	RechargeRewards []Item
	DailyRewards    []Item
	ChooseRewards   []Item
	ItemBg          string
	ItemlistBg      string
}

// PrivilegeNormalTable holds PrivilegeNormal.csv rows in file order and
// indexes them by id and rechargeId (Java #unique id / #index rechargeId).
type PrivilegeNormalTable struct {
	rows         []*PrivilegeNormalRow
	byID         map[int32]*PrivilegeNormalRow
	byRechargeID map[int32]*PrivilegeNormalRow
}

func newPrivilegeNormalTable(raw *Table) *PrivilegeNormalTable {
	t := &PrivilegeNormalTable{
		byID:         map[int32]*PrivilegeNormalRow{},
		byRechargeID: map[int32]*PrivilegeNormalRow{},
	}
	for _, r := range raw.Rows {
		row := &PrivilegeNormalRow{
			ID:              r.Int32("id"),
			RechargeID:      r.Int32("rechargeId"),
			Days:            r.Int32("days"),
			Active:          r.Int32("active"),
			RechargeRewards: r.Items("rechargeRewards"),
			DailyRewards:    r.Items("dailyRewards"),
			ChooseRewards:   r.Items("chooseRewards"),
			ItemBg:          r.Str("itemBg"),
			ItemlistBg:      r.Str("itemlistBg"),
		}
		t.rows = append(t.rows, row)
		t.byID[row.ID] = row
		t.byRechargeID[row.RechargeID] = row
	}
	return t
}

// All returns all configs in file order.
func (t *PrivilegeNormalTable) All() []*PrivilegeNormalRow {
	if t == nil {
		return nil
	}
	return t.rows
}

// Get returns the config of a privilege id or nil (Java
// PrivilegeNormalCache.getOrThrow when nil -> DESIGN_NOT_FOUND).
func (t *PrivilegeNormalTable) Get(id int32) *PrivilegeNormalRow {
	if t == nil {
		return nil
	}
	return t.byID[id]
}

// GetByRechargeID returns the config whose rechargeId matches (Java
// findInRechargeIdIndex), or nil. As with the other #index lookups the last
// row wins on duplicate keys.
func (t *PrivilegeNormalTable) GetByRechargeID(rechargeID int32) *PrivilegeNormalRow {
	if t == nil {
		return nil
	}
	return t.byRechargeID[rechargeID]
}
