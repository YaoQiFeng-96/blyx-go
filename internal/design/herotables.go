package design

// Item row kinds (Java ItemType.getType()).
const (
	ItemKindGold             int32 = 1
	ItemKindDiamond          int32 = 2
	ItemKindExp              int32 = 3
	ItemKindWood             int32 = 4
	ItemKindMeat             int32 = 5
	ItemKindMine             int32 = 6
	ItemKindVIP              int32 = 7
	ItemKindRecruitPoint     int32 = 8
	ItemKindVillagePoint     int32 = 9
	ItemKindPurgatoryPoints  int32 = 10
	ItemKindDayPoint         int32 = 11
	ItemKindWeekPoint        int32 = 12
	ItemKindAchievementPoint int32 = 13
	ItemKindZhanLingExp      int32 = 80
	ItemKindHero             int32 = 100
	ItemKindItem             int32 = 200
	ItemKindEquip            int32 = 300
	ItemKindEvilCatalog      int32 = 400
	ItemKindAutoUseGift      int32 = 500
	ItemKindEvilSpeedUp      int32 = 600
)

// ---------- 1道具表_Item ----------

// ItemRow is one item config (Java ItemCache.ItemCfg).
type ItemRow struct {
	ID        int32
	Name      string
	Kind      int32
	SubType   int32
	KindParam int32
	Quality   int32
	UseType   int32
	UseData   string
}

// ItemTable indexes Item.csv by id.
type ItemTable struct {
	rows []*ItemRow
	byID map[int32]*ItemRow
}

func newItemTable(raw *Table) *ItemTable {
	t := &ItemTable{byID: make(map[int32]*ItemRow, len(raw.Rows))}
	for _, r := range raw.Rows {
		row := &ItemRow{
			ID:        r.Int32("id"),
			Name:      r.Str("name"),
			Kind:      r.Int32("kind"),
			SubType:   r.Int32("subType"),
			KindParam: r.Int32("kindParam"),
			Quality:   r.Int32("quality"),
			UseType:   r.Int32("useType"),
			UseData:   r.Str("useData"),
		}
		t.rows = append(t.rows, row)
		t.byID[row.ID] = row
	}
	return t
}

// All returns all rows in file order (Java ItemCache.all()).
func (t *ItemTable) All() []*ItemRow {
	if t == nil {
		return nil
	}
	return t.rows
}

// Get returns the item config or nil (Java getOrNull).
func (t *ItemTable) Get(id int32) *ItemRow {
	if t == nil {
		return nil
	}
	return t.byID[id]
}

// ---------- Y英雄等级表_HeroLevel ----------

// HeroLevelRow is one hero level config (Java HeroLevelCache.HeroLevelCfg).
type HeroLevelRow struct {
	ID              int32
	HeroIdentity    int32
	Level           int32
	NextID          int32
	CostBody        int64
	CostMaterial    []Item
	BreakLevel      int32
	Skills          []Keyv
	GlobalAttribute []Keyv
	LevelAttribute  []Keyv
}

// HeroLevelTable indexes HeroLevel.csv by (heroIdentity, level).
type HeroLevelTable struct {
	rows   []*HeroLevelRow
	byKey  map[int64]*HeroLevelRow
	byHero map[int32][]*HeroLevelRow
}

func heroLevelKey(identity, level int32) int64 {
	return int64(identity)<<32 | int64(uint32(level))
}

func newHeroLevelTable(raw *Table) *HeroLevelTable {
	t := &HeroLevelTable{byKey: map[int64]*HeroLevelRow{}, byHero: map[int32][]*HeroLevelRow{}}
	for _, r := range raw.Rows {
		row := &HeroLevelRow{
			ID:              r.Int32("id"),
			HeroIdentity:    r.Int32("heroIdentity"),
			Level:           r.Int32("level"),
			NextID:          r.Int32("nextId"),
			CostBody:        r.Int("costBody"),
			CostMaterial:    r.Items("costMaterial"),
			BreakLevel:      r.Int32("breakLevel"),
			Skills:          r.Keyvs("skills"),
			GlobalAttribute: r.Keyvs("globalAttribute"),
			LevelAttribute:  r.Keyvs("levelAttribute"),
		}
		t.rows = append(t.rows, row)
		t.byKey[heroLevelKey(row.HeroIdentity, row.Level)] = row
		t.byHero[row.HeroIdentity] = append(t.byHero[row.HeroIdentity], row)
	}
	return t
}

