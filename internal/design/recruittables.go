package design

// ---------- Y英雄抽取表_HeroPrizedraw ----------

// HeroPrizedrawRow is one hero-prizedraw quality config (Java
// HeroPrizedrawAbstractCache.HeroPrizedrawCfg, id() returns quality).
type HeroPrizedrawRow struct {
	Quality    int32
	Weight     int32
	Fragment   []int32
	Points     int64
	GottaNum   int32
	UpStageNum int32
}

// HeroPrizedrawTable holds HeroPrizedraw.csv rows in file order and indexes
// them by quality.
type HeroPrizedrawTable struct {
	rows      []*HeroPrizedrawRow
	byQuality map[int32]*HeroPrizedrawRow
}

func newHeroPrizedrawTable(raw *Table) *HeroPrizedrawTable {
	t := &HeroPrizedrawTable{byQuality: map[int32]*HeroPrizedrawRow{}}
	for _, r := range raw.Rows {
		row := &HeroPrizedrawRow{
			Quality:    r.Int32("quality"),
			Weight:     r.Int32("weight"),
			Fragment:   r.Int32s("fragment"),
			Points:     r.Int("points"),
			GottaNum:   r.Int32("gottaNum"),
			UpStageNum: r.Int32("upStageNum"),
		}
		t.rows = append(t.rows, row)
		t.byQuality[row.Quality] = row
	}
	return t
}

// All returns all configs in file order.
func (t *HeroPrizedrawTable) All() []*HeroPrizedrawRow {
	if t == nil {
		return nil
	}
	return t.rows
}

// GetInQualityIndex returns the config of a quality; ok=false mirrors Java
// DesignNotFound (getOrThrow).
func (t *HeroPrizedrawTable) GetInQualityIndex(quality int32) (*HeroPrizedrawRow, bool) {
	if t == nil {
		return nil, false
	}
	row := t.byQuality[quality]
	if row == nil {
		return nil, false
	}
	return row, true
}

// FindInQualityIndex returns the config of a quality or nil (getOrNull).
func (t *HeroPrizedrawTable) FindInQualityIndex(quality int32) *HeroPrizedrawRow {
	row, _ := t.GetInQualityIndex(quality)
	return row
}

// ---------- C抽奖概率表_DrawRate ----------

// DrawRateRow is one draw-rate config (Java DrawRateAbstractCache.DrawRateCfg
// + DrawRateCache.DrawRateConfig IDrop: dropId=drawId, dropRate=weight).
type DrawRateRow struct {
	ID           int32
	DrawType     int32
	Group        int32
	DrawID       int32
	Num          int32
	Weight       int32
	DrawMayme    int32
	DrawMust     int32
	OpenDay      int32
	MarqueeID    int32
	NeedShow     int32
	Precondition int32
	DrawNumMin   int32
	DrawNumMax   int32
}

// DrawRateTable holds DrawRate.csv rows in file order and indexes them by
// drawType collector (#collector drawType).
type DrawRateTable struct {
	rows       []*DrawRateRow
	byDrawType map[int32][]*DrawRateRow
	byID       map[int32]*DrawRateRow
}

func newDrawRateTable(raw *Table) *DrawRateTable {
	t := &DrawRateTable{
		byDrawType: map[int32][]*DrawRateRow{},
		byID:       map[int32]*DrawRateRow{},
	}
	for _, r := range raw.Rows {
		row := &DrawRateRow{
			ID:           r.Int32("id"),
			DrawType:     r.Int32("drawType"),
			Group:        r.Int32("group"),
			DrawID:       r.Int32("drawId"),
			Num:          r.Int32("num"),
			Weight:       r.Int32("weight"),
			DrawMayme:    r.Int32("drawMayme"),
			DrawMust:     r.Int32("drawMust"),
			OpenDay:      r.Int32("openDay"),
			MarqueeID:    r.Int32("marqueeId"),
			NeedShow:     r.Int32("needShow"),
			Precondition: r.Int32("precondition"),
			DrawNumMin:   r.Int32("drawNumMin"),
			DrawNumMax:   r.Int32("drawNumMax"),
		}
		t.rows = append(t.rows, row)
		t.byDrawType[row.DrawType] = append(t.byDrawType[row.DrawType], row)
		t.byID[row.ID] = row
	}
	return t
}

// All returns all configs in file order.
func (t *DrawRateTable) All() []*DrawRateRow {
	if t == nil {
		return nil
	}
	return t.rows
}

// GetInDrawTypeCollector returns the configs of a drawType in file order;
// ok=false mirrors Java DesignNotFound.
func (t *DrawRateTable) GetInDrawTypeCollector(drawType int32) ([]*DrawRateRow, bool) {
	if t == nil {
		return nil, false
	}
	rows, ok := t.byDrawType[drawType]
	return rows, ok
}

// FindInDrawTypeCollector returns the configs of a drawType or nil.
func (t *DrawRateTable) FindInDrawTypeCollector(drawType int32) []*DrawRateRow {
	if t == nil {
		return nil
	}
	return t.byDrawType[drawType]
}

// ---------- Y英雄特殊招募表_HeroRecruitSpecial ----------

// HeroRecruitSpecialRow is one hand-refresh special hero pool config (Java
// HeroRecruitSpecialAbstractCache.HeroRecruitSpecialCfg).
type HeroRecruitSpecialRow struct {
	ID       int32
	HeroPool []Keyv
}

// HeroRecruitSpecialTable indexes HeroRecruitSpecial.csv by id.
type HeroRecruitSpecialTable struct {
	rows []*HeroRecruitSpecialRow
	byID map[int32]*HeroRecruitSpecialRow
}

func newHeroRecruitSpecialTable(raw *Table) *HeroRecruitSpecialTable {
	t := &HeroRecruitSpecialTable{byID: map[int32]*HeroRecruitSpecialRow{}}
	for _, r := range raw.Rows {
		row := &HeroRecruitSpecialRow{
			ID:       r.Int32("id"),
			HeroPool: r.Keyvs("heroPool"),
		}
		t.rows = append(t.rows, row)
		t.byID[row.ID] = row
	}
	return t
}

// All returns all configs in file order.
func (t *HeroRecruitSpecialTable) All() []*HeroRecruitSpecialRow {
	if t == nil {
		return nil
	}
	return t.rows
}

// GetInIDIndex returns the config of an id; ok=false mirrors Java
// DesignNotFound (getOrThrow).
func (t *HeroRecruitSpecialTable) GetInIDIndex(id int32) (*HeroRecruitSpecialRow, bool) {
	if t == nil {
		return nil, false
	}
	row := t.byID[id]
	if row == nil {
		return nil, false
	}
	return row, true
}

// FindInIDIndex returns the config of an id or nil (getOrNull).
func (t *HeroRecruitSpecialTable) FindInIDIndex(id int32) *HeroRecruitSpecialRow {
	row, _ := t.GetInIDIndex(id)
	return row
}
