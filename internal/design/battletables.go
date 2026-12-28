package design

import (
	"strings"
)

// pairKey builds an int64 index key from two int32 values.
func pairKey(a, b int32) int64 {
	return int64(a)<<32 | int64(uint32(b))
}

// RandomItem is one entry of a randItem[] cell ("rate#itemId#num|...").
type RandomItem struct {
	Rate int32
	Item int32
	Num  int64
}

func parseRandomItems(raw string) []RandomItem {
	s := strings.TrimSpace(raw)
	if s == "" {
		return nil
	}
	var out []RandomItem
	for _, obj := range strings.Split(s, "|") {
		obj = strings.TrimSpace(obj)
		if obj == "" {
			continue
		}
		parts := strings.Split(obj, "#")
		if len(parts) < 3 {
			continue
		}
		out = append(out, RandomItem{
			Rate: int32(parseInt(strings.TrimSpace(parts[0]))),
			Item: int32(parseInt(strings.TrimSpace(parts[1]))),
			Num:  parseInt(strings.TrimSpace(parts[2])),
		})
	}
	return out
}

// ---------- Z主线野外迷雾表_SceneFog ----------

// SceneFogRow is one fog unlock config.
type SceneFogRow struct {
	ID           int32
	MainlineID   int32
	FogID        int32
	OpenCosts    []Item
	OpenRewards  []Item
	BelongZoneID int32
	OpenLevel    int32
}

// SceneFogTable indexes SceneFog.csv by (mainlineId, fogId).
type SceneFogTable struct {
	rows  []*SceneFogRow
	byKey map[int64]*SceneFogRow
}

func newSceneFogTable(raw *Table) *SceneFogTable {
	t := &SceneFogTable{byKey: map[int64]*SceneFogRow{}}
	for _, r := range raw.Rows {
		row := &SceneFogRow{
			ID:           r.Int32("id"),
			MainlineID:   r.Int32("mainlineId"),
			FogID:        r.Int32("fogId"),
			OpenCosts:    r.Items("openCosts"),
			OpenRewards:  r.Items("openRewards"),
			BelongZoneID: r.Int32("belongZoneId"),
			OpenLevel:    r.Int32("openLevel"),
		}
		t.rows = append(t.rows, row)
		t.byKey[pairKey(row.MainlineID, row.FogID)] = row
	}
	return t
}

// All returns all rows in file order.
func (t *SceneFogTable) All() []*SceneFogRow {
	if t == nil {
		return nil
	}
	return t.rows
}

// Get returns the fog config of (mainlineId, fogId), or nil.
func (t *SceneFogTable) Get(mainlineID, fogID int32) *SceneFogRow {
	if t == nil {
		return nil
	}
	return t.byKey[pairKey(mainlineID, fogID)]
}

// ---------- Z主线野外传送点表_SceneTeleport ----------

// SceneTeleportRow is one teleport unlock config.
type SceneTeleportRow struct {
	ID         int32
	MainlineID int32
	TeleportID int32
	OpenCosts  []Item
}

// SceneTeleportTable indexes SceneTeleport.csv by (mainlineId, teleportId).
type SceneTeleportTable struct {
	rows  []*SceneTeleportRow
	byKey map[int64]*SceneTeleportRow
}

func newSceneTeleportTable(raw *Table) *SceneTeleportTable {
	t := &SceneTeleportTable{byKey: map[int64]*SceneTeleportRow{}}
	for _, r := range raw.Rows {
		row := &SceneTeleportRow{
			ID:         r.Int32("id"),
			MainlineID: r.Int32("mainlineId"),
			TeleportID: r.Int32("teleportId"),
			OpenCosts:  r.Items("openCosts"),
		}
		t.rows = append(t.rows, row)
		t.byKey[pairKey(row.MainlineID, row.TeleportID)] = row
	}
	return t
}

// All returns all rows in file order.
func (t *SceneTeleportTable) All() []*SceneTeleportRow {
	if t == nil {
		return nil
	}
	return t.rows
}

// Get returns the teleport config of (mainlineId, teleportId), or nil.
func (t *SceneTeleportTable) Get(mainlineID, teleportID int32) *SceneTeleportRow {
	if t == nil {
		return nil
	}
	return t.byKey[pairKey(mainlineID, teleportID)]
}

// ---------- Z主线野外NPC表_SceneNpc ----------

// SceneNpcRow is one scene NPC quest config.
type SceneNpcRow struct {
	ID            int32
	SceneID       int32
	NpcID         int32
	QuestCosts    []Item
	FinishRewards []Item
	BelongZoneID  int32
}

// SceneNpcTable indexes SceneNpc.csv by (sceneId, npcId).
type SceneNpcTable struct {
	rows  []*SceneNpcRow
	byKey map[int64]*SceneNpcRow
}

