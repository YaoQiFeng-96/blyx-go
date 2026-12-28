package design

// NpcBuildingRow is one row of J建筑物表_NpcBuilding.csv (建筑解锁配置).
type NpcBuildingRow struct {
	ID            int32
	Type          int32 // 1 功能建筑, 2 资源产出池, 3 仓库, 4/5/..., 9 特殊
	PreBuildingID int32
	FunctionID    int32
	OpenCondition int32
	CostThing     []Item
	Level         int32
}

// NpcBuildingTable indexes NpcBuilding.csv by id.
type NpcBuildingTable struct {
	rows  []*NpcBuildingRow
	byKey map[int32]*NpcBuildingRow
}

func newNpcBuildingTable(raw *Table) *NpcBuildingTable {
	t := &NpcBuildingTable{byKey: map[int32]*NpcBuildingRow{}}
	for _, r := range raw.Rows {
		row := &NpcBuildingRow{
			ID:            r.Int32("id"),
			Type:          r.Int32("type"),
			PreBuildingID: r.Int32("preBuildingId"),
			FunctionID:    r.Int32("functionId"),
			OpenCondition: r.Int32("openCondition"),
			CostThing:     r.Items("costThing"),
			Level:         r.Int32("level"),
		}
		t.rows = append(t.rows, row)
		t.byKey[row.ID] = row
	}
	return t
}

// All returns all rows in file order.
func (t *NpcBuildingTable) All() []*NpcBuildingRow {
	if t == nil {
		return nil
	}
	return t.rows
}

// Get returns the building config of id, or nil.
func (t *NpcBuildingTable) Get(id int32) *NpcBuildingRow {
	if t == nil {
		return nil
	}
	return t.byKey[id]
}
