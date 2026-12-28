package design

// TreasureHouseRow mirrors
// com.xiugou.x1.design.module.autogen.TreasureHouseAbstractCache.TreasureHouseCfg
// (Z珍宝阁_TreasureHouse.csv).
type TreasureHouseRow struct {
	ID         int32
	Type       int32
	Period     int32
	RechargeID int32
	RewardID   int32
	Condition  []Keyv
	LimitType  int32
	LimitNum   int32
	Reward     []Item
}

type treasureHouseKey struct {
	typ      int32
	period   int32
	recharge int32
}

type treasureHouseRewardKey struct {
	typ      int32
	period   int32
	rewardID int32
}

// TreasureHouseTable holds TreasureHouse.csv rows in file order with the
// type/period/rechargeId index, type/period/rewardId index and type/period
// collector of Java TreasureHouseAbstractCache.
type TreasureHouseTable struct {
	rows       []*TreasureHouseRow
	byRecharge map[treasureHouseKey]*TreasureHouseRow
	byReward   map[treasureHouseRewardKey]*TreasureHouseRow
	collector  map[treasureHouseKey][]*TreasureHouseRow
}

func newTreasureHouseTable(raw *Table) *TreasureHouseTable {
	t := &TreasureHouseTable{
		byRecharge: map[treasureHouseKey]*TreasureHouseRow{},
		byReward:   map[treasureHouseRewardKey]*TreasureHouseRow{},
		collector:  map[treasureHouseKey][]*TreasureHouseRow{},
	}
	for _, r := range raw.Rows {
		row := &TreasureHouseRow{
			ID:         r.Int32("id"),
			Type:       r.Int32("type"),
			Period:     r.Int32("period"),
			RechargeID: r.Int32("rechargeId"),
			RewardID:   r.Int32("rewardId"),
			Condition:  r.Keyvs("condition"),
			LimitType:  r.Int32("limitType"),
			LimitNum:   r.Int32("limitNum"),
			Reward:     r.Items("reward"),
		}
		t.rows = append(t.rows, row)
		t.byRecharge[treasureHouseKey{row.Type, row.Period, row.RechargeID}] = row
		t.byReward[treasureHouseRewardKey{row.Type, row.Period, row.RewardID}] = row
		ck := treasureHouseKey{row.Type, row.Period, 0}
		t.collector[ck] = append(t.collector[ck], row)
	}
	return t
}

// All returns all treasure house configs in file order.
func (t *TreasureHouseTable) All() []*TreasureHouseRow {
	if t == nil {
		return nil
	}
	return t.rows
}

// GetInTypePeriodRechargeIdIndex mirrors
// TreasureHouseCache.getInTypePeriodRechargeIdIndex: ok is false when absent
// (Java DesignNotFoundException).
func (t *TreasureHouseTable) GetInTypePeriodRechargeIdIndex(typ, period, rechargeID int32) (*TreasureHouseRow, bool) {
	if t == nil {
		return nil, false
	}
	row := t.byRecharge[treasureHouseKey{typ, period, rechargeID}]
	return row, row != nil
}

// FindInTypePeriodRechargeIdIndex mirrors findInTypePeriodRechargeIdIndex.
func (t *TreasureHouseTable) FindInTypePeriodRechargeIdIndex(typ, period, rechargeID int32) *TreasureHouseRow {
	if t == nil {
		return nil
	}
	return t.byRecharge[treasureHouseKey{typ, period, rechargeID}]
}

// GetInTypePeriodRewardIdIndex mirrors getInTypePeriodRewardIdIndex.
func (t *TreasureHouseTable) GetInTypePeriodRewardIdIndex(typ, period, rewardID int32) (*TreasureHouseRow, bool) {
	if t == nil {
		return nil, false
	}
	row := t.byReward[treasureHouseRewardKey{typ, period, rewardID}]
	return row, row != nil
}

// FindInTypePeriodRewardIdIndex mirrors findInTypePeriodRewardIdIndex.
func (t *TreasureHouseTable) FindInTypePeriodRewardIdIndex(typ, period, rewardID int32) *TreasureHouseRow {
	if t == nil {
		return nil
	}
	return t.byReward[treasureHouseRewardKey{typ, period, rewardID}]
}

// FindInTypePeriodCollector mirrors findInTypePeriodCollector: rows of the
// type/period in file order, or nil when absent.
func (t *TreasureHouseTable) FindInTypePeriodCollector(typ, period int32) []*TreasureHouseRow {
	if t == nil {
		return nil
	}
	return t.collector[treasureHouseKey{typ, period, 0}]
}

// GetInTypePeriodCollector mirrors getInTypePeriodCollector: ok is false when
// absent (Java DesignNotFoundException).
func (t *TreasureHouseTable) GetInTypePeriodCollector(typ, period int32) ([]*TreasureHouseRow, bool) {
	if t == nil {
		return nil, false
	}
	rows := t.collector[treasureHouseKey{typ, period, 0}]
	return rows, rows != nil
}
