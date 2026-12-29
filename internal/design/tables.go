package design

import (
	"fmt"
	"log/slog"
	"strconv"
	"strings"
)

// Tables holds the design tables used by the Go game server. Table file names
// follow the Java deployment (deploy/config/server-csv/<prefix>_<Name>.csv).
type Tables struct {
	CSVPath string

	NameRandom              *NameRandom
	BattleConst             *BattleConstTable
	BattleType              *BattleTypeTable
	GoldenPigStage          *GoldenPigStageTable
	FunctionOpen            *FunctionOpenTable
	HomeProducePool         *HomeProducePoolTable
	HomeStoreHouse          *HomeStoreHouseTable
	Guide                   *GuideTable
	MainlineTask            *MainlineTaskTable
	MainlineScene           *MainlineSceneTable
	HeroType                *HeroTypeTable
	Item                    *ItemTable
	HeroLevel               *HeroLevelTable
	SkillLevel              *SkillLevelTable
	HeroAwaken              *HeroAwakenTable
	NpcBuilding             *NpcBuildingTable
	SceneFog                *SceneFogTable
	SceneTeleport           *SceneTeleportTable
	SceneNpc                *SceneNpcTable
	Harvest                 *HarvestTable
	MainlineTreasureBox     *MainlineTreasureBoxTable
	ItemRandomPack          *ItemRandomPackTable
	Monster                 *MonsterTable
	OfflineBenefits         *OfflineBenefitsTable
	ExpLimit                *ExpLimitTable
	SceneZone               *SceneZoneTable
	PlayerLevel             *PlayerLevelTable
	Equip                   *EquipTable
	EquipRate               *EquipRateTable
	EquipattrStash          *EquipattrStashTable
	EquipSuitAttr           *EquipSuitAttrTable
	QuickBuying             *QuickBuyingTable
	GiftGroup               *GiftGroupTable
	GiftCode                *GiftCodeTable
	LanguageTips            *LanguageTipsTable
	XianShiLiBao            *XianShiLiBaoTable
	LoginGift               *LoginGiftTable
	SignGift                *SignGiftTable
	Vip                     *VipTable
	Mail                    *MailTable
	DailyWeeklyTask         *DailyWeeklyTaskTable
	DailyWeeklyGiftBox      *DailyWeeklyGiftBoxTable
	AchievementTask         *AchievementTaskTable
	AchievementPoints       *AchievementPointsTable
	ShopType                *ShopTypeTable
	ExchangeShop            *ExchangeShopTable
	PrivilegeNormal         *PrivilegeNormalTable
	RechargeProduct         *RechargeProductTable
	FirstRecharge           *FirstRechargeTable
	DayRecharge             *DayRechargeTable
	HeroPrizedraw           *HeroPrizedrawTable
	DrawRate                *DrawRateTable
	HeroRecruitSpecial      *HeroRecruitSpecialTable
	TreasureHouse           *TreasureHouseTable
	RankReward              *RankRewardTable
	Fairyland               *FairylandTable
	FairylandMonster        *FairylandMonsterTable
	VillageRank             *VillageRankTable
	DungeonBook             *DungeonBookTable
	Dungeon                 *DungeonTable
	DungeonMonster          *DungeonMonsterTable
	Purgatory               *PurgatoryTable
	PurgatoryAttr           *PurgatoryAttrTable
	PurgatoryMonster        *PurgatoryMonsterTable
	PurgatoryRefine         *PurgatoryRefineTable
	PurgatoryRank           *PurgatoryRankTable
	Tower                   *TowerTable
	ActiveTemplate          *ActiveTemplateTable
	TongTianTaTeQuanProduct *TongTianTaTeQuanProductTable
	TongTianTaTeQuanReward  *TongTianTaTeQuanRewardTable
	ChengZhangJiJin         *ChengZhangJiJinTable
	ZhiGouLiBao             *ZhiGouLiBaoTable
	ZhanLingExp             *ZhanLingExpTable
	ZhanLingGoal            *ZhanLingGoalTable
	LanguageAuto            *LanguageAutoTable
	QiRiMuBiaoTask          *QiRiMuBiaoTaskTable
	QiRiMuBiaoStage         *QiRiMuBiaoStageTable
	ActiveRankRewards       *ActiveRankRewardsTable
	ActivityRewards         *ActivityRewardsTable
	MeiRiChongZhi           *MeiRiChongZhiTable
	PrivilegeBoost          *PrivilegeBoostTable
	PrivilegeBoostType      *PrivilegeBoostTypeTable
	TrainingGeneralCamp     *TrainingGeneralCampTable
	TrainingExpertCamp      *TrainingExpertCampTable
	HandbookCatalog         *HandbookCatalogTable
	HandbookIdentity        *HandbookIdentityTable
	HandbookLevel           *HandbookLevelTable
	HandbookSuit            *HandbookSuitTable
	HandbookProcessor       *HandbookProcessorTable
	EvilCatalog             *EvilCatalogTable
	EvilType                *EvilTypeTable
	EvilSuit                *EvilSuitTable
	EvilSoul                *EvilSoulTable
	ArenaRobot              *ArenaRobotTable
	ArenaDailyReward        *ArenaRewardTable
	ArenaSeasonReward       *ArenaRewardTable
	Maps                    *MapCache
}

