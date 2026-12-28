package design

// ---------- YLanguageAuto_LanguageAuto ----------

// LanguageAutoRow is one language entry (Java LanguageAutoCfg). Rows are
// indexed by langId (string), not by id.
type LanguageAutoRow struct {
	ID     int32
	LangID string
	Cn     string
	En     string
}

// LanguageAutoTable indexes LanguageAuto.csv by langId.
type LanguageAutoTable struct {
	byLangID map[string]*LanguageAutoRow
}

func newLanguageAutoTable(raw *Table) *LanguageAutoTable {
	t := &LanguageAutoTable{byLangID: make(map[string]*LanguageAutoRow, len(raw.Rows))}
	for _, r := range raw.Rows {
		row := &LanguageAutoRow{
			ID:     r.Int32("id"),
			LangID: r.Str("langId"),
			Cn:     r.Str("cn"),
			En:     r.Str("en"),
		}
		t.byLangID[row.LangID] = row
	}
	return t
}

// FindInLangIdIndex ports LanguageAutoCache.findInLangIdIndex.
func (t *LanguageAutoTable) FindInLangIdIndex(langID string) *LanguageAutoRow {
	if t == nil {
		return nil
	}
	return t.byLangID[langID]
}

// GetLang ports LanguageAutoCache.getLang: "" when langId is missing, the en
// column for "en", otherwise the cn column.
func (t *LanguageAutoTable) GetLang(langType, langKey string) string {
	row := t.FindInLangIdIndex(langKey)
	if row == nil {
		return ""
	}
	if langType == "en" {
		return row.En
	}
	return row.Cn
}

// ---------- P1007七日目标_QiRiMuBiaoTask ----------

// QiRiMuBiaoTaskRow is one seven-day goal task config (Java QiRiMuBiaoTaskCfg).
type QiRiMuBiaoTaskRow struct {
	ID            int32
	Day           int32
	TaskType      string
	TaskParams    []int32
	TaskTargetNum int64
	Score         int32
	Rewards       []Item
}

// QiRiMuBiaoTaskTable keeps rows in file order.
type QiRiMuBiaoTaskTable struct {
	rows []*QiRiMuBiaoTaskRow
	byID map[int32]*QiRiMuBiaoTaskRow
}

func newQiRiMuBiaoTaskTable(raw *Table) *QiRiMuBiaoTaskTable {
	t := &QiRiMuBiaoTaskTable{byID: map[int32]*QiRiMuBiaoTaskRow{}}
	for _, r := range raw.Rows {
		row := &QiRiMuBiaoTaskRow{
			ID:            r.Int32("id"),
			Day:           r.Int32("day"),
			TaskType:      r.Str("taskType"),
			TaskParams:    r.Int32s("taskParams"),
			TaskTargetNum: int64(r.Int("taskTargetNum")),
			Score:         r.Int32("score"),
			Rewards:       r.Items("rewards"),
		}
		t.rows = append(t.rows, row)
		t.byID[row.ID] = row
	}
	return t
}

func (t *QiRiMuBiaoTaskTable) All() []*QiRiMuBiaoTaskRow {
	if t == nil {
		return nil
	}
	return t.rows
}

func (t *QiRiMuBiaoTaskTable) Get(id int32) *QiRiMuBiaoTaskRow {
	if t == nil {
		return nil
	}
	return t.byID[id]
}

// ---------- P1007七日目标阶段奖励_QiRiMuBiaoStage ----------

// QiRiMuBiaoStageRow is one seven-day goal stage reward (Java QiRiMuBiaoStageCfg).
type QiRiMuBiaoStageRow struct {
	ID        int32
	Condition int32
	Reward    Item
}

// QiRiMuBiaoStageTable indexes rows by id.
type QiRiMuBiaoStageTable struct {
	byID map[int32]*QiRiMuBiaoStageRow
}

func newQiRiMuBiaoStageTable(raw *Table) *QiRiMuBiaoStageTable {
	t := &QiRiMuBiaoStageTable{byID: map[int32]*QiRiMuBiaoStageRow{}}
	for _, r := range raw.Rows {
		items := r.Items("reward")
		var reward Item
		if len(items) > 0 {
			reward = items[0]
		}
		row := &QiRiMuBiaoStageRow{
			ID:        r.Int32("id"),
			Condition: r.Int32("condition"),
			Reward:    reward,
		}
		t.byID[row.ID] = row
	}
	return t
}

