package design

// ---------- J竞技场机器人表_ArenaRobot ----------

// ArenaRobotRow is one ArenaRobot config row.
type ArenaRobotRow struct {
	ID         int32
	Season     int32
	ScoreMin   int32
	ScoreMax   int32
	RankUp     int32
	RankDown   int32
	Level      int32
	MonsterNum int32
	MonsterIDs []int32
}

// ArenaRobotTable indexes ArenaRobot.csv by id and season.
type ArenaRobotTable struct {
	rows     []*ArenaRobotRow
	byKey    map[int32]*ArenaRobotRow
	bySeason map[int32][]*ArenaRobotRow
}

func newArenaRobotTable(raw *Table) *ArenaRobotTable {
	t := &ArenaRobotTable{byKey: map[int32]*ArenaRobotRow{}, bySeason: map[int32][]*ArenaRobotRow{}}
	for _, r := range raw.Rows {
		row := &ArenaRobotRow{
			ID:         r.Int32("id"),
			Season:     r.Int32("season"),
			ScoreMin:   r.Int32("scoreMin"),
			ScoreMax:   r.Int32("scoreMax"),
			RankUp:     r.Int32("rankUp"),
			RankDown:   r.Int32("rankDown"),
			Level:      r.Int32("level"),
			MonsterNum: r.Int32("monsterNum"),
			MonsterIDs: r.Int32s("monsterIds"),
		}
		t.rows = append(t.rows, row)
		t.byKey[row.ID] = row
		t.bySeason[row.Season] = append(t.bySeason[row.Season], row)
	}
	return t
}

// All returns all rows in file order.
func (t *ArenaRobotTable) All() []*ArenaRobotRow {
	if t == nil {
		return nil
	}
	return t.rows
}

// Get returns a config by id or nil.
func (t *ArenaRobotTable) Get(id int32) *ArenaRobotRow {
	if t == nil {
		return nil
	}
	return t.byKey[id]
}

// FindInSeasonCollector mirrors ArenaRobotCache.findInSeasonCollector: nil
// when the season has no rows.
func (t *ArenaRobotTable) FindInSeasonCollector(season int32) []*ArenaRobotRow {
	if t == nil {
		return nil
	}
	return t.bySeason[season]
}

// ---------- J竞技场每日奖励表_ArenaDailyReward / 赛季奖励 ----------

// ArenaRewardRow is one ArenaDailyReward/ArenaSeasonReward row.
type ArenaRewardRow struct {
	ID       int32
	RankUp   int32
	RankDown int32
	Rewards  []Item
}

// ArenaRewardTable indexes a reward table by id.
type ArenaRewardTable struct {
	rows  []*ArenaRewardRow
	byKey map[int32]*ArenaRewardRow
}

func newArenaRewardTable(raw *Table) *ArenaRewardTable {
	t := &ArenaRewardTable{byKey: map[int32]*ArenaRewardRow{}}
	for _, r := range raw.Rows {
		row := &ArenaRewardRow{
			ID:       r.Int32("id"),
			RankUp:   r.Int32("rankUp"),
			RankDown: r.Int32("rankDown"),
			Rewards:  r.Items("rewards"),
		}
		t.rows = append(t.rows, row)
		t.byKey[row.ID] = row
	}
	return t
}

// All returns all rows in file order.
func (t *ArenaRewardTable) All() []*ArenaRewardRow {
	if t == nil {
		return nil
	}
	return t.rows
}

// GetReward ports ArenaDailyRewardCache.getReward: rankUp <= rank and
// (rankDown == 0 || rank < rankDown), otherwise the last row.
func (t *ArenaRewardTable) GetReward(rank int32) *ArenaRewardRow {
	if t == nil || len(t.rows) == 0 {
		return nil
	}
	for _, cfg := range t.rows {
		if cfg.RankUp <= rank && (cfg.RankDown == 0 || rank < cfg.RankDown) {
			return cfg
		}
	}
	return t.rows[len(t.rows)-1]
}