// LoadTables loads all tables needed by the game server from csvPath.
// NameRandom failure is non-fatal (builtin fallback names are used); every
// other table must load successfully.
func LoadTables(csvPath string) (*Tables, error) {
	if csvPath == "" {
		return nil, fmt.Errorf("csv path is empty")
	}
	t := &Tables{CSVPath: csvPath}
	if nr, err := LoadNameRandom(csvPath); err != nil {
		slog.Warn("load NameRandom csv failed, using builtin fallback names", "csvPath", csvPath, "err", err)
	} else {
		t.NameRandom = nr
	}
	loaders := []struct {
		name string
		fn   func(*Tables, *Table)
	}{
		{"BattleConst", func(t *Tables, raw *Table) { t.BattleConst = newBattleConstTable(raw) }},
		{"BattleType", func(t *Tables, raw *Table) { t.BattleType = newBattleTypeTable(raw) }},
		{"GoldenPigStage", func(t *Tables, raw *Table) { t.GoldenPigStage = newGoldenPigStageTable(raw) }},
		{"FunctionOpen", func(t *Tables, raw *Table) { t.FunctionOpen = newFunctionOpenTable(raw) }},
		{"HomeProducePool", func(t *Tables, raw *Table) { t.HomeProducePool = newHomeProducePoolTable(raw) }},
		{"HomeStoreHouse", func(t *Tables, raw *Table) { t.HomeStoreHouse = newHomeStoreHouseTable(raw) }},
		{"Guide", func(t *Tables, raw *Table) { t.Guide = newGuideTable(raw) }},
		{"MainlineTask", func(t *Tables, raw *Table) { t.MainlineTask = newMainlineTaskTable(raw) }},
		{"MainlineScene", func(t *Tables, raw *Table) { t.MainlineScene = newMainlineSceneTable(raw) }},
		{"HeroType", func(t *Tables, raw *Table) { t.HeroType = newHeroTypeTable(raw) }},
		{"Item", func(t *Tables, raw *Table) { t.Item = newItemTable(raw) }},
		{"HeroLevel", func(t *Tables, raw *Table) { t.HeroLevel = newHeroLevelTable(raw) }},
		{"SkillLevel", func(t *Tables, raw *Table) { t.SkillLevel = newSkillLevelTable(raw) }},
		{"HeroAwaken", func(t *Tables, raw *Table) { t.HeroAwaken = newHeroAwakenTable(raw) }},
		{"NpcBuilding", func(t *Tables, raw *Table) { t.NpcBuilding = newNpcBuildingTable(raw) }},
		{"SceneFog", func(t *Tables, raw *Table) { t.SceneFog = newSceneFogTable(raw) }},
		{"SceneTeleport", func(t *Tables, raw *Table) { t.SceneTeleport = newSceneTeleportTable(raw) }},
		{"SceneNpc", func(t *Tables, raw *Table) { t.SceneNpc = newSceneNpcTable(raw) }},
		{"Harvest", func(t *Tables, raw *Table) { t.Harvest = newHarvestTable(raw) }},
		{"MainlineTreasureBox", func(t *Tables, raw *Table) { t.MainlineTreasureBox = newMainlineTreasureBoxTable(raw) }},
		{"ItemRandomPack", func(t *Tables, raw *Table) { t.ItemRandomPack = newItemRandomPackTable(raw) }},
		{"Monster", func(t *Tables, raw *Table) { t.Monster = newMonsterTable(raw) }},
		{"OfflineBenefits", func(t *Tables, raw *Table) { t.OfflineBenefits = newOfflineBenefitsTable(raw) }},
		{"ExpLimit", func(t *Tables, raw *Table) { t.ExpLimit = newExpLimitTable(raw) }},
		{"SceneZone", func(t *Tables, raw *Table) { t.SceneZone = newSceneZoneTable(raw) }},
		{"PlayerLevel", func(t *Tables, raw *Table) { t.PlayerLevel = newPlayerLevelTable(raw) }},
		{"Equip", func(t *Tables, raw *Table) { t.Equip = newEquipTable(raw) }},
		{"EquipRate", func(t *Tables, raw *Table) { t.EquipRate = newEquipRateTable(raw) }},
		{"EquipattrStash", func(t *Tables, raw *Table) { t.EquipattrStash = newEquipattrStashTable(raw) }},
		{"EquipSuitAttr", func(t *Tables, raw *Table) { t.EquipSuitAttr = newEquipSuitAttrTable(raw) }},
		{"QuickBuying", func(t *Tables, raw *Table) { t.QuickBuying = newQuickBuyingTable(raw) }},
		{"GiftGroup", func(t *Tables, raw *Table) { t.GiftGroup = newGiftGroupTable(raw) }},
		{"GiftCode", func(t *Tables, raw *Table) { t.GiftCode = newGiftCodeTable(raw) }},
		{"LanguageTips", func(t *Tables, raw *Table) { t.LanguageTips = newLanguageTipsTable(raw) }},
		{"XianShiLiBao", func(t *Tables, raw *Table) { t.XianShiLiBao = newXianShiLiBaoTable(raw) }},
		{"LoginGift", func(t *Tables, raw *Table) { t.LoginGift = newLoginGiftTable(raw) }},
		{"SignGift", func(t *Tables, raw *Table) { t.SignGift = newSignGiftTable(raw) }},
		{"Vip", func(t *Tables, raw *Table) { t.Vip = newVipTable(raw) }},
		{"Mail", func(t *Tables, raw *Table) { t.Mail = newMailTable(raw) }},
		{"DailyWeeklyTask", func(t *Tables, raw *Table) { t.DailyWeeklyTask = newDailyWeeklyTaskTable(raw) }},
		{"DailyWeeklyGiftBox", func(t *Tables, raw *Table) { t.DailyWeeklyGiftBox = newDailyWeeklyGiftBoxTable(raw) }},
		{"AchievementTask", func(t *Tables, raw *Table) { t.AchievementTask = newAchievementTaskTable(raw) }},
		{"AchievementPoints", func(t *Tables, raw *Table) { t.AchievementPoints = newAchievementPointsTable(raw) }},
		{"ShopType", func(t *Tables, raw *Table) { t.ShopType = newShopTypeTable(raw) }},
		{"ExchangeShop", func(t *Tables, raw *Table) { t.ExchangeShop = newExchangeShopTable(raw) }},
		{"PrivilegeNormal", func(t *Tables, raw *Table) { t.PrivilegeNormal = newPrivilegeNormalTable(raw) }},
		{"RechargeProduct", func(t *Tables, raw *Table) { t.RechargeProduct = newRechargeProductTable(raw) }},
		{"firstRecharge", func(t *Tables, raw *Table) { t.FirstRecharge = newFirstRechargeTable(raw) }},
		{"DayRecharge", func(t *Tables, raw *Table) { t.DayRecharge = newDayRechargeTable(raw) }},
		{"HeroPrizedraw", func(t *Tables, raw *Table) { t.HeroPrizedraw = newHeroPrizedrawTable(raw) }},
		{"DrawRate", func(t *Tables, raw *Table) { t.DrawRate = newDrawRateTable(raw) }},
		{"HeroRecruitSpecial", func(t *Tables, raw *Table) { t.HeroRecruitSpecial = newHeroRecruitSpecialTable(raw) }},
		{"TreasureHouse", func(t *Tables, raw *Table) { t.TreasureHouse = newTreasureHouseTable(raw) }},
		{"Purgatory", func(t *Tables, raw *Table) { t.Purgatory = newPurgatoryTable(raw) }},
		{"PurgatoryAttr", func(t *Tables, raw *Table) { t.PurgatoryAttr = newPurgatoryAttrTable(raw) }},
		{"PurgatoryMonster", func(t *Tables, raw *Table) { t.PurgatoryMonster = newPurgatoryMonsterTable(raw) }},
		{"PurgatoryRefine", func(t *Tables, raw *Table) { t.PurgatoryRefine = newPurgatoryRefineTable(raw) }},
		{"PurgatoryRank", func(t *Tables, raw *Table) { t.PurgatoryRank = newPurgatoryRankTable(raw) }},
		{"Tower", func(t *Tables, raw *Table) { t.Tower = newTowerTable(raw) }},
		{"ActiveTemplate", func(t *Tables, raw *Table) { t.ActiveTemplate = newActiveTemplateTable(raw) }},
		{"TongTianTaTeQuanProduct", func(t *Tables, raw *Table) { t.TongTianTaTeQuanProduct = newTongTianTaTeQuanProductTable(raw) }},
		{"TongTianTaTeQuanReward", func(t *Tables, raw *Table) { t.TongTianTaTeQuanReward = newTongTianTaTeQuanRewardTable(raw) }},
		{"ChengZhangJiJin", func(t *Tables, raw *Table) { t.ChengZhangJiJin = newChengZhangJiJinTable(raw) }},
		{"ZhiGouLiBao", func(t *Tables, raw *Table) { t.ZhiGouLiBao = newZhiGouLiBaoTable(raw) }},
		{"ZhanLingExp", func(t *Tables, raw *Table) { t.ZhanLingExp = newZhanLingExpTable(raw) }},
		{"ZhanLingGoal", func(t *Tables, raw *Table) { t.ZhanLingGoal = newZhanLingGoalTable(raw) }},
		{"LanguageAuto", func(t *Tables, raw *Table) { t.LanguageAuto = newLanguageAutoTable(raw) }},
		{"QiRiMuBiaoTask", func(t *Tables, raw *Table) { t.QiRiMuBiaoTask = newQiRiMuBiaoTaskTable(raw) }},
		{"QiRiMuBiaoStage", func(t *Tables, raw *Table) { t.QiRiMuBiaoStage = newQiRiMuBiaoStageTable(raw) }},
		{"ActiveRankRewards", func(t *Tables, raw *Table) { t.ActiveRankRewards = newActiveRankRewardsTable(raw) }},
		{"ActivityRewards", func(t *Tables, raw *Table) { t.ActivityRewards = newActivityRewardsTable(raw) }},
		{"MeiRiChongZhi", func(t *Tables, raw *Table) { t.MeiRiChongZhi = newMeiRiChongZhiTable(raw) }},
		{"RankReward", func(t *Tables, raw *Table) { t.RankReward = newRankRewardTable(raw) }},
		{"Fairyland", func(t *Tables, raw *Table) { t.Fairyland = newFairylandTable(raw) }},
		{"FairylandMonster", func(t *Tables, raw *Table) { t.FairylandMonster = newFairylandMonsterTable(raw) }},
		{"VillageRank", func(t *Tables, raw *Table) { t.VillageRank = newVillageRankTable(raw) }},
		{"DungeonBook", func(t *Tables, raw *Table) { t.DungeonBook = newDungeonBookTable(raw) }},
		{"Dungeon", func(t *Tables, raw *Table) { t.Dungeon = newDungeonTable(raw) }},
		{"DungeonMonster", func(t *Tables, raw *Table) { t.DungeonMonster = newDungeonMonsterTable(raw) }},
		{"PrivilegeBoost", func(t *Tables, raw *Table) { t.PrivilegeBoost = newPrivilegeBoostTable(raw) }},
		{"PrivilegeBoostType", func(t *Tables, raw *Table) { t.PrivilegeBoostType = newPrivilegeBoostTypeTable(raw) }},
		{"TrainingGeneralCamp", func(t *Tables, raw *Table) { t.TrainingGeneralCamp = newTrainingGeneralCampTable(raw) }},
		{"TrainingExpertCamp", func(t *Tables, raw *Table) { t.TrainingExpertCamp = newTrainingExpertCampTable(raw) }},
		{"HandbookCatalog", func(t *Tables, raw *Table) { t.HandbookCatalog = newHandbookCatalogTable(raw) }},
		{"HandbookIdentity", func(t *Tables, raw *Table) { t.HandbookIdentity = newHandbookIdentityTable(raw) }},
		{"HandbookLevel", func(t *Tables, raw *Table) { t.HandbookLevel = newHandbookLevelTable(raw) }},
		{"HandbookSuit", func(t *Tables, raw *Table) { t.HandbookSuit = newHandbookSuitTable(raw) }},
		{"HandbookProcessor", func(t *Tables, raw *Table) { t.HandbookProcessor = newHandbookProcessorTable(raw) }},
		{"EvilCatalog", func(t *Tables, raw *Table) { t.EvilCatalog = newEvilCatalogTable(raw) }},
		{"EvilType", func(t *Tables, raw *Table) { t.EvilType = newEvilTypeTable(raw) }},
		{"EvilSuit", func(t *Tables, raw *Table) { t.EvilSuit = newEvilSuitTable(raw) }},
		{"EvilSoul", func(t *Tables, raw *Table) { t.EvilSoul = newEvilSoulTable(raw) }},
		{"ArenaRobot", func(t *Tables, raw *Table) { t.ArenaRobot = newArenaRobotTable(raw) }},
		{"ArenaDailyReward", func(t *Tables, raw *Table) { t.ArenaDailyReward = newArenaRewardTable(raw) }},
		{"ArenaSeasonReward", func(t *Tables, raw *Table) { t.ArenaSeasonReward = newArenaRewardTable(raw) }},
	}
	for _, l := range loaders {
		path, err := FindTableFile(csvPath, l.name)
		if err != nil {
			return nil, err
		}
		raw, err := LoadTable(path)
		if err != nil {
			return nil, err
		}
		l.fn(t, raw)
	}
	return t, nil
}