func newSceneNpcTable(raw *Table) *SceneNpcTable {
	t := &SceneNpcTable{byKey: map[int64]*SceneNpcRow{}}
	for _, r := range raw.Rows {
		row := &SceneNpcRow{
			ID:            r.Int32("id"),
			SceneID:       r.Int32("sceneId"),
			NpcID:         r.Int32("npcId"),
			QuestCosts:    r.Items("questCosts"),
			FinishRewards: r.Items("finishRewards"),
			BelongZoneID:  r.Int32("belongZoneId"),
		}
		t.rows = append(t.rows, row)
		t.byKey[pairKey(row.SceneID, row.NpcID)] = row
	}
	return t
}

// All returns all rows in file order.
func (t *SceneNpcTable) All() []*SceneNpcRow {
	if t == nil {
		return nil
	}
	return t.rows
}

// Get returns the npc config of (sceneId, npcId), or nil.
func (t *SceneNpcTable) Get(sceneID, npcID int32) *SceneNpcRow {
	if t == nil {
		return nil
	}
	return t.byKey[pairKey(sceneID, npcID)]
}

// ---------- S收割资源类型表_Harvest ----------

// HarvestRow is one harvestable resource type.
type HarvestRow struct {
	ID          int32
	Name        string
	RefreshTime int32
	NeedNum     int32
	Produce     []Item
}

// HarvestTable indexes Harvest.csv by id.
type HarvestTable struct {
	rows  []*HarvestRow
	byKey map[int32]*HarvestRow
}

func newHarvestTable(raw *Table) *HarvestTable {
	t := &HarvestTable{byKey: map[int32]*HarvestRow{}}
	for _, r := range raw.Rows {
		row := &HarvestRow{
			ID:          r.Int32("id"),
			Name:        r.Str("name"),
			RefreshTime: r.Int32("refreshTime"),
			NeedNum:     r.Int32("needNum"),
			Produce:     r.Items("produce"),
		}
		t.rows = append(t.rows, row)
		t.byKey[row.ID] = row
	}
	return t
}

// All returns all rows in file order.
func (t *HarvestTable) All() []*HarvestRow {
	if t == nil {
		return nil
	}
	return t.rows
}

// Get returns the harvest config of id, or nil.
func (t *HarvestTable) Get(id int32) *HarvestRow {
	if t == nil {
		return nil
	}
	return t.byKey[id]
}

// ---------- C场景宝箱配置表_MainlineTreasureBox ----------

// MainlineTreasureBoxRow is one treasure box config (type 1 boss, 2 time).
type MainlineTreasureBoxRow struct {
	Idx     int32
	Type    int32
	TypeArg int32
	Reward  []int32 // item random pack group ids
}

// MainlineTreasureBoxTable indexes MainlineTreasureBox.csv by (type, typeArg).
type MainlineTreasureBoxTable struct {
	rows  []*MainlineTreasureBoxRow
	byKey map[int64]*MainlineTreasureBoxRow
}

func newMainlineTreasureBoxTable(raw *Table) *MainlineTreasureBoxTable {
	t := &MainlineTreasureBoxTable{byKey: map[int64]*MainlineTreasureBoxRow{}}
	for _, r := range raw.Rows {
		row := &MainlineTreasureBoxRow{
			Idx:     r.Int32("idx"),
			Type:    r.Int32("type"),
			TypeArg: r.Int32("typeArg"),
			Reward:  r.Int32s("reward"),
		}
		t.rows = append(t.rows, row)
		t.byKey[pairKey(row.Type, row.TypeArg)] = row
	}
	return t
}

// All returns all rows in file order.
func (t *MainlineTreasureBoxTable) All() []*MainlineTreasureBoxRow {
	if t == nil {
		return nil
	}
	return t.rows
}

// GetBossBox returns the type 1 box config of a boss id.
func (t *MainlineTreasureBoxTable) GetBossBox(bossID int32) *MainlineTreasureBoxRow {
	if t == nil {
		return nil
	}
	return t.byKey[pairKey(1, bossID)]
}

// GetTimeBox returns the type 2 box config of a zone id.
func (t *MainlineTreasureBoxTable) GetTimeBox(zoneID int32) *MainlineTreasureBoxRow {
	if t == nil {
		return nil
	}
	return t.byKey[pairKey(2, zoneID)]
}

// ---------- D掉落表_ItemRandomPack ----------

// ItemRandomPackRow is one weighted drop row of a group.
type ItemRandomPackRow struct {
	ID     int32
	Group  int32
	Weight int32
	Reward []RandomItem
}

// ItemRandomPackTable groups ItemRandomPack.csv rows by group.
type ItemRandomPackTable struct {
	rows  []*ItemRandomPackRow
	byGrp map[int32][]*ItemRandomPackRow
}

