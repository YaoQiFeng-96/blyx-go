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
	Pid             int64
	FunctionIDsJSON string
	GuidesJSON      string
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
	Pid               int64
	CurrBattleType    int32
	CurrScene         int32
	DailyTime         time.Time
	StartCampTime     int64
	Camping           bool
	CampTime          int64
	CampAdvEndTime    int64
	CampAdvNum        int32
	CampProducesJSON  string
	ReviveNum         int32
	KillNum           int32
	AllDeadNum        int32
	TreasureNum       int32
	BossTreasureJSON  string
	MapTreasureJSON   string
	NextBoxTime       time.Time
	HangOpened        bool
	HangStartTime     int64
	HangBossID        int32
	HasHangReward     bool
	TaskJSON          string
	ParallelTasksJSON string
	FinishTasksJSON   string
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

// ---------- training_camp ----------

// TrainingCamp mirrors the `training_camp` table (Java
// module.trainingCamp.model.TrainingCamp).
type TrainingCamp struct {
	Pid         int64
	MaxPeoples  int32
	Level       int32
	ExpertLevel int32
	DailyTime   time.Time
}

// TrainingCampRepo provides CRUD for training_camp rows (OneToOneService).
type TrainingCampRepo struct{ db *sql.DB }

func NewTrainingCampRepo(db *sql.DB) *TrainingCampRepo { return &TrainingCampRepo{db: db} }

// Get returns the training camp row of a player or (nil, nil).
func (r *TrainingCampRepo) Get(ctx context.Context, pid int64) (*TrainingCamp, error) {
	tc := &TrainingCamp{}
	var daily sql.NullTime
	err := r.db.QueryRowContext(ctx,
		"SELECT pid, COALESCE(max_peoples,0), COALESCE(level,0), COALESCE(expert_level,0), daily_time FROM training_camp WHERE pid = ? LIMIT 1", pid).
		Scan(&tc.Pid, &tc.MaxPeoples, &tc.Level, &tc.ExpertLevel, &daily)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	tc.DailyTime = timeVal(daily)
	return tc, nil
}

// Insert inserts a training_camp row.
func (r *TrainingCampRepo) Insert(ctx context.Context, tc *TrainingCamp) error {
	now := time.Now()
	_, err := r.db.ExecContext(ctx,
		"INSERT INTO training_camp (insert_time, update_time, pid, max_peoples, level, expert_level, daily_time) VALUES (?,?,?,?,?,?,?)",
		nullTime(now), nullTime(now), tc.Pid, tc.MaxPeoples, tc.Level, tc.ExpertLevel, nullTime(tc.DailyTime))
	return err
}

// Update persists a training_camp row.
func (r *TrainingCampRepo) Update(ctx context.Context, tc *TrainingCamp) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE training_camp SET update_time=?, max_peoples=?, level=?, expert_level=?, daily_time=? WHERE pid=?",
		nullTime(time.Now()), tc.MaxPeoples, tc.Level, tc.ExpertLevel, nullTime(tc.DailyTime), tc.Pid)
	return err
}

// MaxPeoples returns max_peoples of a player's training camp (0 when the row
// does not exist yet, mirroring Java's createWhenNull default).
func (r *TrainingCampRepo) MaxPeoples(ctx context.Context, pid int64) (int32, error) {
	tc, err := r.Get(ctx, pid)
	if err != nil || tc == nil {
		return 0, err
	}
	return tc.MaxPeoples, nil
}

// ExpertLevel returns expert_level of a player's training camp (0 when absent).
func (r *TrainingCampRepo) ExpertLevel(ctx context.Context, pid int64) (int32, error) {
	tc, err := r.Get(ctx, pid)
	if err != nil || tc == nil {
		return 0, err
	}
	return tc.ExpertLevel, nil
}

// ---------- hand_book ----------

// HandBook mirrors the `hand_book` table (Java module.handbook.model.Handbook).
// BookDetailsJSON is the JSON map "<elementId>":{identity,level,rewardLv};
// SuitsJSON is a JSON int array of activated suit ids.
type HandBook struct {
	ID              int64
	Pid             int64
	Identity        int32
	Name            string
	Point           int32
	BookDetailsJSON string
	RewardLv        int32
	SuitsJSON       string
}

// HandBookRepo provides CRUD for hand_book rows (OneToManyService).
type HandBookRepo struct{ db *sql.DB }

func NewHandBookRepo(db *sql.DB) *HandBookRepo { return &HandBookRepo{db: db} }