// ---------- 3常量表_BattleConst ----------

// BattleConstTable is an indexed view of BattleConst.csv (columns id, keyCol,
// typeCol, valueCol). Row methods read valueCol with the right accessor
// according to the row type.
type BattleConstTable struct {
	raw   *Table
	byKey map[string]*Row
}

func newBattleConstTable(raw *Table) *BattleConstTable {
	t := &BattleConstTable{raw: raw, byKey: make(map[string]*Row, len(raw.Rows))}
	for _, r := range raw.Rows {
		if k := r.Str("keyCol"); k != "" {
			t.byKey[k] = r
		}
	}
	return t
}

// Row returns the row of a const key, or nil.
func (b *BattleConstTable) Row(key string) *Row {
	if b == nil {
		return nil
	}
	return b.byKey[key]
}

// Value returns the raw value string of a const key.
func (b *BattleConstTable) Value(key string) string {
	r := b.Row(key)
	if r == nil {
		return ""
	}
	return r.Str("valueCol")
}

// Int returns an int/long const.
func (b *BattleConstTable) Int(key string) int64 {
	r := b.Row(key)
	if r == nil {
		return 0
	}
	return r.Int("valueCol")
}

// Float returns a float const.
func (b *BattleConstTable) Float(key string) float64 {
	r := b.Row(key)
	if r == nil {
		return 0
	}
	return r.Float("valueCol")
}

