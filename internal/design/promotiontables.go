package design

// ---------- H活动-类型配置表_ActiveTemplate ----------

// ActiveTemplateRow is one promotion activity template config (Java ActiveTemplateCfg).
type ActiveTemplateRow struct {
	ID           int32
	LogicType    int32
	Name         string
	CrossType    int32
	Status       int32
	StartTime    string
	EndTime      string
	OpType       int32
	OpenParams   []int32
	OpenDuration int32
	OpenPeriod   []int32
	OpenDay      int32
	Content2     string
	ChannelID    string
	MinLevel     int32
	Hide         int32
}

// ActiveTemplateTable indexes ActiveTemplate.csv by id and keeps file order.
type ActiveTemplateTable struct {
	rows []*ActiveTemplateRow
	byID map[int32]*ActiveTemplateRow
}

func newActiveTemplateTable(raw *Table) *ActiveTemplateTable {
	t := &ActiveTemplateTable{byID: map[int32]*ActiveTemplateRow{}}
	for _, r := range raw.Rows {
		row := &ActiveTemplateRow{
			ID:           r.Int32("id"),
			LogicType:    r.Int32("logicType"),
			Name:         r.Str("name"),
			CrossType:    r.Int32("crossType"),
			Status:       r.Int32("status"),
			StartTime:    r.Str("startTime"),
			EndTime:      r.Str("endTime"),
			OpType:       r.Int32("opType"),
			OpenParams:   r.Int32s("openParams"),
			OpenDuration: r.Int32("openDuration"),
			OpenPeriod:   r.Int32s("openPeriod"),
			OpenDay:      r.Int32("openDay"),
			Content2:     r.Str("content2"),
			ChannelID:    r.Str("channelId"),
			MinLevel:     r.Int32("minLevel"),
			Hide:         r.Int32("hide"),
		}
		t.rows = append(t.rows, row)
		t.byID[row.ID] = row
	}
	return t
}

func (t *ActiveTemplateTable) All() []*ActiveTemplateRow {
	if t == nil {
		return nil
	}
	return t.rows
}

func (t *ActiveTemplateTable) Get(id int32) *ActiveTemplateRow {
	if t == nil {
		return nil
	}
	return t.byID[id]
}

// ---------- P1004特权系统通天塔充值档次_TongTianTaTeQuanProduct ----------

// TongTianTaTeQuanProductRow is one tower privilege recharge tier (Java TongTianTaTeQuanProductCfg).
type TongTianTaTeQuanProductRow struct {
	ID        int32 // recharge product id
	TowerType int32
	Round     int32
	VipLevel  int32
}

// TongTianTaTeQuanProductTable indexes rows by recharge product id.
type TongTianTaTeQuanProductTable struct {
	byID map[int32]*TongTianTaTeQuanProductRow
}

func newTongTianTaTeQuanProductTable(raw *Table) *TongTianTaTeQuanProductTable {
	t := &TongTianTaTeQuanProductTable{byID: map[int32]*TongTianTaTeQuanProductRow{}}
	for _, r := range raw.Rows {
		row := &TongTianTaTeQuanProductRow{
			ID:        r.Int32("id"),
			TowerType: r.Int32("towerType"),
			Round:     r.Int32("round"),
			VipLevel:  r.Int32("vipLevel"),
		}
		t.byID[row.ID] = row
	}
	return t
}

func (t *TongTianTaTeQuanProductTable) Get(id int32) *TongTianTaTeQuanProductRow {
	if t == nil {
		return nil
	}
	return t.byID[id]
}

// ---------- P1004特权系统通天塔层数奖励_TongTianTaTeQuanReward ----------

// TongTianTaTeQuanRewardRow is one tower privilege layer reward config (Java TongTianTaTeQuanRewardCfg).
type TongTianTaTeQuanRewardRow struct {
	ID           int32
	TowerType    int32
	Round        int32
	RewardLv     int32
	Layer        int32
	NormalReward []Item
	HighReward   []Item
}

// TongTianTaTeQuanRewardTable keeps rows in file order and groups by (towerType, round).
type TongTianTaTeQuanRewardTable struct {
	rows  []*TongTianTaTeQuanRewardRow
	byKey map[[2]int32][]*TongTianTaTeQuanRewardRow
}

func newTongTianTaTeQuanRewardTable(raw *Table) *TongTianTaTeQuanRewardTable {
	t := &TongTianTaTeQuanRewardTable{byKey: map[[2]int32][]*TongTianTaTeQuanRewardRow{}}
	for _, r := range raw.Rows {
		row := &TongTianTaTeQuanRewardRow{
			ID:           r.Int32("id"),
			TowerType:    r.Int32("towerType"),
			Round:        r.Int32("round"),
			RewardLv:     r.Int32("rewardLv"),
			Layer:        r.Int32("layer"),
			NormalReward: r.Items("normalReward"),
			HighReward:   r.Items("highReward"),
		}
		t.rows = append(t.rows, row)
		key := [2]int32{row.TowerType, row.Round}
		t.byKey[key] = append(t.byKey[key], row)
	}
	return t
}

