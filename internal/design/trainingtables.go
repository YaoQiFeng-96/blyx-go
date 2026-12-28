package design

// ---------- X训练营普通属性加成表_TrainingGeneralCamp ----------

// TrainingGeneralCampRow is one general training camp level config (Java
// TrainingGeneralCampCache.TrainingGeneralCampCfg). LevelAttr is the
// cumulative attribute of every row with id <= ID (Java loadAfterReady).
type TrainingGeneralCampRow struct {
	ID        int32 // 训练等级
	Level     int32 // 需要角色等级
	Attr      Keyv  // 属性字段名 (attr)
	CostThing []Item
	LevelAttr []Keyv
}

// TrainingGeneralCampTable indexes TrainingGeneralCamp.csv by id.
type TrainingGeneralCampTable struct {
	rows []*TrainingGeneralCampRow
	byID map[int32]*TrainingGeneralCampRow
}

func newTrainingGeneralCampTable(raw *Table) *TrainingGeneralCampTable {
	t := &TrainingGeneralCampTable{byID: map[int32]*TrainingGeneralCampRow{}}
	for _, r := range raw.Rows {
		row := &TrainingGeneralCampRow{
			ID:        r.Int32("id"),
			Level:     r.Int32("level"),
			CostThing: r.Items("costThing"),
		}
		if kvs := r.Keyvs("attr"); len(kvs) > 0 {
			row.Attr = kvs[0]
		}
		t.rows = append(t.rows, row)
		t.byID[row.ID] = row
	}
	// 累加：id 小于等于当前行的所有行属性相加（Java loadAfterReady）
	for _, c1 := range t.rows {
		var order []int32
		vals := map[int32]int64{}
		for _, c2 := range t.rows {
			if c2.ID > c1.ID || c2.Attr.Key == 0 {
				continue
			}
			if _, seen := vals[c2.Attr.Key]; !seen {
				order = append(order, c2.Attr.Key)
			}
			vals[c2.Attr.Key] += c2.Attr.Value
		}
		out := make([]Keyv, 0, len(order))
		for _, k := range order {
			out = append(out, Keyv{Key: k, Value: vals[k]})
		}
		c1.LevelAttr = out
	}
	return t
}

// All returns all rows in file order.
func (t *TrainingGeneralCampTable) All() []*TrainingGeneralCampRow {
	if t == nil {
		return nil
	}
	return t.rows
}

// Get returns the config of a training level, or nil (Java getOrNull).
func (t *TrainingGeneralCampTable) Get(id int32) *TrainingGeneralCampRow {
	if t == nil {
		return nil
	}
	return t.byID[id]
}

// ---------- X训练营高级属性加成表_TrainingExpertCamp ----------

// TrainingExpertCampRow is one expert training camp level config (Java
// TrainingExpertCampCache.TrainingExpertCampCfg). Only type == 1 rows have a
// LevelAttr (nil/non-nil in Java); HasLevelAttr mirrors that null check.
type TrainingExpertCampRow struct {
	ID           int32 // 高级训练营等级
	Level        int32 // 需要角色等级
	Type         int32 // 1加成属性 2开启功能 3增加出战人数
	Num          int32 // 加成增量
	Buff         int32 // 加成详情 (BattleAttr id)
	CostThing    []Item
	LevelAttr    []Keyv
	HasLevelAttr bool
}

// TrainingExpertCampTable indexes TrainingExpertCamp.csv by id.
type TrainingExpertCampTable struct {
	rows []*TrainingExpertCampRow
	byID map[int32]*TrainingExpertCampRow
}

func newTrainingExpertCampTable(raw *Table) *TrainingExpertCampTable {
	t := &TrainingExpertCampTable{byID: map[int32]*TrainingExpertCampRow{}}
	for _, r := range raw.Rows {
		row := &TrainingExpertCampRow{
			ID:        r.Int32("id"),
			Level:     r.Int32("level"),
			Type:      r.Int32("type"),
			Num:       r.Int32("num"),
			Buff:      r.Int32("buff"),
			CostThing: r.Items("costThing"),
		}
		t.rows = append(t.rows, row)
		t.byID[row.ID] = row
	}
	// 累加：只统计 type == 1 的行，属性名来自 BattleAttr 表（id 与 BattleAttr
	// 字段编号一致，例如 205 hpRate / 206 atkRate），buff 不存在时 Java 跳过。
	for _, c1 := range t.rows {
		if c1.Type != 1 {
			continue
		}
		c1.HasLevelAttr = true
		var order []int32
		vals := map[int32]int64{}
		for _, c2 := range t.rows {
			if c2.Type != 1 || c2.ID > c1.ID || c2.Buff == 0 {
				continue
			}
			if _, seen := vals[c2.Buff]; !seen {
				order = append(order, c2.Buff)
			}
			vals[c2.Buff] += int64(c2.Num)
		}
		out := make([]Keyv, 0, len(order))
		for _, k := range order {
			out = append(out, Keyv{Key: k, Value: vals[k]})
		}
		c1.LevelAttr = out
	}
	return t
}

// All returns all rows in file order.
func (t *TrainingExpertCampTable) All() []*TrainingExpertCampRow {
	if t == nil {
		return nil
	}
	return t.rows
}

// Get returns the config of an expert training level, or nil (Java getOrNull).
func (t *TrainingExpertCampTable) Get(id int32) *TrainingExpertCampRow {
	if t == nil {
		return nil
	}
	return t.byID[id]
}