// Ints returns an int[]/long[] const.
func (b *BattleConstTable) Ints(key string) []int64 {
	r := b.Row(key)
	if r == nil {
		return nil
	}
	return r.Ints("valueCol")
}

// Floats returns a float[] const ("4#1#0.5#...").
func (b *BattleConstTable) Floats(key string) []float64 {
	r := b.Row(key)
	if r == nil {
		return nil
	}
	raw := r.Str("valueCol")
	if raw == "" {
		return nil
	}
	parts := strings.Split(raw, "#")
	out := make([]float64, 0, len(parts))
	for _, p := range parts {
		f, _ := strconv.ParseFloat(strings.TrimSpace(p), 64)
		out = append(out, f)
	}
	return out
}

// Keyvs returns a keyv/keyv[]/attr[] const.
func (b *BattleConstTable) Keyvs(key string) []Keyv {
	r := b.Row(key)
	if r == nil {
		return nil
	}
	return r.Keyvs("valueCol")
}

// Items returns a reward/cost/reward[]/cost[] const.
func (b *BattleConstTable) Items(key string) []Item {
	r := b.Row(key)
	if r == nil {
		return nil
	}
	return r.Items("valueCol")
}

// ---------- G功能开启表_FunctionOpen ----------

// FunctionOpenRow is one FunctionOpen config entry.
type FunctionOpenRow struct {
	ID            int32
	OpenCondition []Keyv
	Hide          int32
}