func newItemRandomPackTable(raw *Table) *ItemRandomPackTable {
	t := &ItemRandomPackTable{byGrp: map[int32][]*ItemRandomPackRow{}}
	for _, r := range raw.Rows {
		row := &ItemRandomPackRow{
			ID:     r.Int32("id"),
			Group:  r.Int32("group"),
			Weight: r.Int32("weight"),
			Reward: parseRandomItems(r.raw("reward")),
		}
		t.rows = append(t.rows, row)
		t.byGrp[row.Group] = append(t.byGrp[row.Group], row)
	}
	return t
}

// All returns all rows in file order.
func (t *ItemRandomPackTable) All() []*ItemRandomPackRow {
	if t == nil {
		return nil
	}
	return t.rows
}

// Groups returns the rows of one drop group in file order.
func (t *ItemRandomPackTable) Groups(group int32) []*ItemRandomPackRow {
	if t == nil {
		return nil
	}
	return t.byGrp[group]
}

// ---------- G怪物表_Monster ----------

// MonsterRow is one monster config.
type MonsterRow struct {
	ID            int32
	Name          string
	Identity      int32
	Scale         int32
	Level         int32
	Type          int32 // 3 = boss
	Attribute     []Keyv
	MaxHurt       int32
	RefreshTime   int32
	HuntingRange  int32
	ChaseRange    int32
	OutOfRange    int32
	Revitalize    string
	Produce       []Item
	RandomProduce []int32
	Skills        []Keyv
	SuperArmor    string
	Fighting      int64
}

// MonsterTable indexes Monster.csv by id.
type MonsterTable struct {
	rows  []*MonsterRow
	byKey map[int32]*MonsterRow
}

func newMonsterTable(raw *Table) *MonsterTable {
	t := &MonsterTable{byKey: map[int32]*MonsterRow{}}
	for _, r := range raw.Rows {
		row := &MonsterRow{
			ID:            r.Int32("id"),
			Name:          r.Str("name"),
			Identity:      r.Int32("identity"),
			Scale:         r.Int32("scale"),
			Level:         r.Int32("level"),
			Type:          r.Int32("type"),
			Attribute:     r.Keyvs("attribute"),
			MaxHurt:       r.Int32("maxHurt"),
			RefreshTime:   r.Int32("refreshTime"),
			HuntingRange:  r.Int32("huntingRange"),
			ChaseRange:    r.Int32("chaseRange"),
			OutOfRange:    r.Int32("outOfRange"),
			Revitalize:    r.Str("revitalize"),
			Produce:       r.Items("produce"),
			RandomProduce: r.Int32s("randomProduce"),
			Skills:        r.Keyvs("skills"),
			SuperArmor:    r.Str("superArmor"),
			Fighting:      r.Int("fighting"),
		}
		t.rows = append(t.rows, row)
		t.byKey[row.ID] = row
	}
	return t
}

// All returns all rows in file order.
func (t *MonsterTable) All() []*MonsterRow {
	if t == nil {
		return nil
	}
	return t.rows
}

// Get returns the monster config of id, or nil.
func (t *MonsterTable) Get(id int32) *MonsterRow {
	if t == nil {
		return nil
	}
	return t.byKey[id]
}

// ---------- L离线收益表_OfflineBenefits ----------

// OfflineBenefitsRow is one offline hang reward config row.
type OfflineBenefitsRow struct {
	ID      int32
	Monster int32
	Item    int32
	Min     float32
	Max     float32
	Time    int32
}

// OfflineBenefitsTable groups OfflineBenefits.csv rows by monster.
type OfflineBenefitsTable struct {
	rows  []*OfflineBenefitsRow
	byMon map[int32][]*OfflineBenefitsRow
}

func newOfflineBenefitsTable(raw *Table) *OfflineBenefitsTable {
	t := &OfflineBenefitsTable{byMon: map[int32][]*OfflineBenefitsRow{}}
	for _, r := range raw.Rows {
		row := &OfflineBenefitsRow{
			ID:      r.Int32("id"),
			Monster: r.Int32("monster"),
			Item:    r.Int32("item"),
			Min:     float32(r.Float("min")),
			Max:     float32(r.Float("max")),
			Time:    r.Int32("time"),
		}
		t.rows = append(t.rows, row)
		t.byMon[row.Monster] = append(t.byMon[row.Monster], row)
	}
	return t
}

// All returns all rows in file order.
func (t *OfflineBenefitsTable) All() []*OfflineBenefitsRow {
	if t == nil {
		return nil
	}
	return t.rows
}

// GetInMonsterCollector returns the rows of one monster in file order.
func (t *OfflineBenefitsTable) GetInMonsterCollector(monster int32) []*OfflineBenefitsRow {
	if t == nil {
		return nil
	}
	return t.byMon[monster]
}