const handBookColumns = "id, pid, COALESCE(identity,0), COALESCE(name,''), COALESCE(point,0), COALESCE(book_details,'{}'), COALESCE(reward_lv,0), COALESCE(suits,'[]')"

func scanHandBook(sc rowScanner) (*HandBook, error) {
	b := &HandBook{}
	if err := sc.Scan(&b.ID, &b.Pid, &b.Identity, &b.Name, &b.Point, &b.BookDetailsJSON, &b.RewardLv, &b.SuitsJSON); err != nil {
		return nil, err
	}
	return b, nil
}

// GetByPidAndIdentity returns the book of (pid, identity) or (nil, nil)
// (Java repository().getByKeys(playerId, identity)).
func (r *HandBookRepo) GetByPidAndIdentity(ctx context.Context, pid int64, identity int32) (*HandBook, error) {
	b, err := scanHandBook(r.db.QueryRowContext(ctx, "SELECT "+handBookColumns+" FROM hand_book WHERE pid = ? AND identity = ? LIMIT 1", pid, identity))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return b, nil
}

// ListByPid returns all books of a player ordered by id (Java getEntities).
func (r *HandBookRepo) ListByPid(ctx context.Context, pid int64) ([]*HandBook, error) {
	rows, err := r.db.QueryContext(ctx, "SELECT "+handBookColumns+" FROM hand_book WHERE pid = ? ORDER BY id", pid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*HandBook
	for rows.Next() {
		b, err := scanHandBook(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

// Insert inserts a hand_book row and fills ID.
func (r *HandBookRepo) Insert(ctx context.Context, b *HandBook) error {
	now := time.Now()
	if b.BookDetailsJSON == "" {
		b.BookDetailsJSON = "{}"
	}
	if b.SuitsJSON == "" {
		b.SuitsJSON = "[]"
	}
	res, err := r.db.ExecContext(ctx,
		"INSERT INTO hand_book (insert_time, update_time, pid, identity, name, point, book_details, reward_lv, suits) VALUES (?,?,?,?,?,?,?,?,?)",
		nullTime(now), nullTime(now), b.Pid, b.Identity, b.Name, b.Point, b.BookDetailsJSON, b.RewardLv, b.SuitsJSON)
	if err != nil {
		return err
	}
	id, err := res.LastInsertId()
	if err == nil {
		b.ID = id
	}
	return nil
}

// Update persists the mutable columns of a hand_book row (Java @Column
// readonly on pid/identity/name; keyed by id).
func (r *HandBookRepo) Update(ctx context.Context, b *HandBook) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE hand_book SET update_time=?, point=?, book_details=?, reward_lv=?, suits=? WHERE id=?",
		nullTime(time.Now()), b.Point, b.BookDetailsJSON, b.RewardLv, b.SuitsJSON, b.ID)
	return err
}

// ---------- evil ----------

// Evil mirrors the `evil` table (Java module.evil.model.Evil).
type Evil struct {
	ID       int64
	Pid      int64
	Identity int32
	Level    int32
	Fragment int64
}

// EvilRepo provides CRUD for evil rows (OneToManyService).
type EvilRepo struct{ db *sql.DB }

func NewEvilRepo(db *sql.DB) *EvilRepo { return &EvilRepo{db: db} }

const evilColumns = "id, pid, COALESCE(identity,0), COALESCE(level,0), COALESCE(fragment,0)"

func scanEvil(sc rowScanner) (*Evil, error) {
	e := &Evil{}
	if err := sc.Scan(&e.ID, &e.Pid, &e.Identity, &e.Level, &e.Fragment); err != nil {
		return nil, err
	}
	return e, nil
}

// GetByPidAndIdentity returns the evil of (pid, identity) or (nil, nil).
func (r *EvilRepo) GetByPidAndIdentity(ctx context.Context, pid int64, identity int32) (*Evil, error) {
	e, err := scanEvil(r.db.QueryRowContext(ctx, "SELECT "+evilColumns+" FROM evil WHERE pid = ? AND identity = ? LIMIT 1", pid, identity))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return e, nil
}

// ListByPid returns all evil rows of a player ordered by id.
func (r *EvilRepo) ListByPid(ctx context.Context, pid int64) ([]*Evil, error) {
	rows, err := r.db.QueryContext(ctx, "SELECT "+evilColumns+" FROM evil WHERE pid = ? ORDER BY id", pid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*Evil
	for rows.Next() {
		e, err := scanEvil(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// Insert inserts an evil row and fills ID.
func (r *EvilRepo) Insert(ctx context.Context, e *Evil) error {
	now := time.Now()
	res, err := r.db.ExecContext(ctx,
		"INSERT INTO evil (insert_time, update_time, pid, identity, level, fragment) VALUES (?,?,?,?,?,?)",
		nullTime(now), nullTime(now), e.Pid, e.Identity, e.Level, e.Fragment)
	if err != nil {
		return err
	}
	if id, err := res.LastInsertId(); err == nil {
		e.ID = id
	}
	return nil
}

// Update persists the mutable fields of an evil row.
func (r *EvilRepo) Update(ctx context.Context, e *Evil) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE evil SET update_time=?, level=?, fragment=? WHERE id=?",
		nullTime(time.Now()), e.Level, e.Fragment, e.ID)
	return err
}

// ---------- evil_furnace ----------

// EvilFurnace mirrors the `evil_furnace` table (Java
// module.evil.model.EvilFurnace). RefineDetailJSON is the JSON list of
// RefineEvilData{identity,startTime,endTime}.
type EvilFurnace struct {
	Pid              int64
	SpeedUpTime      int64
	RefineDetailJSON string
}

// EvilFurnaceRepo provides CRUD for the evil_furnace table (OneToOneService).
type EvilFurnaceRepo struct{ db *sql.DB }

func NewEvilFurnaceRepo(db *sql.DB) *EvilFurnaceRepo { return &EvilFurnaceRepo{db: db} }

// Get returns the evil_furnace row of a player or (nil, nil).
func (r *EvilFurnaceRepo) Get(ctx context.Context, pid int64) (*EvilFurnace, error) {
	f := &EvilFurnace{}
	err := r.db.QueryRowContext(ctx,
		"SELECT pid, COALESCE(speed_up_time,0), COALESCE(refine_detail,'[]') FROM evil_furnace WHERE pid = ? LIMIT 1", pid).
		Scan(&f.Pid, &f.SpeedUpTime, &f.RefineDetailJSON)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return f, nil
}

// Insert inserts an evil_furnace row.
func (r *EvilFurnaceRepo) Insert(ctx context.Context, f *EvilFurnace) error {
	now := time.Now()
	if f.RefineDetailJSON == "" {
		f.RefineDetailJSON = "[]"
	}
	_, err := r.db.ExecContext(ctx,
		"INSERT INTO evil_furnace (insert_time, update_time, pid, speed_up_time, refine_detail) VALUES (?,?,?,?,?)",
		nullTime(now), nullTime(now), f.Pid, f.SpeedUpTime, f.RefineDetailJSON)
	return err
}

// Update persists the mutable fields of an evil_furnace row.
func (r *EvilFurnaceRepo) Update(ctx context.Context, f *EvilFurnace) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE evil_furnace SET update_time=?, speed_up_time=?, refine_detail=? WHERE pid=?",
		nullTime(time.Now()), f.SpeedUpTime, f.RefineDetailJSON, f.Pid)
	return err
}

// ---------- equip ----------

// Equip mirrors the `equip` table (Java module.equip.model.Equip). SubAttrsJSON
// is the JSON list of EquipAttr{id, attrId, value}.
type Equip struct {
	ID           int64
	Pid          int64
	Identity     int32
	Name         string
	Wear         bool
	Lock         bool
	Appraise     bool
	Score        int64
	SubAttrsJSON string
}

// EquipRepo provides CRUD for the equip table (OneToManyService).
type EquipRepo struct{ db *sql.DB }

func NewEquipRepo(db *sql.DB) *EquipRepo { return &EquipRepo{db: db} }

const equipColumns = "id, pid, identity, COALESCE(name,''), COALESCE(wear,'false'), COALESCE(`lock`,'false'), COALESCE(appraise,'false'), COALESCE(score,0), COALESCE(sub_attrs,'[]')"

func scanEquip(sc rowScanner) (*Equip, error) {
	e := &Equip{}
	var wear, lock, appraise string
	if err := sc.Scan(&e.ID, &e.Pid, &e.Identity, &e.Name, &wear, &lock, &appraise, &e.Score, &e.SubAttrsJSON); err != nil {
		return nil, err
	}
	e.Wear = parseBool(wear)
	e.Lock = parseBool(lock)
	e.Appraise = parseBool(appraise)
	return e, nil
}

// GetByPidAndID returns the equip of (pid, id) or (nil, nil) (Java
// repository().getByKeys(pid, id)).
func (r *EquipRepo) GetByPidAndID(ctx context.Context, pid, id int64) (*Equip, error) {
	e, err := scanEquip(r.db.QueryRowContext(ctx, "SELECT "+equipColumns+" FROM equip WHERE pid = ? AND id = ? LIMIT 1", pid, id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return e, nil
}

// ListByPid returns all equips of a player ordered by id.
func (r *EquipRepo) ListByPid(ctx context.Context, pid int64) ([]*Equip, error) {
	rows, err := r.db.QueryContext(ctx, "SELECT "+equipColumns+" FROM equip WHERE pid = ? ORDER BY id", pid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*Equip
	for rows.Next() {
		e, err := scanEquip(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// Insert inserts an equip row and fills e.ID.
func (r *EquipRepo) Insert(ctx context.Context, e *Equip) error {
	now := time.Now()
	res, err := r.db.ExecContext(ctx, `INSERT INTO equip
		(insert_time, update_time, pid, identity, name, wear, `+"`lock`"+`, appraise, score, sub_attrs)
		VALUES (?,?,?,?,?,?,?,?,?,?)`,
		nullTime(now), nullTime(now), e.Pid, e.Identity, e.Name, boolStr(e.Wear), boolStr(e.Lock), boolStr(e.Appraise), e.Score, e.SubAttrsJSON)
	if err != nil {
		return err
	}
	if id, err := res.LastInsertId(); err == nil {
		e.ID = id
	}
	return nil
}

// Update persists the mutable fields of an equip row.
func (r *EquipRepo) Update(ctx context.Context, e *Equip) error {
	_, err := r.db.ExecContext(ctx, `UPDATE equip SET
		update_time=?, wear=?, `+"`lock`"+`=?, appraise=?, score=?, sub_attrs=? WHERE id=?`,
		nullTime(time.Now()), boolStr(e.Wear), boolStr(e.Lock), boolStr(e.Appraise), e.Score, e.SubAttrsJSON, e.ID)
	return err
}

// Delete deletes one equip row by id.
func (r *EquipRepo) Delete(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM equip WHERE id = ?", id)
	return err
}

// ---------- equip_wear ----------

// EquipWear mirrors the `equip_wear` table (Java module.equip.model.EquipWear):
// WearingJSON is the JSON map slot -> equip id.
type EquipWear struct {
	Pid         int64
	WearingJSON string
}

// EquipWearRepo provides CRUD for the equip_wear table.
type EquipWearRepo struct{ db *sql.DB }

func NewEquipWearRepo(db *sql.DB) *EquipWearRepo { return &EquipWearRepo{db: db} }

// Get returns the row of a player or (nil, nil).
func (r *EquipWearRepo) Get(ctx context.Context, pid int64) (*EquipWear, error) {
	w := &EquipWear{}
	err := r.db.QueryRowContext(ctx, "SELECT pid, COALESCE(wearing,'{}') FROM equip_wear WHERE pid = ? LIMIT 1", pid).
		Scan(&w.Pid, &w.WearingJSON)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return w, nil
}

// Insert inserts an equip_wear row.
func (r *EquipWearRepo) Insert(ctx context.Context, w *EquipWear) error {
	now := time.Now()
	_, err := r.db.ExecContext(ctx, "INSERT INTO equip_wear (insert_time, update_time, pid, wearing) VALUES (?,?,?,?)",
		nullTime(now), nullTime(now), w.Pid, w.WearingJSON)
	return err
}

// Update persists wearing of an equip_wear row.
func (r *EquipWearRepo) Update(ctx context.Context, w *EquipWear) error {
	_, err := r.db.ExecContext(ctx, "UPDATE equip_wear SET update_time=?, wearing=? WHERE pid=?",
		nullTime(time.Now()), w.WearingJSON, w.Pid)
	return err
}

// ---------- equip_log (x1_4_log.equip_log_YYYYMM) ----------

// EquipLog mirrors pojo.xiugou.x1.pojo.log.equip.EquipLog.
type EquipLog struct {
	InstanceID    int64
	InstanceData  string
	OwnerID       int64
	OwnerName     string
	ThingID       int32
	ThingName     string
	Delta         int64
	Curr          int64
	GameCause     int32
	GameCauseText string
	Time          time.Time
	Remark        string
}

// EquipLogRepo inserts equip_log_YYYYMM rows into the log database.
type EquipLogRepo struct {
	db *sql.DB
}

func NewEquipLogRepo(db *sql.DB) *EquipLogRepo {
	if db == nil {
		return nil
	}
	return &EquipLogRepo{db: db}
}

// Insert writes logs into the monthly table of log.Time (created on demand).
func (r *EquipLogRepo) Insert(ctx context.Context, logs []EquipLog) error {
	if r == nil || r.db == nil || len(logs) == 0 {
		return nil
	}
	table := "equip_log_" + logs[0].Time.Format("200601")
	if err := r.insertRows(ctx, table, logs); err != nil {
		if !IsNoSuchTable(err) {
			return err
		}
		if cerr := r.createTable(ctx, table); cerr != nil {
			return cerr
		}
		return r.insertRows(ctx, table, logs)
	}
	return nil
}

func (r *EquipLogRepo) insertRows(ctx context.Context, table string, logs []EquipLog) error {
	now := time.Now()
	for i := range logs {
		l := &logs[i]
		_, err := r.db.ExecContext(ctx, `INSERT INTO `+table+`
			(insert_time, update_time, instance_id, instance_data, owner_id, owner_name, thing_id, thing_name,
			 delta, curr, game_cause, game_cause_text, time, remark)
			VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
			nullTime(now), nullTime(now), l.InstanceID, l.InstanceData, l.OwnerID, l.OwnerName, l.ThingID, l.ThingName,
			l.Delta, l.Curr, l.GameCause, l.GameCauseText, nullTime(l.Time), l.Remark)
		if err != nil {
			return err
		}
	}
	return nil
}

func (r *EquipLogRepo) createTable(ctx context.Context, table string) error {
	_, err := r.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS `+table+` (
		insert_time datetime DEFAULT NULL COMMENT '插入时间',
		update_time datetime DEFAULT NULL COMMENT '更新时间',
		instance_id bigint DEFAULT '0' COMMENT '实物的ID',
		instance_data text COMMENT '实物的数据',
		id bigint NOT NULL AUTO_INCREMENT COMMENT '日志ID',
		owner_id bigint DEFAULT '0' COMMENT '持有者ID',
		owner_name varchar(255) DEFAULT '' COMMENT '持有者名字',
		thing_id int DEFAULT '0' COMMENT '物品标识',
		thing_name varchar(255) DEFAULT '' COMMENT '物品名称',
		delta bigint DEFAULT '0' COMMENT '变化量',
		curr bigint DEFAULT '0' COMMENT '变化后的当前量',
		game_cause int DEFAULT '0' COMMENT '游戏事件',
		game_cause_text varchar(255) DEFAULT '' COMMENT '游戏事件',
		time datetime DEFAULT NULL COMMENT '发生时间',
		remark varchar(255) DEFAULT '' COMMENT '备注信息',
		PRIMARY KEY (id)
	) ENGINE=InnoDB AUTO_INCREMENT=400000001 DEFAULT CHARSET=utf8mb4 COMMENT='装备日志表'`)
	return err
}

// ---------- hero_fighting_log (x1_4_log.hero_fighting_log_YYYYMM) ----------

// HeroFightingLog mirrors pojo.xiugou.x1.pojo.log.hero.HeroFightingLog
// (NumberThingLog + hero_id). Java HeroLogger does not set ownerName, so the
// column is inserted as NULL when OwnerName is empty.
type HeroFightingLog struct {
	HeroID        int64
	OwnerID       int64
	OwnerName     string
	ThingID       int32
	ThingName     string
	Delta         int64
	Curr          int64
	GameCause     int32
	GameCauseText string
	Time          time.Time
	Remark        string
}

// HeroFightingLogRepo inserts hero_fighting_log_YYYYMM rows into the log
// database.
type HeroFightingLogRepo struct {
	db *sql.DB
}

func NewHeroFightingLogRepo(db *sql.DB) *HeroFightingLogRepo {
	if db == nil {
		return nil
	}
	return &HeroFightingLogRepo{db: db}
}

// Insert writes logs into the monthly table of log.Time (created on demand).
func (r *HeroFightingLogRepo) Insert(ctx context.Context, logs []HeroFightingLog) error {
	if r == nil || r.db == nil || len(logs) == 0 {
		return nil
	}
	table := "hero_fighting_log_" + logs[0].Time.Format("200601")
	if err := r.insertRows(ctx, table, logs); err != nil {
		if !IsNoSuchTable(err) {
			return err
		}
		if cerr := r.createTable(ctx, table); cerr != nil {
			return cerr
		}
		return r.insertRows(ctx, table, logs)
	}
	return nil
}

func (r *HeroFightingLogRepo) insertRows(ctx context.Context, table string, logs []HeroFightingLog) error {
	now := time.Now()
	for i := range logs {
		l := &logs[i]
		var ownerName any
		if l.OwnerName != "" {
			ownerName = l.OwnerName
		}
		_, err := r.db.ExecContext(ctx, `INSERT INTO `+table+`
			(insert_time, update_time, hero_id, owner_id, owner_name, thing_id, thing_name,
			 delta, curr, game_cause, game_cause_text, time, remark)
			VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?)`,
			nullTime(now), nullTime(now), l.HeroID, l.OwnerID, ownerName, l.ThingID, l.ThingName,
			l.Delta, l.Curr, l.GameCause, l.GameCauseText, nullTime(l.Time), l.Remark)
		if err != nil {
			return err
		}
	}
	return nil
}

func (r *HeroFightingLogRepo) createTable(ctx context.Context, table string) error {
	_, err := r.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS `+table+` (
		insert_time datetime DEFAULT NULL COMMENT '插入时间',
		update_time datetime DEFAULT NULL COMMENT '更新时间',
		hero_id bigint DEFAULT '0' COMMENT '英雄ID',
		id bigint NOT NULL AUTO_INCREMENT COMMENT '日志ID',
		owner_id bigint DEFAULT '0' COMMENT '持有者ID',
		owner_name varchar(255) DEFAULT '' COMMENT '持有者名字',
		thing_id int DEFAULT '0' COMMENT '物品标识',
		thing_name varchar(255) DEFAULT '' COMMENT '物品名称',
		delta bigint DEFAULT '0' COMMENT '变化量',
		curr bigint DEFAULT '0' COMMENT '变化后的当前量',
		game_cause int DEFAULT '0' COMMENT '游戏事件',
		game_cause_text varchar(255) DEFAULT '' COMMENT '游戏事件',
		time datetime DEFAULT NULL COMMENT '发生时间',
		remark varchar(255) DEFAULT '' COMMENT '备注信息',
		PRIMARY KEY (id)
	) ENGINE=InnoDB AUTO_INCREMENT=400000001 DEFAULT CHARSET=utf8mb4 COMMENT='英雄战力变化日志表'`)
	return err
}

// ---------- p1005_xian_shi_li_bao / p1005_xslb_player ----------

// XianShiLiBao mirrors the `p1005_xian_shi_li_bao` table (Java
// module.promotions.p1005xianshilibao.model.XianShiLiBao).
type XianShiLiBao struct {
	ID      int64
	Pid     int64
	GiftID  int32
	Buy     bool
	EndTime time.Time
}

// XianShiLiBaoRepo provides CRUD for the p1005_xian_shi_li_bao table.
type XianShiLiBaoRepo struct{ db *sql.DB }

func NewXianShiLiBaoRepo(db *sql.DB) *XianShiLiBaoRepo { return &XianShiLiBaoRepo{db: db} }

// ListByPid returns all gift rows of a player ordered by id (insert order).
func (r *XianShiLiBaoRepo) ListByPid(ctx context.Context, pid int64) ([]*XianShiLiBao, error) {
	rows, err := r.db.QueryContext(ctx,
		"SELECT id, pid, gift_id, COALESCE(buy,'false'), end_time FROM p1005_xian_shi_li_bao WHERE pid = ? ORDER BY id", pid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*XianShiLiBao
	for rows.Next() {
		g := &XianShiLiBao{}
		var buy string
		var end sql.NullTime
		if err := rows.Scan(&g.ID, &g.Pid, &g.GiftID, &buy, &end); err != nil {
			return nil, err
		}
		g.Buy = parseBool(buy)
		g.EndTime = timeVal(end)
		out = append(out, g)
	}
	return out, rows.Err()
}

// Insert inserts gift rows, filling each row's ID.
func (r *XianShiLiBaoRepo) Insert(ctx context.Context, list []*XianShiLiBao) error {
	now := time.Now()
	for _, g := range list {
		res, err := r.db.ExecContext(ctx,
			"INSERT INTO p1005_xian_shi_li_bao (insert_time, update_time, pid, gift_id, buy, end_time) VALUES (?,?,?,?,?,?)",
			nullTime(now), nullTime(now), g.Pid, g.GiftID, boolStr(g.Buy), nullTime(g.EndTime))
		if err != nil {
			return err
		}
		if id, err := res.LastInsertId(); err == nil {
			g.ID = id
		}
	}
	return nil
}

// DeleteIDs deletes gift rows by id.
func (r *XianShiLiBaoRepo) DeleteIDs(ctx context.Context, ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	placeholders := "?"
	for i := 1; i < len(ids); i++ {
		placeholders += ",?"
	}
	args := make([]any, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	_, err := r.db.ExecContext(ctx, "DELETE FROM p1005_xian_shi_li_bao WHERE id IN ("+placeholders+")", args...)
	return err
}

// Update persists the mutable fields (buy) of a gift row.
func (r *XianShiLiBaoRepo) Update(ctx context.Context, g *XianShiLiBao) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE p1005_xian_shi_li_bao SET update_time=?, buy=? WHERE id=?",
		nullTime(time.Now()), boolStr(g.Buy), g.ID)
	return err
}

// XianShiLiBaoPlayer mirrors the `p1005_xslb_player` table (Java
// XianShiLiBaoPlayer). The two limits columns are JSON maps of int -> int.
type XianShiLiBaoPlayer struct {
	Pid             int64
	DailyLimitsJSON string
	DailyTime       time.Time
	LifeLimitsJSON  string
}

// XianShiLiBaoPlayerRepo provides CRUD for the p1005_xslb_player table.
type XianShiLiBaoPlayerRepo struct{ db *sql.DB }

func NewXianShiLiBaoPlayerRepo(db *sql.DB) *XianShiLiBaoPlayerRepo {
	return &XianShiLiBaoPlayerRepo{db: db}
}

// Get returns the row of a player or (nil, nil).
func (r *XianShiLiBaoPlayerRepo) Get(ctx context.Context, pid int64) (*XianShiLiBaoPlayer, error) {
	p := &XianShiLiBaoPlayer{}
	var daily sql.NullTime
	err := r.db.QueryRowContext(ctx,
		"SELECT pid, COALESCE(daily_limits,''), daily_time, COALESCE(life_limits,'') FROM p1005_xslb_player WHERE pid = ? LIMIT 1", pid).
		Scan(&p.Pid, &p.DailyLimitsJSON, &daily, &p.LifeLimitsJSON)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	p.DailyTime = timeVal(daily)
	return p, nil
}

// Insert inserts a p1005_xslb_player row.
func (r *XianShiLiBaoPlayerRepo) Insert(ctx context.Context, p *XianShiLiBaoPlayer) error {
	now := time.Now()
	_, err := r.db.ExecContext(ctx,
		"INSERT INTO p1005_xslb_player (insert_time, update_time, pid, daily_limits, daily_time, life_limits) VALUES (?,?,?,?,?,?)",
		nullTime(now), nullTime(now), p.Pid, p.DailyLimitsJSON, nullTime(p.DailyTime), p.LifeLimitsJSON)
	return err
}

// Update persists a p1005_xslb_player row.
func (r *XianShiLiBaoPlayerRepo) Update(ctx context.Context, p *XianShiLiBaoPlayer) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE p1005_xslb_player SET update_time=?, daily_limits=?, daily_time=?, life_limits=? WHERE pid=?",
		nullTime(time.Now()), p.DailyLimitsJSON, nullTime(p.DailyTime), p.LifeLimitsJSON, p.Pid)
	return err
}

// ---------- player_detail ----------

// PlayerDetail mirrors the `player_detail` table (Java
// module.player.model.PlayerDetail). ChatCdsJSON is the JSON object of
// chat-channel cooldown timestamps (Map<Integer, Long>).
type PlayerDetail struct {
	Pid         int64
	ChatCdsJSON string
}

// PlayerDetailRepo provides CRUD for the player_detail table.
type PlayerDetailRepo struct{ db *sql.DB }

func NewPlayerDetailRepo(db *sql.DB) *PlayerDetailRepo { return &PlayerDetailRepo{db: db} }

// Get returns the row of a player or (nil, nil).
func (r *PlayerDetailRepo) Get(ctx context.Context, pid int64) (*PlayerDetail, error) {
	d := &PlayerDetail{}
	err := r.db.QueryRowContext(ctx,
		"SELECT pid, COALESCE(chat_cds,'') FROM player_detail WHERE pid = ? LIMIT 1", pid).
		Scan(&d.Pid, &d.ChatCdsJSON)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return d, nil
}

// Insert inserts a player_detail row.
func (r *PlayerDetailRepo) Insert(ctx context.Context, d *PlayerDetail) error {
	now := time.Now()
	_, err := r.db.ExecContext(ctx,
		"INSERT INTO player_detail (insert_time, update_time, pid, chat_cds) VALUES (?,?,?,?)",
		nullTime(now), nullTime(now), d.Pid, d.ChatCdsJSON)
	return err
}

// Update persists the mutable fields (chat_cds) of a player_detail row.
func (r *PlayerDetailRepo) Update(ctx context.Context, d *PlayerDetail) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE player_detail SET update_time=?, chat_cds=? WHERE pid=?",
		nullTime(time.Now()), d.ChatCdsJSON, d.Pid)
	return err
}

// ---------- login_sign ----------

// LoginSign mirrors the `login_sign` table (Java
// module.loginsign.model.LoginSign).
type LoginSign struct {
	Pid             int64
	LoginDay        int32
	SignDay         int32
	TakeSignReward  bool
	TakeLoginReward bool
	DailyTime       time.Time
}

// LoginSignRepo provides CRUD for the login_sign table.
type LoginSignRepo struct{ db *sql.DB }

func NewLoginSignRepo(db *sql.DB) *LoginSignRepo { return &LoginSignRepo{db: db} }

// Get returns the row of a player or (nil, nil).
func (r *LoginSignRepo) Get(ctx context.Context, pid int64) (*LoginSign, error) {
	ls := &LoginSign{}
	var takeSign, takeLogin string
	var daily sql.NullTime
	err := r.db.QueryRowContext(ctx,
		"SELECT pid, login_day, sign_day, COALESCE(take_sign_reward,'false'), COALESCE(take_login_reward,'false'), daily_time FROM login_sign WHERE pid = ? LIMIT 1", pid).
		Scan(&ls.Pid, &ls.LoginDay, &ls.SignDay, &takeSign, &takeLogin, &daily)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	ls.TakeSignReward = parseBool(takeSign)
	ls.TakeLoginReward = parseBool(takeLogin)
	ls.DailyTime = timeVal(daily)
	return ls, nil
}

// Insert inserts a login_sign row.
func (r *LoginSignRepo) Insert(ctx context.Context, ls *LoginSign) error {
	now := time.Now()
	_, err := r.db.ExecContext(ctx,
		"INSERT INTO login_sign (insert_time, update_time, pid, login_day, sign_day, take_sign_reward, take_login_reward, daily_time) VALUES (?,?,?,?,?,?,?,?)",
		nullTime(now), nullTime(now), ls.Pid, ls.LoginDay, ls.SignDay, boolStr(ls.TakeSignReward), boolStr(ls.TakeLoginReward), nullTime(ls.DailyTime))
	return err
}

// Update persists a login_sign row.
func (r *LoginSignRepo) Update(ctx context.Context, ls *LoginSign) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE login_sign SET update_time=?, login_day=?, sign_day=?, take_sign_reward=?, take_login_reward=?, daily_time=? WHERE pid=?",
		nullTime(time.Now()), ls.LoginDay, ls.SignDay, boolStr(ls.TakeSignReward), boolStr(ls.TakeLoginReward), nullTime(ls.DailyTime), ls.Pid)
	return err
}

// ---------- privilege_boost ----------

// PrivilegeBoost mirrors the `privilege_boost` table (Java
// module.vip.model.Vip, @Table privilege_boost). PrivilegeListJSON and
// VipGiftJSON are JSON arrays of int (Java List<Integer> columns).
type PrivilegeBoost struct {
	Pid               int64
	PrivilegeListJSON string
	VipGiftJSON       string
}

// PrivilegeBoostRepo provides CRUD for the privilege_boost table.
type PrivilegeBoostRepo struct{ db *sql.DB }

func NewPrivilegeBoostRepo(db *sql.DB) *PrivilegeBoostRepo { return &PrivilegeBoostRepo{db: db} }

// Get returns the row of a player or (nil, nil).
func (r *PrivilegeBoostRepo) Get(ctx context.Context, pid int64) (*PrivilegeBoost, error) {
	pb := &PrivilegeBoost{}
	err := r.db.QueryRowContext(ctx,
		"SELECT pid, COALESCE(privilege_list,''), COALESCE(vip_gift,'') FROM privilege_boost WHERE pid = ? LIMIT 1", pid).
		Scan(&pb.Pid, &pb.PrivilegeListJSON, &pb.VipGiftJSON)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return pb, nil
}

// Insert inserts a privilege_boost row.
func (r *PrivilegeBoostRepo) Insert(ctx context.Context, pb *PrivilegeBoost) error {
	now := time.Now()
	_, err := r.db.ExecContext(ctx,
		"INSERT INTO privilege_boost (insert_time, update_time, pid, privilege_list, vip_gift) VALUES (?,?,?,?,?)",
		nullTime(now), nullTime(now), pb.Pid, pb.PrivilegeListJSON, pb.VipGiftJSON)
	return err
}

// Update persists the mutable list columns of a privilege_boost row.
func (r *PrivilegeBoostRepo) Update(ctx context.Context, pb *PrivilegeBoost) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE privilege_boost SET update_time=?, privilege_list=?, vip_gift=? WHERE pid=?",
		nullTime(time.Now()), pb.PrivilegeListJSON, pb.VipGiftJSON, pb.Pid)
	return err
}