// FunctionOpenTable holds FunctionOpen.csv rows in file order.
type FunctionOpenTable struct {
	raw  *Table
	rows []*FunctionOpenRow
}

func newFunctionOpenTable(raw *Table) *FunctionOpenTable {
	t := &FunctionOpenTable{raw: raw}
	for _, r := range raw.Rows {
		t.rows = append(t.rows, &FunctionOpenRow{
			ID:            r.Int32("id"),
			OpenCondition: r.Keyvs("openCondition"),
			Hide:          r.Int32("hide"),
		})
	}
	return t
}

// All returns all function open configs in file order.
func (f *FunctionOpenTable) All() []*FunctionOpenRow {
	if f == nil {
		return nil
	}
	return f.rows
}

// ---------- J家园产出池等级表_HomeProducePool ----------

// HomeProducePoolRow is one producer level config.
type HomeProducePoolRow struct {
	ID          int32
	BuildingID  int32
	Level       int32
	UpCost      []Item
	MaxStore    int64
	ProduceGap  int32 // seconds per production tick
	ProduceType int32 // item id produced
	Produce     int64 // amount per tick
}

// HomeProducePoolTable indexes HomeProducePool.csv by (buildingId, level).
type HomeProducePoolTable struct {
	rows  []*HomeProducePoolRow
	byKey map[int64]*HomeProducePoolRow
}