// ---------- J角色经验获取限制_ExpLimit ----------

// ExpLimitRow is one exp decay bracket (Java ExpLimitCache.ExpLimitCfg).
type ExpLimitRow struct {
	ID       int32
	LimitMin int32
	LimitMax int32
	ExpAdd   float32
}

// ExpLimitTable holds ExpLimit.csv in file order.
type ExpLimitTable struct {
	rows []*ExpLimitRow
}

func newExpLimitTable(raw *Table) *ExpLimitTable {
	t := &ExpLimitTable{}
	for _, r := range raw.Rows {
		t.rows = append(t.rows, &ExpLimitRow{
			ID:       r.Int32("id"),
			LimitMin: r.Int32("limitMin"),
			LimitMax: r.Int32("limitMax"),
			ExpAdd:   float32(r.Float("expAdd")),
		})
	}
	return t
}

// All returns all rows in file order.
func (t *ExpLimitTable) All() []*ExpLimitRow {
	if t == nil {
		return nil
	}
	return t.rows
}

// ExpRate ports ExpLimitCache.getExpRate.
func (t *ExpLimitTable) ExpRate(killNum int32) float32 {
	if t == nil {
		return 1
	}
	for _, cfg := range t.rows {
		if cfg.LimitMin <= killNum && (killNum <= cfg.LimitMax || cfg.LimitMax == 0) {
			return cfg.ExpAdd
		}
	}
	return 1
}

// ---------- C场景区域表_SceneZone ----------

// SceneZoneRow is one scene zone config.
type SceneZoneRow struct {
	ID          int32
	SceneID     int32
	SceneType   int32
	ZoneID      int32
	Comment     string
	MapData     string
	SafeZone    int32
	BgMusic     string
	MapResource string
}

// SceneZoneTable indexes SceneZone.csv by (sceneId, zoneId).
type SceneZoneTable struct {
	rows    []*SceneZoneRow
	byKey   map[int64]*SceneZoneRow
	byScene map[int32][]*SceneZoneRow
}

func newSceneZoneTable(raw *Table) *SceneZoneTable {
	t := &SceneZoneTable{byKey: map[int64]*SceneZoneRow{}, byScene: map[int32][]*SceneZoneRow{}}
	for _, r := range raw.Rows {
		row := &SceneZoneRow{
			ID:          r.Int32("id"),
			SceneID:     r.Int32("sceneId"),
			SceneType:   r.Int32("sceneType"),
			ZoneID:      r.Int32("zoneId"),
			Comment:     r.Str("comment"),
			MapData:     r.Str("mapData"),
			SafeZone:    r.Int32("safeZone"),
			BgMusic:     r.Str("bgMusic"),
			MapResource: r.Str("mapResource"),
		}
		t.rows = append(t.rows, row)
		t.byKey[pairKey(row.SceneID, row.ZoneID)] = row
		t.byScene[row.SceneID] = append(t.byScene[row.SceneID], row)
	}
	return t
}

// All returns all rows in file order.
func (t *SceneZoneTable) All() []*SceneZoneRow {
	if t == nil {
		return nil
	}
	return t.rows
}

// Get returns the zone config of (sceneId, zoneId), or nil.
func (t *SceneZoneTable) Get(sceneID, zoneID int32) *SceneZoneRow {
	if t == nil {
		return nil
	}
	return t.byKey[pairKey(sceneID, zoneID)]
}

// ByScene returns all zone configs of one scene in file order.
func (t *SceneZoneTable) ByScene(sceneID int32) []*SceneZoneRow {
	if t == nil {
		return nil
	}
	return t.byScene[sceneID]
}

// ---------- J角色等级表_PlayerLevel ----------

// PlayerLevelRow is one character level row (exp needed to reach the next level).
type PlayerLevelRow struct {
	ID  int32
	Exp int64
}

// PlayerLevelTable indexes PlayerLevel.csv by level id.
type PlayerLevelTable struct {
	rows []*PlayerLevelRow
	byID map[int32]*PlayerLevelRow
}

func newPlayerLevelTable(raw *Table) *PlayerLevelTable {
	t := &PlayerLevelTable{byID: map[int32]*PlayerLevelRow{}}
	for _, r := range raw.Rows {
		row := &PlayerLevelRow{ID: r.Int32("id"), Exp: r.Int("exp")}
		t.rows = append(t.rows, row)
		t.byID[row.ID] = row
	}
	return t
}

// All returns all rows in file order.
func (t *PlayerLevelTable) All() []*PlayerLevelRow {
	if t == nil {
		return nil
	}
	return t.rows
}

// Get returns the level config of id, or nil.
func (t *PlayerLevelTable) Get(id int32) *PlayerLevelRow {
	if t == nil {
		return nil
	}
	return t.byID[id]
}