func (t *TongTianTaTeQuanRewardTable) All() []*TongTianTaTeQuanRewardRow {
	if t == nil {
		return nil
	}
	return t.rows
}

// FindInTowerTypeRoundCollector mirrors
// TongTianTaTeQuanRewardCache.findInTowerTypeRoundCollector (file order).
func (t *TongTianTaTeQuanRewardTable) FindInTowerTypeRoundCollector(towerType, round int32) []*TongTianTaTeQuanRewardRow {
	if t == nil {
		return nil
	}
	return t.byKey[[2]int32{towerType, round}]
}

// ---------- P1006成长基金_ChengZhangJiJin ----------

// ChengZhangJiJinRow is one growth fund reward config (Java ChengZhangJiJinCfg).
type ChengZhangJiJinRow struct {
	ID       int32
	Round    int32
	RewardID int32
	Level    int32
	Reward   []Item
}

// ChengZhangJiJinTable indexes rows by (round, rewardId) and keeps round collectors in file order.
type ChengZhangJiJinTable struct {
	rows          []*ChengZhangJiJinRow
	byRound       map[int32][]*ChengZhangJiJinRow
	byRoundReward map[[2]int32]*ChengZhangJiJinRow
}

func newChengZhangJiJinTable(raw *Table) *ChengZhangJiJinTable {
	t := &ChengZhangJiJinTable{
		byRound:       map[int32][]*ChengZhangJiJinRow{},
		byRoundReward: map[[2]int32]*ChengZhangJiJinRow{},
	}
	for _, r := range raw.Rows {
		row := &ChengZhangJiJinRow{
			ID:       r.Int32("id"),
			Round:    r.Int32("round"),
			RewardID: r.Int32("rewardId"),
			Level:    r.Int32("level"),
			Reward:   r.Items("reward"),
		}
		t.rows = append(t.rows, row)
		t.byRound[row.Round] = append(t.byRound[row.Round], row)
		t.byRoundReward[[2]int32{row.Round, row.RewardID}] = row
	}
	return t
}

func (t *ChengZhangJiJinTable) All() []*ChengZhangJiJinRow {
	if t == nil {
		return nil
	}
	return t.rows
}

func (t *ChengZhangJiJinTable) GetInRoundCollector(round int32) []*ChengZhangJiJinRow {
	if t == nil {
		return nil
	}
	return t.byRound[round]
}

func (t *ChengZhangJiJinTable) GetInRoundRewardIdIndex(round, rewardID int32) *ChengZhangJiJinRow {
	if t == nil {
		return nil
	}
	return t.byRoundReward[[2]int32{round, rewardID}]
}

// ---------- P1009直购礼包_ZhiGouLiBao ----------

// ZhiGouLiBaoRow is one direct-purchase gift config (Java ZhiGouLiBaoCfg).
type ZhiGouLiBaoRow struct {
	ID              int32
	ActivityID      int32
	ChargeProductID int32
	DiffReward      []Item
	LimitType       int32
	LimitNum        int32
}

// ZhiGouLiBaoTable indexes rows by id and preserves activityId collectors in file order.
type ZhiGouLiBaoTable struct {
	rows       []*ZhiGouLiBaoRow
	byID       map[int32]*ZhiGouLiBaoRow
	byActivity map[int32][]*ZhiGouLiBaoRow
}

func newZhiGouLiBaoTable(raw *Table) *ZhiGouLiBaoTable {
	t := &ZhiGouLiBaoTable{
		byID:       map[int32]*ZhiGouLiBaoRow{},
		byActivity: map[int32][]*ZhiGouLiBaoRow{},
	}
	for _, r := range raw.Rows {
		row := &ZhiGouLiBaoRow{
			ID:              r.Int32("id"),
			ActivityID:      r.Int32("activityId"),
			ChargeProductID: r.Int32("chargeProductId"),
			DiffReward:      r.Items("diffReward"),
			LimitType:       r.Int32("limitType"),
			LimitNum:        r.Int32("limitNum"),
		}
		t.rows = append(t.rows, row)
		t.byID[row.ID] = row
		t.byActivity[row.ActivityID] = append(t.byActivity[row.ActivityID], row)
	}
	return t
}

func (t *ZhiGouLiBaoTable) All() []*ZhiGouLiBaoRow {
	if t == nil {
		return nil
	}
	return t.rows
}