func (t *QiRiMuBiaoStageTable) Get(id int32) *QiRiMuBiaoStageRow {
	if t == nil {
		return nil
	}
	return t.byID[id]
}

// ---------- H活动-排行榜奖励配置表_ActiveRankRewards ----------

// ActiveRankRewardsRow is one active rank reward band (Java ActiveRankRewardsCfg).
type ActiveRankRewardsRow struct {
	ID       int32
	ActiveID int32
	RankUp   int32
	RankDown int32
	Rewards  []Item
}

// ActiveRankRewardsTable keeps rows in file order grouped by activeId.
type ActiveRankRewardsTable struct {
	rows     []*ActiveRankRewardsRow
	byID     map[int32]*ActiveRankRewardsRow
	byActive map[int32][]*ActiveRankRewardsRow
}

func newActiveRankRewardsTable(raw *Table) *ActiveRankRewardsTable {
	t := &ActiveRankRewardsTable{byID: map[int32]*ActiveRankRewardsRow{}, byActive: map[int32][]*ActiveRankRewardsRow{}}
	for _, r := range raw.Rows {
		row := &ActiveRankRewardsRow{
			ID:       r.Int32("id"),
			ActiveID: r.Int32("activeId"),
			RankUp:   r.Int32("rankUp"),
			RankDown: r.Int32("rankDown"),
			Rewards:  r.Items("rewards"),
		}
		t.rows = append(t.rows, row)
		t.byID[row.ID] = row
		t.byActive[row.ActiveID] = append(t.byActive[row.ActiveID], row)
	}
	return t
}

func (t *ActiveRankRewardsTable) All() []*ActiveRankRewardsRow {
	if t == nil {
		return nil
	}
	return t.rows
}

// FindInActiveIdCollector ports ActiveRankRewardsCache.findInActiveIdCollector.
func (t *ActiveRankRewardsTable) FindInActiveIdCollector(activeID int32) []*ActiveRankRewardsRow {
	if t == nil {
		return nil
	}
	return t.byActive[activeID]
}

// GetRankReward ports ActiveRankRewardsCache.getRankReward: the first band
// with rankUp <= rank && (rankDown == 0 || rank <= rankDown), otherwise the
// last band. ok is false when the activeId has no config rows.
func (t *ActiveRankRewardsTable) GetRankReward(promotionTypeID, rank int32) (*ActiveRankRewardsRow, bool) {
	cfgs := t.FindInActiveIdCollector(promotionTypeID)
	if len(cfgs) == 0 {
		return nil, false
	}
	for _, cfg := range cfgs {
		if cfg.RankUp <= rank && (cfg.RankDown == 0 || rank <= cfg.RankDown) {
			return cfg, true
		}
	}
	return cfgs[len(cfgs)-1], true
}

// ---------- H活动-奖励配置表_ActivityRewards ----------

// ActivityRewardsRow is one activity goal task config (Java ActivityRewardsCfg).
type ActivityRewardsRow struct {
	ID            int32
	TemplateID    int32
	Index         int32
	TaskType      string
	TaskParams    []int32
	TaskTargetNum int64
	SelectRewards []Item
	Rewards       []Item
	Desc          string
}

// ActivityRewardsTable keeps rows in file order grouped by templateId.
type ActivityRewardsTable struct {
	rows       []*ActivityRewardsRow
	byID       map[int32]*ActivityRewardsRow
	byTemplate map[int32][]*ActivityRewardsRow
}

func newActivityRewardsTable(raw *Table) *ActivityRewardsTable {
	t := &ActivityRewardsTable{byID: map[int32]*ActivityRewardsRow{}, byTemplate: map[int32][]*ActivityRewardsRow{}}
	for _, r := range raw.Rows {
		row := &ActivityRewardsRow{
			ID:            r.Int32("id"),
			TemplateID:    r.Int32("templateId"),
			Index:         r.Int32("index"),
			TaskType:      r.Str("taskType"),
			TaskParams:    r.Int32s("taskParams"),
			TaskTargetNum: int64(r.Int("taskTargetNum")),
			SelectRewards: r.Items("selectRewards"),
			Rewards:       r.Items("rewards"),
			Desc:          r.Str("desc"),
		}
		t.rows = append(t.rows, row)
		t.byID[row.ID] = row
		t.byTemplate[row.TemplateID] = append(t.byTemplate[row.TemplateID], row)
	}
	return t
}