// Get returns the config of (heroIdentity, level) or nil (Java
// getInHeroIdentityLevelIndex).
func (t *HeroLevelTable) Get(identity, level int32) *HeroLevelRow {
	if t == nil {
		return nil
	}
	return t.byKey[heroLevelKey(identity, level)]
}

// Levels returns all level configs of a hero in file order.
func (t *HeroLevelTable) Levels(identity int32) []*HeroLevelRow {
	if t == nil {
		return nil
	}
	return t.byHero[identity]
}

// ---------- 2技能表_SkillLevel ----------

// SkillLevelRow is one skill level config (Java SkillLevelCache.SkillLevelCfg).
type SkillLevelRow struct {
	ID          int32
	SkillID     int32
	Level       int32
	NailAttr    []Keyv
	PassiveAttr []Keyv
	Fighting    int64
}

// SkillLevelTable indexes SkillLevel.csv by (skillId, level).
type SkillLevelTable struct {
	byKey map[int64]*SkillLevelRow
}

func newSkillLevelTable(raw *Table) *SkillLevelTable {
	t := &SkillLevelTable{byKey: map[int64]*SkillLevelRow{}}
	for _, r := range raw.Rows {
		row := &SkillLevelRow{
			ID:          r.Int32("id"),
			SkillID:     r.Int32("skillId"),
			Level:       r.Int32("level"),
			NailAttr:    r.Keyvs("nailAttr"),
			PassiveAttr: r.Keyvs("passiveAttr"),
			Fighting:    r.Int("fighting"),
		}
		t.byKey[heroLevelKey(row.SkillID, row.Level)] = row
	}
	return t
}

// Get returns the config of (skillId, level) or nil (Java
// findInSkillIdLevelIndex).
func (t *SkillLevelTable) Get(skillID, level int32) *SkillLevelRow {
	if t == nil {
		return nil
	}
	return t.byKey[heroLevelKey(skillID, level)]
}

// ---------- Y英雄觉醒表_HeroAwaken ----------

// HeroAwakenRow is one awaken config (Java HeroAwakenCache.HeroAwakenCfg).
type HeroAwakenRow struct {
	ID           int32
	Quality      int32
	Level        int32
	Cost         []Item
	NeedBody     int32
	OtherQuality int32
	OtherBody    int32
	Attr         []Keyv
}

// HeroAwakenTable indexes HeroAwaken.csv by (quality, level).
type HeroAwakenTable struct {
	byKey map[int64]*HeroAwakenRow
}

func newHeroAwakenTable(raw *Table) *HeroAwakenTable {
	t := &HeroAwakenTable{byKey: map[int64]*HeroAwakenRow{}}
	for _, r := range raw.Rows {
		row := &HeroAwakenRow{
			ID:           r.Int32("id"),
			Quality:      r.Int32("quality"),
			Level:        r.Int32("level"),
			Cost:         r.Items("cost"),
			NeedBody:     r.Int32("needBody"),
			OtherQuality: r.Int32("otherQuality"),
			OtherBody:    r.Int32("otherBody"),
			Attr:         r.Keyvs("attr"),
		}
		t.byKey[heroLevelKey(row.Quality, row.Level)] = row
	}
	return t
}

// Find returns the awaken config of (quality, level) or nil (Java
// findInQualityLevelIndex).
func (t *HeroAwakenTable) Find(quality, level int32) *HeroAwakenRow {
	if t == nil {
		return nil
	}
	return t.byKey[heroLevelKey(quality, level)]
}
