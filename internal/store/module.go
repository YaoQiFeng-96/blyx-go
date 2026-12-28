package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// This file ports the one-to-one / one-to-many player data entities of the
// Java game server (gaming-db AbstractEntity). JSON-ish columns are kept as
// raw strings here; the game layer marshals/unmarshals the structs.

// ---------- formation ----------

// Formation mirrors the `formation` table (Java module.formation.model.Formation).
type Formation struct {
	ID               int64
	Pid              int64
	Type             int32
	MainHeroIdentity int32
	PositionsJSON    string
	Fighting         int64
	EquipFighting    int64
	ManualChange     bool
	MaxFighting      int64
}

// FormationRepo provides CRUD for the formation table.
type FormationRepo struct{ db *sql.DB }

func NewFormationRepo(db *sql.DB) *FormationRepo { return &FormationRepo{db: db} }

const formationColumns = "id, pid, type, main_hero_identity, COALESCE(positions,'{}'), fighting, equip_fighting, COALESCE(manual_change,'false'), max_fighting"

func scanFormation(sc rowScanner) (*Formation, error) {
	f := &Formation{}
	var manual string
	if err := sc.Scan(&f.ID, &f.Pid, &f.Type, &f.MainHeroIdentity, &f.PositionsJSON, &f.Fighting, &f.EquipFighting, &manual, &f.MaxFighting); err != nil {
		return nil, err
	}
	f.ManualChange = parseBool(manual)
	return f, nil
}