func (t *ActivityRewardsTable) All() []*ActivityRewardsRow {
	if t == nil {
		return nil
	}
	return t.rows
}

func (t *ActivityRewardsTable) Get(id int32) *ActivityRewardsRow {
	if t == nil {
		return nil
	}
	return t.byID[id]
}

// FindInTemplateIdCollector ports ActivityRewardsCache.findInTemplateIdCollector.
func (t *ActivityRewardsTable) FindInTemplateIdCollector(templateID int32) []*ActivityRewardsRow {
	if t == nil {
		return nil
	}
	return t.byTemplate[templateID]
}

// GetInTemplateIdCollector ports ActivityRewardsCache.getInTemplateIdCollector
// (callers translate the nil result to DesignNotFound like Java's getOrThrow).
func (t *ActivityRewardsTable) GetInTemplateIdCollector(templateID int32) []*ActivityRewardsRow {
	return t.FindInTemplateIdCollector(templateID)
}

// ---------- P1011每日充值_MeiRiChongZhi ----------

// MeiRiChongZhiRow is one daily recharge reward config (Java MeiRiChongZhiCfg).
type MeiRiChongZhiRow struct {
	ID            int32
	ActivityID    int32
	RewardID      int32
	TargetNum     int64
	SelectRewards []Item
	Rewards       []Item
	Desc          string
}

// MeiRiChongZhiTable keeps rows in file order grouped by activityId and
// indexed by (activityId, rewardId).
type MeiRiChongZhiTable struct {
	rows       []*MeiRiChongZhiRow
	byID       map[int32]*MeiRiChongZhiRow
	byActivity map[int32][]*MeiRiChongZhiRow
	byKey      map[[2]int32]*MeiRiChongZhiRow
}

func newMeiRiChongZhiTable(raw *Table) *MeiRiChongZhiTable {
	t := &MeiRiChongZhiTable{
		byID:       map[int32]*MeiRiChongZhiRow{},
		byActivity: map[int32][]*MeiRiChongZhiRow{},
		byKey:      map[[2]int32]*MeiRiChongZhiRow{},
	}
	for _, r := range raw.Rows {
		row := &MeiRiChongZhiRow{
			ID:            r.Int32("id"),
			ActivityID:    r.Int32("activityId"),
			RewardID:      r.Int32("rewardId"),
			TargetNum:     int64(r.Int("targetNum")),
			SelectRewards: r.Items("selectRewards"),
			Rewards:       r.Items("rewards"),
			Desc:          r.Str("desc"),
		}
		t.rows = append(t.rows, row)
		t.byID[row.ID] = row
		t.byActivity[row.ActivityID] = append(t.byActivity[row.ActivityID], row)
		t.byKey[[2]int32{row.ActivityID, row.RewardID}] = row
	}
	return t
}

func (t *MeiRiChongZhiTable) All() []*MeiRiChongZhiRow {
	if t == nil {
		return nil
	}
	return t.rows
}

// FindInActivityIdCollector ports MeiRiChongZhiCache.findInActivityIdCollector.
func (t *MeiRiChongZhiTable) FindInActivityIdCollector(activityID int32) []*MeiRiChongZhiRow {
	if t == nil {
		return nil
	}
	return t.byActivity[activityID]
}

// GetInActivityIdRewardIdIndex ports MeiRiChongZhiCache.getInActivityIdRewardIdIndex.
func (t *MeiRiChongZhiTable) GetInActivityIdRewardIdIndex(activityID, rewardID int32) *MeiRiChongZhiRow {
	if t == nil {
		return nil
	}
	return t.byKey[[2]int32{activityID, rewardID}]
}

// FindInActivityIdRewardIdIndex ports MeiRiChongZhiCache.findInActivityIdRewardIdIndex.
func (t *MeiRiChongZhiTable) FindInActivityIdRewardIdIndex(activityID, rewardID int32) *MeiRiChongZhiRow {
	return t.GetInActivityIdRewardIdIndex(activityID, rewardID)
}
