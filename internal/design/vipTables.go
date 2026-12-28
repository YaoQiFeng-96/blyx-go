package design

// ---------- VIP特权表_PrivilegeBoost / VIP特权加成类型表_PrivilegeBoostType ----------

// PrivilegeBoostRow is one privilege config (Java PrivilegeBoostAbstractCache.
// PrivilegeBoostCfg). The first CSV column is "type" (privilege id).
type PrivilegeBoostRow struct {
	Type      int32
	Name      string
	Privilege []Keyv
}

// PrivilegeBoostTable indexes PrivilegeBoost.csv by type.
type PrivilegeBoostTable struct {
	rows   []*PrivilegeBoostRow
	byType map[int32]*PrivilegeBoostRow
}

func newPrivilegeBoostTable(raw *Table) *PrivilegeBoostTable {
	t := &PrivilegeBoostTable{byType: make(map[int32]*PrivilegeBoostRow, len(raw.Rows))}
	for _, r := range raw.Rows {
		row := &PrivilegeBoostRow{
			Type:      r.Int32("type"),
			Name:      r.Str("name"),
			Privilege: r.Keyvs("privilege"),
		}
		t.rows = append(t.rows, row)
		t.byType[row.Type] = row
	}
	return t
}

// All returns all rows in file order.
func (t *PrivilegeBoostTable) All() []*PrivilegeBoostRow {
	if t == nil {
		return nil
	}
	return t.rows
}

// Get returns the config of a privilege id or nil.
func (t *PrivilegeBoostTable) Get(id int32) *PrivilegeBoostRow {
	if t == nil {
		return nil
	}
	return t.byType[id]
}

// PrivilegeBoostTypeRow is one boost type config (Java
// PrivilegeBoostTypeAbstractCache.PrivilegeBoostTypeCfg). Path is the list of
// GameCause codes that get the boost; empty means every cause.
type PrivilegeBoostTypeRow struct {
	Type int32
	Path []int32
}

// PrivilegeBoostTypeTable indexes PrivilegeBoostType.csv by type.
type PrivilegeBoostTypeTable struct {
	rows   []*PrivilegeBoostTypeRow
	byType map[int32]*PrivilegeBoostTypeRow
}

func newPrivilegeBoostTypeTable(raw *Table) *PrivilegeBoostTypeTable {
	t := &PrivilegeBoostTypeTable{byType: make(map[int32]*PrivilegeBoostTypeRow, len(raw.Rows))}
	for _, r := range raw.Rows {
		row := &PrivilegeBoostTypeRow{
			Type: r.Int32("type"),
			Path: r.Int32s("path"),
		}
		t.rows = append(t.rows, row)
		t.byType[row.Type] = row
	}
	return t
}

// All returns all rows in file order.
func (t *PrivilegeBoostTypeTable) All() []*PrivilegeBoostTypeRow {
	if t == nil {
		return nil
	}
	return t.rows
}

// Get returns the config of a boost type or nil.
func (t *PrivilegeBoostTypeTable) Get(id int32) *PrivilegeBoostTypeRow {
	if t == nil {
		return nil
	}
	return t.byType[id]
}