func producePoolKey(buildingID, level int32) int64 {
	return int64(buildingID)<<32 | int64(uint32(level))
}

func newHomeProducePoolTable(raw *Table) *HomeProducePoolTable {
	t := &HomeProducePoolTable{byKey: map[int64]*HomeProducePoolRow{}}
	for _, r := range raw.Rows {
		row := &HomeProducePoolRow{
			ID:          r.Int32("id"),
			BuildingID:  r.Int32("buildingId"),
			Level:       r.Int32("level"),
			UpCost:      r.Items("upCost"),
			MaxStore:    r.Int("maxStore"),
			ProduceGap:  r.Int32("produceGap"),
			ProduceType: r.Int32("produceType"),
			Produce:     r.Int("produce"),
		}
		t.rows = append(t.rows, row)
		t.byKey[producePoolKey(row.BuildingID, row.Level)] = row
	}
	return t
}

// Get returns the config of a producer at a level (mirrors Java
// HomeProducePoolCache.getInBuildingIdLevelIndex).
func (h *HomeProducePoolTable) Get(buildingID, level int32) *HomeProducePoolRow {
	if h == nil {
		return nil
	}
	return h.byKey[producePoolKey(buildingID, level)]
}

// ---------- J家园仓库容量表_HomeStoreHouse ----------