// ListByPid returns all formations of a player.
func (r *FormationRepo) ListByPid(ctx context.Context, pid int64) ([]*Formation, error) {
	rows, err := r.db.QueryContext(ctx, "SELECT "+formationColumns+" FROM formation WHERE pid = ? ORDER BY type", pid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*Formation
	for rows.Next() {
		f, err := scanFormation(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

// GetByType returns the formation of (pid, type) or (nil, nil).
func (r *FormationRepo) GetByType(ctx context.Context, pid int64, typ int32) (*Formation, error) {
	f, err := scanFormation(r.db.QueryRowContext(ctx, "SELECT "+formationColumns+" FROM formation WHERE pid = ? AND type = ? LIMIT 1", pid, typ))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return f, nil
}

// Insert inserts a formation row and fills f.ID.
func (r *FormationRepo) Insert(ctx context.Context, f *Formation) error {
	now := time.Now()
	res, err := r.db.ExecContext(ctx, `INSERT INTO formation
		(insert_time, update_time, pid, type, main_hero_identity, positions, fighting, equip_fighting, manual_change, max_fighting)
		VALUES (?,?,?,?,?,?,?,?,?,?)`,
		nullTime(now), nullTime(now), f.Pid, f.Type, f.MainHeroIdentity, f.PositionsJSON, f.Fighting, f.EquipFighting, boolStr(f.ManualChange), f.MaxFighting)
	if err != nil {
		return err
	}
	if id, err := res.LastInsertId(); err == nil {
		f.ID = id
	}
	return nil
}

// Update persists the mutable fields of a formation row.
func (r *FormationRepo) Update(ctx context.Context, f *Formation) error {
	_, err := r.db.ExecContext(ctx, `UPDATE formation SET
		update_time=?, main_hero_identity=?, positions=?, fighting=?, equip_fighting=?, manual_change=?, max_fighting=?
		WHERE id=?`,
		nullTime(time.Now()), f.MainHeroIdentity, f.PositionsJSON, f.Fighting, f.EquipFighting, boolStr(f.ManualChange), f.MaxFighting, f.ID)
	return err
}

// ---------- home ----------

// Home mirrors the `home` table (Java module.home.model.Home).
type Home struct {
	Pid                 int64
	StoreLv             int32
	Meat                int64
	Wood                int64
	Mine                int64
	ProducersJSON       string
	BuildingOpeningJSON string
}

// HomeRepo provides CRUD for the home table.
type HomeRepo struct{ db *sql.DB }

func NewHomeRepo(db *sql.DB) *HomeRepo { return &HomeRepo{db: db} }

// Get returns the home row of a player or (nil, nil).
func (r *HomeRepo) Get(ctx context.Context, pid int64) (*Home, error) {
	h := &Home{}
	err := r.db.QueryRowContext(ctx, `SELECT pid, store_lv, meat, wood, mine,
		COALESCE(producers,'{}'), COALESCE(building_opening,'{}') FROM home WHERE pid = ? LIMIT 1`, pid).
		Scan(&h.Pid, &h.StoreLv, &h.Meat, &h.Wood, &h.Mine, &h.ProducersJSON, &h.BuildingOpeningJSON)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return h, nil
}

// Insert inserts a home row.
func (r *HomeRepo) Insert(ctx context.Context, h *Home) error {
	now := time.Now()
	_, err := r.db.ExecContext(ctx, `INSERT INTO home
		(insert_time, update_time, pid, store_lv, meat, wood, mine, producers, building_opening)
		VALUES (?,?,?,?,?,?,?,?,?)`,
		nullTime(now), nullTime(now), h.Pid, h.StoreLv, h.Meat, h.Wood, h.Mine, h.ProducersJSON, h.BuildingOpeningJSON)
	return err
}

// Update persists the mutable fields of a home row.
func (r *HomeRepo) Update(ctx context.Context, h *Home) error {
	_, err := r.db.ExecContext(ctx, `UPDATE home SET
		update_time=?, store_lv=?, meat=?, wood=?, mine=?, producers=?, building_opening=? WHERE pid=?`,
		nullTime(time.Now()), h.StoreLv, h.Meat, h.Wood, h.Mine, h.ProducersJSON, h.BuildingOpeningJSON, h.Pid)
	return err
}

// ---------- open_function ----------

// OpenFunction mirrors the `open_function` table.
type OpenFunction struct {
	Pid              int64
	FunctionIDsJSON  string
	GuidesJSON       string
}

// OpenFunctionRepo provides CRUD for the open_function table.
type OpenFunctionRepo struct{ db *sql.DB }

func NewOpenFunctionRepo(db *sql.DB) *OpenFunctionRepo { return &OpenFunctionRepo{db: db} }

// Get returns the row of a player or (nil, nil).
func (r *OpenFunctionRepo) Get(ctx context.Context, pid int64) (*OpenFunction, error) {
	of := &OpenFunction{}
	err := r.db.QueryRowContext(ctx, `SELECT pid, COALESCE(function_ids,'[]'), COALESCE(guides,'{}') FROM open_function WHERE pid = ? LIMIT 1`, pid).
		Scan(&of.Pid, &of.FunctionIDsJSON, &of.GuidesJSON)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return of, nil
}

// Insert inserts an open_function row.
func (r *OpenFunctionRepo) Insert(ctx context.Context, of *OpenFunction) error {
	now := time.Now()
	_, err := r.db.ExecContext(ctx, `INSERT INTO open_function
		(insert_time, update_time, pid, function_ids, guides) VALUES (?,?,?,?,?)`,
		nullTime(now), nullTime(now), of.Pid, of.FunctionIDsJSON, of.GuidesJSON)
	return err
}

// Update persists the mutable fields of an open_function row.
func (r *OpenFunctionRepo) Update(ctx context.Context, of *OpenFunction) error {
	_, err := r.db.ExecContext(ctx, `UPDATE open_function SET update_time=?, function_ids=?, guides=? WHERE pid=?`,
		nullTime(time.Now()), of.FunctionIDsJSON, of.GuidesJSON, of.Pid)
	return err
}

// ---------- mainline_player ----------

// MainlinePlayer mirrors the `mainline_player` table.
type MainlinePlayer struct {
	Pid                int64
	CurrBattleType     int32
	CurrScene          int32
	DailyTime          time.Time
	StartCampTime      int64
	Camping            bool
	CampTime           int64
	CampAdvEndTime     int64
	CampAdvNum         int32
	CampProducesJSON   string
	ReviveNum          int32
	KillNum            int32
	AllDeadNum         int32
	TreasureNum        int32
	BossTreasureJSON   string
	MapTreasureJSON    string
	NextBoxTime        time.Time
	HangOpened         bool
	HangStartTime      int64
	HangBossID         int32
	HasHangReward      bool
	TaskJSON           string
	ParallelTasksJSON  string
	FinishTasksJSON    string
}

// MainlinePlayerRepo provides CRUD for the mainline_player table.
type MainlinePlayerRepo struct{ db *sql.DB }

func NewMainlinePlayerRepo(db *sql.DB) *MainlinePlayerRepo { return &MainlinePlayerRepo{db: db} }

const mainlinePlayerColumns = `pid, curr_battle_type, curr_scene, daily_time, start_camp_time,
	COALESCE(camping,'false'), camp_time, camp_adv_end_time, camp_adv_num, COALESCE(camp_produces,'{}'),
	revive_num, kill_num, all_dead_num, treasure_num, COALESCE(boss_treasure,'{}'), COALESCE(map_treasure,'{}'),
	next_box_time, COALESCE(hang_opened,'false'), hang_start_time, hang_boss_id, COALESCE(has_hang_reward,'false'),
	COALESCE(task,'{}'), COALESCE(parallel_tasks,'{}'), COALESCE(finish_tasks,'[]')`

func scanMainlinePlayer(sc rowScanner) (*MainlinePlayer, error) {
	m := &MainlinePlayer{}
	var camping, hangOpened, hasHangReward string
	var dailyTime, nextBoxTime sql.NullTime
	err := sc.Scan(&m.Pid, &m.CurrBattleType, &m.CurrScene, &dailyTime, &m.StartCampTime,
		&camping, &m.CampTime, &m.CampAdvEndTime, &m.CampAdvNum, &m.CampProducesJSON,
		&m.ReviveNum, &m.KillNum, &m.AllDeadNum, &m.TreasureNum, &m.BossTreasureJSON, &m.MapTreasureJSON,
		&nextBoxTime, &hangOpened, &m.HangStartTime, &m.HangBossID, &hasHangReward,
		&m.TaskJSON, &m.ParallelTasksJSON, &m.FinishTasksJSON)
	if err != nil {
		return nil, err
	}
	m.Camping = parseBool(camping)
	m.HangOpened = parseBool(hangOpened)
	m.HasHangReward = parseBool(hasHangReward)
	m.DailyTime = timeVal(dailyTime)
	m.NextBoxTime = timeVal(nextBoxTime)
	return m, nil
}

// Get returns the row of a player or (nil, nil).
func (r *MainlinePlayerRepo) Get(ctx context.Context, pid int64) (*MainlinePlayer, error) {
	m, err := scanMainlinePlayer(r.db.QueryRowContext(ctx, "SELECT "+mainlinePlayerColumns+" FROM mainline_player WHERE pid = ? LIMIT 1", pid))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return m, nil
}

// Insert inserts a mainline_player row.
func (r *MainlinePlayerRepo) Insert(ctx context.Context, m *MainlinePlayer) error {
	now := time.Now()
	_, err := r.db.ExecContext(ctx, `INSERT INTO mainline_player
		(insert_time, update_time, pid, curr_battle_type, curr_scene, daily_time, start_camp_time,
		 camping, camp_time, camp_adv_end_time, camp_adv_num, camp_produces, revive_num, kill_num,
		 all_dead_num, treasure_num, boss_treasure, map_treasure, next_box_time, hang_opened,
		 hang_start_time, hang_boss_id, has_hang_reward, task, parallel_tasks, finish_tasks)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		nullTime(now), nullTime(now), m.Pid, m.CurrBattleType, m.CurrScene, nullTime(m.DailyTime), m.StartCampTime,
		boolStr(m.Camping), m.CampTime, m.CampAdvEndTime, m.CampAdvNum, m.CampProducesJSON, m.ReviveNum, m.KillNum,
		m.AllDeadNum, m.TreasureNum, m.BossTreasureJSON, m.MapTreasureJSON, nullTime(m.NextBoxTime), boolStr(m.HangOpened),
		m.HangStartTime, m.HangBossID, boolStr(m.HasHangReward), m.TaskJSON, m.ParallelTasksJSON, m.FinishTasksJSON)
	return err
}

// Update persists the mutable fields of a mainline_player row.
func (r *MainlinePlayerRepo) Update(ctx context.Context, m *MainlinePlayer) error {
	_, err := r.db.ExecContext(ctx, `UPDATE mainline_player SET
		update_time=?, curr_battle_type=?, curr_scene=?, daily_time=?, start_camp_time=?,
		camping=?, camp_time=?, camp_adv_end_time=?, camp_adv_num=?, camp_produces=?, revive_num=?,
		kill_num=?, all_dead_num=?, treasure_num=?, boss_treasure=?, map_treasure=?, next_box_time=?,
		hang_opened=?, hang_start_time=?, hang_boss_id=?, has_hang_reward=?, task=?, parallel_tasks=?, finish_tasks=?
		WHERE pid=?`,
		nullTime(time.Now()), m.CurrBattleType, m.CurrScene, nullTime(m.DailyTime), m.StartCampTime,
		boolStr(m.Camping), m.CampTime, m.CampAdvEndTime, m.CampAdvNum, m.CampProducesJSON, m.ReviveNum,
		m.KillNum, m.AllDeadNum, m.TreasureNum, m.BossTreasureJSON, m.MapTreasureJSON, nullTime(m.NextBoxTime),
		boolStr(m.HangOpened), m.HangStartTime, m.HangBossID, boolStr(m.HasHangReward), m.TaskJSON, m.ParallelTasksJSON, m.FinishTasksJSON,
		m.Pid)
	return err
}

// ---------- mainline_scene ----------

// MainlineScene mirrors the `mainline_scene` table.
type MainlineScene struct {
	ID                   int64
	Pid                  int64
	Identity             int32
	MaxStage             int32
	FirstStagesJSON      string
	CurrStage            int32
	TeleportsJSON        string
	OpeningTeleportsJSON string
	FogsJSON             string
	OpeningFogsJSON      string
	NpcsJSON             string
	OpeningNpcsJSON      string
	DungeonsJSON         string
	PortalX              int32
	PortalY              int32
	KillMonstersJSON     string
	OpenNext             bool
}

// MainlineSceneRepo provides CRUD for the mainline_scene table.
type MainlineSceneRepo struct{ db *sql.DB }

func NewMainlineSceneRepo(db *sql.DB) *MainlineSceneRepo { return &MainlineSceneRepo{db: db} }

const mainlineSceneColumns = `id, pid, identity, max_stage, COALESCE(first_stages,'[]'), curr_stage,
	COALESCE(teleports,'[]'), COALESCE(opening_teleports,'{}'), COALESCE(fogs,'[]'), COALESCE(opening_fogs,'{}'),
	COALESCE(npcs,'[]'), COALESCE(opening_npcs,'{}'), COALESCE(dungeons,'[]'), portal_x, portal_y,
	COALESCE(kill_monsters,'[]'), COALESCE(open_next,'false')`

func scanMainlineScene(sc rowScanner) (*MainlineScene, error) {
	s := &MainlineScene{}
	var openNext string
	err := sc.Scan(&s.ID, &s.Pid, &s.Identity, &s.MaxStage, &s.FirstStagesJSON, &s.CurrStage,
		&s.TeleportsJSON, &s.OpeningTeleportsJSON, &s.FogsJSON, &s.OpeningFogsJSON,
		&s.NpcsJSON, &s.OpeningNpcsJSON, &s.DungeonsJSON, &s.PortalX, &s.PortalY,
		&s.KillMonstersJSON, &openNext)
	if err != nil {
		return nil, err
	}
	s.OpenNext = parseBool(openNext)
	return s, nil
}

// ListByPid returns all scenes of a player (ordered by identity).
func (r *MainlineSceneRepo) ListByPid(ctx context.Context, pid int64) ([]*MainlineScene, error) {
	rows, err := r.db.QueryContext(ctx, "SELECT "+mainlineSceneColumns+" FROM mainline_scene WHERE pid = ? ORDER BY identity", pid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*MainlineScene
	for rows.Next() {
		s, err := scanMainlineScene(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// GetByPidAndIdentity returns one scene or (nil, nil).
func (r *MainlineSceneRepo) GetByPidAndIdentity(ctx context.Context, pid int64, identity int32) (*MainlineScene, error) {
	s, err := scanMainlineScene(r.db.QueryRowContext(ctx, "SELECT "+mainlineSceneColumns+" FROM mainline_scene WHERE pid = ? AND identity = ? LIMIT 1", pid, identity))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return s, nil
}

// Insert inserts a mainline_scene row and fills s.ID.
func (r *MainlineSceneRepo) Insert(ctx context.Context, s *MainlineScene) error {
	now := time.Now()
	res, err := r.db.ExecContext(ctx, `INSERT INTO mainline_scene
		(insert_time, update_time, pid, identity, max_stage, first_stages, curr_stage, teleports,
		 opening_teleports, fogs, opening_fogs, npcs, opening_npcs, dungeons, portal_x, portal_y,
		 kill_monsters, open_next)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		nullTime(now), nullTime(now), s.Pid, s.Identity, s.MaxStage, s.FirstStagesJSON, s.CurrStage, s.TeleportsJSON,
		s.OpeningTeleportsJSON, s.FogsJSON, s.OpeningFogsJSON, s.NpcsJSON, s.OpeningNpcsJSON, s.DungeonsJSON, s.PortalX, s.PortalY,
		s.KillMonstersJSON, boolStr(s.OpenNext))
	if err != nil {
		return err
	}
	if id, err := res.LastInsertId(); err == nil {
		s.ID = id
	}
	return nil
}

// Update persists the mutable fields of a mainline_scene row.
func (r *MainlineSceneRepo) Update(ctx context.Context, s *MainlineScene) error {
	_, err := r.db.ExecContext(ctx, `UPDATE mainline_scene SET
		update_time=?, max_stage=?, first_stages=?, curr_stage=?, teleports=?, opening_teleports=?,
		fogs=?, opening_fogs=?, npcs=?, opening_npcs=?, dungeons=?, portal_x=?, portal_y=?,
		kill_monsters=?, open_next=? WHERE id=?`,
		nullTime(time.Now()), s.MaxStage, s.FirstStagesJSON, s.CurrStage, s.TeleportsJSON, s.OpeningTeleportsJSON,
		s.FogsJSON, s.OpeningFogsJSON, s.NpcsJSON, s.OpeningNpcsJSON, s.DungeonsJSON, s.PortalX, s.PortalY,
		s.KillMonstersJSON, boolStr(s.OpenNext), s.ID)
	return err
}

// ---------- hero (read side) ----------

// Hero mirrors the `hero` table (Java module.hero.model.Hero).
type Hero struct {
	ID            int64
	Pid           int64
	Identity      int32
	Name          string
	Level         int32
	AwakenLevel   int32
	Fragment      int64
	HisFragment   int64
	Fighting      int64
	EquipFighting int64
	RelicFighting int64
	PanelAttrJSON string
}

// HeroRepo reads hero rows.
type HeroRepo struct{ db *sql.DB }

func NewHeroRepo(db *sql.DB) *HeroRepo { return &HeroRepo{db: db} }

// GetByPidAndIdentity returns the hero of (pid, identity) or (nil, nil).
func (r *HeroRepo) GetByPidAndIdentity(ctx context.Context, pid int64, identity int32) (*Hero, error) {
	h := &Hero{}
	err := r.db.QueryRowContext(ctx, `SELECT id, pid, identity, COALESCE(name,''), level,
		COALESCE(awaken_level,0), COALESCE(fragment,0), COALESCE(his_fragment,0), COALESCE(fighting,0),
		COALESCE(equip_fighting,0), COALESCE(relic_fighting,0), COALESCE(panel_attr,'{}')
		FROM hero WHERE pid = ? AND identity = ? LIMIT 1`, pid, identity).
		Scan(&h.ID, &h.Pid, &h.Identity, &h.Name, &h.Level,
			&h.AwakenLevel, &h.Fragment, &h.HisFragment, &h.Fighting,
			&h.EquipFighting, &h.RelicFighting, &h.PanelAttrJSON)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return h, nil
}

// Insert inserts a hero row and fills h.ID.
func (r *HeroRepo) Insert(ctx context.Context, h *Hero) error {
	now := time.Now()
	res, err := r.db.ExecContext(ctx, `INSERT INTO hero
		(insert_time, update_time, pid, identity, name, level, awaken_level, fragment, his_fragment,
		 fighting, equip_fighting, relic_fighting, panel_attr)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		nullTime(now), nullTime(now), h.Pid, h.Identity, h.Name, h.Level, h.AwakenLevel, h.Fragment, h.HisFragment,
		h.Fighting, h.EquipFighting, h.RelicFighting, h.PanelAttrJSON)
	if err != nil {
		return err
	}
	if id, err := res.LastInsertId(); err == nil {
		h.ID = id
	}
	return nil
}

// Update persists the mutable fields of a hero row.
func (r *HeroRepo) Update(ctx context.Context, h *Hero) error {
	_, err := r.db.ExecContext(ctx, `UPDATE hero SET
		update_time=?, level=?, awaken_level=?, fragment=?, his_fragment=?, fighting=?,
		equip_fighting=?, relic_fighting=?, panel_attr=? WHERE id=?`,
		nullTime(time.Now()), h.Level, h.AwakenLevel, h.Fragment, h.HisFragment, h.Fighting,
		h.EquipFighting, h.RelicFighting, h.PanelAttrJSON, h.ID)
	return err
}

// ---------- hero_troop ----------

// HeroTroop mirrors the `hero_troop` table (Java HeroTroop).
type HeroTroop struct {
	Pid           int64
	TroopAttrJSON string
}

// HeroTroopRepo provides CRUD for the hero_troop table.
type HeroTroopRepo struct{ db *sql.DB }

func NewHeroTroopRepo(db *sql.DB) *HeroTroopRepo { return &HeroTroopRepo{db: db} }

// Get returns the row of a player or (nil, nil).
func (r *HeroTroopRepo) Get(ctx context.Context, pid int64) (*HeroTroop, error) {
	t := &HeroTroop{}
	err := r.db.QueryRowContext(ctx, "SELECT pid, COALESCE(troop_attr,'{}') FROM hero_troop WHERE pid = ? LIMIT 1", pid).
		Scan(&t.Pid, &t.TroopAttrJSON)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return t, nil
}

// Insert inserts a hero_troop row.
func (r *HeroTroopRepo) Insert(ctx context.Context, t *HeroTroop) error {
	now := time.Now()
	_, err := r.db.ExecContext(ctx, `INSERT INTO hero_troop (insert_time, update_time, pid, troop_attr) VALUES (?,?,?,?)`,
		nullTime(now), nullTime(now), t.Pid, t.TroopAttrJSON)
	return err
}

// Update persists troop_attr of a hero_troop row.
func (r *HeroTroopRepo) Update(ctx context.Context, t *HeroTroop) error {
	_, err := r.db.ExecContext(ctx, `UPDATE hero_troop SET update_time=?, troop_attr=? WHERE pid=?`,
		nullTime(time.Now()), t.TroopAttrJSON, t.Pid)
	return err
}

// ---------- bag ----------

// Bag mirrors the `bag` table (Java module.bag.model.Bag). IDGridMapJSON is
// the map itemId -> {itemId, num}.
type Bag struct {
	Pid           int64
	IDGridMapJSON string
}

// BagRepo provides CRUD for the bag table.
type BagRepo struct{ db *sql.DB }

func NewBagRepo(db *sql.DB) *BagRepo { return &BagRepo{db: db} }

// Get returns the row of a player or (nil, nil).
func (r *BagRepo) Get(ctx context.Context, pid int64) (*Bag, error) {
	b := &Bag{}
	err := r.db.QueryRowContext(ctx, "SELECT pid, COALESCE(id_grid_map,'{}') FROM bag WHERE pid = ? LIMIT 1", pid).
		Scan(&b.Pid, &b.IDGridMapJSON)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return b, nil
}

// Insert inserts a bag row.
func (r *BagRepo) Insert(ctx context.Context, b *Bag) error {
	now := time.Now()
	_, err := r.db.ExecContext(ctx, `INSERT INTO bag (insert_time, update_time, pid, id_grid_map) VALUES (?,?,?,?)`,
		nullTime(now), nullTime(now), b.Pid, b.IDGridMapJSON)
	return err
}

// Update persists id_grid_map of a bag row.
func (r *BagRepo) Update(ctx context.Context, b *Bag) error {
	_, err := r.db.ExecContext(ctx, `UPDATE bag SET update_time=?, id_grid_map=? WHERE pid=?`,
		nullTime(time.Now()), b.IDGridMapJSON, b.Pid)
	return err
}

// ---------- misc numeric resource columns ----------

// ResourceRepo reads single numeric columns of player-owned tables that are
// not migrated yet (recruit points, daily/weekly points, ...).
type ResourceRepo struct{ db *sql.DB }

func NewResourceRepo(db *sql.DB) *ResourceRepo { return &ResourceRepo{db: db} }

// IntField returns COALESCE(column,0) of the player's row in table, or 0 when
// the row (or table) does not exist. table/column must be internal constants.
func (r *ResourceRepo) IntField(ctx context.Context, table, column string, pid int64) (int64, error) {
	var v int64
	err := r.db.QueryRowContext(ctx, "SELECT COALESCE("+column+",0) FROM "+table+" WHERE pid = ? LIMIT 1", pid).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	return v, err
}

// ListByPid returns all heroes of a player.
func (r *HeroRepo) ListByPid(ctx context.Context, pid int64) ([]*Hero, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, pid, identity, COALESCE(name,''), level,
		COALESCE(awaken_level,0), COALESCE(fragment,0), COALESCE(his_fragment,0), COALESCE(fighting,0),
		COALESCE(equip_fighting,0), COALESCE(relic_fighting,0), COALESCE(panel_attr,'{}')
		FROM hero WHERE pid = ? ORDER BY id`, pid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*Hero
	for rows.Next() {
		h := &Hero{}
		if err := rows.Scan(&h.ID, &h.Pid, &h.Identity, &h.Name, &h.Level,
			&h.AwakenLevel, &h.Fragment, &h.HisFragment, &h.Fighting,
			&h.EquipFighting, &h.RelicFighting, &h.PanelAttrJSON); err != nil {
			return nil, err
		}
		out = append(out, h)
	}
	return out, rows.Err()
}

// ---------- training_camp (read side) ----------

// TrainingCampRepo reads training_camp rows.
type TrainingCampRepo struct{ db *sql.DB }

func NewTrainingCampRepo(db *sql.DB) *TrainingCampRepo { return &TrainingCampRepo{db: db} }

// MaxPeoples returns max_peoples of a player's training camp (0 when the row
// does not exist yet, mirroring Java's createWhenNull default).
func (r *TrainingCampRepo) MaxPeoples(ctx context.Context, pid int64) (int32, error) {
	var v int32
	err := r.db.QueryRowContext(ctx, "SELECT COALESCE(max_peoples,0) FROM training_camp WHERE pid = ? LIMIT 1", pid).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	return v, err
}

// ExpertLevel returns expert_level of a player's training camp (0 when absent).
func (r *TrainingCampRepo) ExpertLevel(ctx context.Context, pid int64) (int32, error) {
	var v int32
	err := r.db.QueryRowContext(ctx, "SELECT COALESCE(expert_level,0) FROM training_camp WHERE pid = ? LIMIT 1", pid).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	return v, err
}