func (t *ZhiGouLiBaoTable) Get(id int32) *ZhiGouLiBaoRow {
	if t == nil {
		return nil
	}
	return t.byID[id]
}

func (t *ZhiGouLiBaoTable) FindInActivityIdCollector(activityID int32) []*ZhiGouLiBaoRow {
	if t == nil {
		return nil
	}
	return t.byActivity[activityID]
}

// ---------- P1001经验类战令奖励_ZhanLingExp ----------

// ZhanLingExpRow is one battle-pass exp reward level config (Java ZhanLingExpCfg).
type ZhanLingExpRow struct {
	ID            int32
	ActivityID    int32
	Level         int32
	NeedExp       int64
	FreeReward    []Item
	PremiumReward []Item
	BuyLevelCost  []Item // single cost column
}

// ZhanLingExpTable indexes rows by (activityId, level) and keeps activity collectors in file order.
type ZhanLingExpTable struct {
	rows         []*ZhanLingExpRow
	byActivity   map[int32][]*ZhanLingExpRow
	byActivityLv map[[2]int32]*ZhanLingExpRow
}

func newZhanLingExpTable(raw *Table) *ZhanLingExpTable {
	t := &ZhanLingExpTable{
		byActivity:   map[int32][]*ZhanLingExpRow{},
		byActivityLv: map[[2]int32]*ZhanLingExpRow{},
	}
	for _, r := range raw.Rows {
		row := &ZhanLingExpRow{
			ID:            r.Int32("id"),
			ActivityID:    r.Int32("activityId"),
			Level:         r.Int32("level"),
			NeedExp:       int64(r.Int("needExp")),
			FreeReward:    r.Items("freeReward"),
			PremiumReward: r.Items("premiumReward"),
			BuyLevelCost:  r.Items("buyLevelCost"),
		}
		t.rows = append(t.rows, row)
		t.byActivity[row.ActivityID] = append(t.byActivity[row.ActivityID], row)
		t.byActivityLv[[2]int32{row.ActivityID, row.Level}] = row
	}
	return t
}

func (t *ZhanLingExpTable) All() []*ZhanLingExpRow {
	if t == nil {
		return nil
	}
	return t.rows
}

func (t *ZhanLingExpTable) GetInActivityIdCollector(activityID int32) []*ZhanLingExpRow {
	if t == nil {
		return nil
	}
	return t.byActivity[activityID]
}

func (t *ZhanLingExpTable) FindInActivityIdLevelIndex(activityID, level int32) *ZhanLingExpRow {
	if t == nil {
		return nil
	}
	return t.byActivityLv[[2]int32{activityID, level}]
}

// ---------- P1002目标类战令奖励_ZhanLingGoal ----------

// ZhanLingGoalRow is one battle-pass goal task config (Java ZhanLingGoalCfg).
type ZhanLingGoalRow struct {
	ID            int32
	ActivityID    int32
	SortIndex     int32
	TaskType      string
	TaskParams    []int32
	TaskTargetNum int64
	FreeReward    []Item
	PremiumReward []Item
}

// ZhanLingGoalTable indexes rows by id and preserves activityId collectors in file order.
type ZhanLingGoalTable struct {
	rows       []*ZhanLingGoalRow
	byID       map[int32]*ZhanLingGoalRow
	byActivity map[int32][]*ZhanLingGoalRow
}

func newZhanLingGoalTable(raw *Table) *ZhanLingGoalTable {
	t := &ZhanLingGoalTable{
		byID:       map[int32]*ZhanLingGoalRow{},
		byActivity: map[int32][]*ZhanLingGoalRow{},
	}
	for _, r := range raw.Rows {
		row := &ZhanLingGoalRow{
			ID:            r.Int32("id"),
			ActivityID:    r.Int32("activityId"),
			SortIndex:     r.Int32("sortIndex"),
			TaskType:      r.Str("taskType"),
			TaskParams:    r.Int32s("taskParams"),
			TaskTargetNum: int64(r.Int("taskTargetNum")),
			FreeReward:    r.Items("freeReward"),
			PremiumReward: r.Items("premiumReward"),
		}
		t.rows = append(t.rows, row)
		t.byID[row.ID] = row
		t.byActivity[row.ActivityID] = append(t.byActivity[row.ActivityID], row)
	}
	return t
}

func (t *ZhanLingGoalTable) All() []*ZhanLingGoalRow {
	if t == nil {
		return nil
	}
	return t.rows
}

func (t *ZhanLingGoalTable) Get(id int32) *ZhanLingGoalRow {
	if t == nil {
		return nil
	}
	return t.byID[id]
}

func (t *ZhanLingGoalTable) GetInActivityIdCollector(activityID int32) []*ZhanLingGoalRow {
	if t == nil {
		return nil
	}
	return t.byActivity[activityID]
}