// HomeStoreHouseRow is one warehouse level capacity config.
type HomeStoreHouseRow struct {
	Level int32
	Meat  int64
	Wood  int64
	Mine  int64
}

// HomeStoreHouseTable indexes HomeStoreHouse.csv by level (id).
type HomeStoreHouseTable struct {
	byLevel map[int32]*HomeStoreHouseRow
}

func newHomeStoreHouseTable(raw *Table) *HomeStoreHouseTable {
	t := &HomeStoreHouseTable{byLevel: map[int32]*HomeStoreHouseRow{}}
	for _, r := range raw.Rows {
		row := &HomeStoreHouseRow{
			Level: r.Int32("id"),
			Meat:  r.Int("meat"),
			Wood:  r.Int("wood"),
			Mine:  r.Int("mine"),
		}
		t.byLevel[row.Level] = row
	}
	return t
}

// Get returns the capacity config for a warehouse level, or nil.
func (h *HomeStoreHouseTable) Get(level int32) *HomeStoreHouseRow {
	if h == nil {
		return nil
	}
	return h.byLevel[level]
}

// ---------- X引导配置表_Guide ----------

// GuideTable indexes Guide.csv by (group, subId).
type GuideTable struct {
	keys map[int64]bool
}

func guideKey(group, step int32) int64 {
	return int64(group)<<32 | int64(uint32(step))
}

func newGuideTable(raw *Table) *GuideTable {
	t := &GuideTable{keys: map[int64]bool{}}
	for _, r := range raw.Rows {
		t.keys[guideKey(r.Int32("group"), r.Int32("subId"))] = true
	}
	return t
}

// Has reports whether the guide exists (Java:
// guideCache.findInGroupSubIdIndex(group, subId) != null).
func (g *GuideTable) Has(group, step int32) bool {
	if g == nil {
		return false
	}
	return g.keys[guideKey(group, step)]
}

// ---------- Z主线场景任务表_MainlineTask ----------

// MainlineTaskRow is one mainline task config.
type MainlineTaskRow struct {
	ID            int32
	MainlineID    int32
	PreTask       int32
	Parallel      int32
	TaskType      string
	TaskParams    []int64
	TaskTargetNum int64
	Rewards       []Item
}

// MainlineTaskTable holds MainlineTask.csv in file order.
type MainlineTaskTable struct {
	rows []*MainlineTaskRow
	byID map[int32]*MainlineTaskRow
}

func newMainlineTaskTable(raw *Table) *MainlineTaskTable {
	t := &MainlineTaskTable{byID: map[int32]*MainlineTaskRow{}}
	for _, r := range raw.Rows {
		row := &MainlineTaskRow{
			ID:            r.Int32("id"),
			MainlineID:    r.Int32("mainlineId"),
			PreTask:       r.Int32("preTask"),
			Parallel:      r.Int32("parallel"),
			TaskType:      r.Str("taskType"),
			TaskParams:    r.Ints("taskParams"),
			TaskTargetNum: r.Int("taskTargetNum"),
			Rewards:       r.Items("rewards"),
		}
		t.rows = append(t.rows, row)
		t.byID[row.ID] = row
	}
	return t
}

// All returns all task configs in file order.
func (m *MainlineTaskTable) All() []*MainlineTaskRow {
	if m == nil {
		return nil
	}
	return m.rows
}

// Get returns a task config by id, or nil.
func (m *MainlineTaskTable) Get(id int32) *MainlineTaskRow {
	if m == nil {
		return nil
	}
	return m.byID[id]
}

// FindByPreTask returns the first config whose preTask equals taskID (Java:
// mainlineTaskCache.findInPreTaskIndex(taskId)).
func (m *MainlineTaskTable) FindByPreTask(taskID int32) *MainlineTaskRow {
	if m == nil {
		return nil
	}
	for _, r := range m.rows {
		if r.PreTask == taskID {
			return r
		}
	}
	return nil
}

// FirstTask returns the first config whose preTask is 0 (Java:
// mainlineTaskCache.getInPreTaskIndex(0)).
func (m *MainlineTaskTable) FirstTask() *MainlineTaskRow {
	if m == nil {
		return nil
	}
	for _, r := range m.rows {
		if r.PreTask == 0 {
			return r
		}
	}
	return nil
}

// ---------- Z主线场景表_MainlineScene ----------

// MainlineSceneRow is one mainline scene config.
type MainlineSceneRow struct {
	ID         int32
	Name       string
	ReviveZone int32
	SceneID    int32
	BossID     int32
	NextScene  int32
}

// MainlineSceneTable holds MainlineScene.csv in file order.
type MainlineSceneTable struct {
	rows []*MainlineSceneRow
	byID map[int32]*MainlineSceneRow
}

func newMainlineSceneTable(raw *Table) *MainlineSceneTable {
	t := &MainlineSceneTable{byID: map[int32]*MainlineSceneRow{}}
	for _, r := range raw.Rows {
		row := &MainlineSceneRow{
			ID:         r.Int32("id"),
			Name:       r.Str("name"),
			ReviveZone: r.Int32("reviveZone"),
			SceneID:    r.Int32("sceneId"),
			BossID:     r.Int32("bossId"),
			NextScene:  r.Int32("nextScene"),
		}
		t.rows = append(t.rows, row)
		t.byID[row.ID] = row
	}
	return t
}

// All returns all scene configs in file order.
func (m *MainlineSceneTable) All() []*MainlineSceneRow {
	if m == nil {
		return nil
	}
	return m.rows
}

// First returns the first scene config (Java: mainlineSceneCache.all().get(0)).
func (m *MainlineSceneTable) First() *MainlineSceneRow {
	if m == nil || len(m.rows) == 0 {
		return nil
	}
	return m.rows[0]
}

// Get returns a scene config by id, or nil.
func (m *MainlineSceneTable) Get(id int32) *MainlineSceneRow {
	if m == nil {
		return nil
	}
	return m.byID[id]
}

// ---------- Y英雄类型表_HeroType ----------

// HeroTypeRow is one hero type config (only the fields needed so far).
type HeroTypeRow struct {
	ID      int32
	Name    string
	Element int32
	Quality int32
}

// HeroTypeTable holds HeroType.csv in file order.
type HeroTypeTable struct {
	rows []*HeroTypeRow
	byID map[int32]*HeroTypeRow
}

func newHeroTypeTable(raw *Table) *HeroTypeTable {
	t := &HeroTypeTable{byID: map[int32]*HeroTypeRow{}}
	for _, r := range raw.Rows {
		row := &HeroTypeRow{
			ID:      r.Int32("id"),
			Name:    r.Str("name"),
			Element: r.Int32("element"),
			Quality: r.Int32("quality"),
		}
		t.rows = append(t.rows, row)
		t.byID[row.ID] = row
	}
	return t
}

// All returns all hero type configs in file order.
func (h *HeroTypeTable) All() []*HeroTypeRow {
	if h == nil {
		return nil
	}
	return h.rows
}

// Get returns a hero type by identity, or nil.
func (h *HeroTypeTable) Get(id int32) *HeroTypeRow {
	if h == nil {
		return nil
	}
	return h.byID[id]
}
