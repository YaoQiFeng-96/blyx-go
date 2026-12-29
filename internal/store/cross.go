package store

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

// Cross-server tables (x1_cross_data).

// GameServer mirrors cross `game_server`.
type GameServer struct {
	ID            int32
	AvgFighting   int64
	OpenTime      time.Time
	Open          bool
	MergeToServer int32
}

type GameServerRepo struct{ db *sql.DB }

func NewGameServerRepo(db *sql.DB) *GameServerRepo { return &GameServerRepo{db: db} }

func (r *GameServerRepo) Get(ctx context.Context, id int32) (*GameServer, error) {
	g := &GameServer{}
	var open string
	var openTime sql.NullTime
	err := r.db.QueryRowContext(ctx, `SELECT id, COALESCE(avg_fighting,0), open_time, COALESCE(open,'false'), COALESCE(merge_to_server,0)
		FROM game_server WHERE id = ? LIMIT 1`, id).Scan(&g.ID, &g.AvgFighting, &openTime, &open, &g.MergeToServer)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	g.OpenTime = timeVal(openTime)
	g.Open = parseBool(open)
	return g, nil
}

func (r *GameServerRepo) Insert(ctx context.Context, g *GameServer) error {
	now := time.Now()
	_, err := r.db.ExecContext(ctx, `INSERT INTO game_server
		(insert_time, update_time, id, avg_fighting, open_time, open, merge_to_server)
		VALUES (?,?,?,?,?,?,?)`,
		nullTime(now), nullTime(now), g.ID, g.AvgFighting, nullTime(g.OpenTime), boolStr(g.Open), g.MergeToServer)
	return err
}

func (r *GameServerRepo) Update(ctx context.Context, g *GameServer) error {
	_, err := r.db.ExecContext(ctx, `UPDATE game_server SET
		update_time=?, avg_fighting=?, open_time=?, open=?, merge_to_server=? WHERE id=?`,
		nullTime(time.Now()), g.AvgFighting, nullTime(g.OpenTime), boolStr(g.Open), g.MergeToServer, g.ID)
	return err
}

// CrossGroup mirrors cross `cross_group`.
type CrossGroup struct {
	ID               int32
	ServersJSON      string
	MergeServersJSON string
}

type CrossGroupRepo struct{ db *sql.DB }

func NewCrossGroupRepo(db *sql.DB) *CrossGroupRepo { return &CrossGroupRepo{db: db} }

func (r *CrossGroupRepo) ListAll(ctx context.Context) ([]*CrossGroup, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, COALESCE(servers,'[]'), COALESCE(merge_servers,'[]') FROM cross_group ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*CrossGroup
	for rows.Next() {
		g := &CrossGroup{}
		if err := rows.Scan(&g.ID, &g.ServersJSON, &g.MergeServersJSON); err != nil {
			return nil, err
		}
		out = append(out, g)
	}
	return out, rows.Err()
}

func (r *CrossGroupRepo) Get(ctx context.Context, id int32) (*CrossGroup, error) {
	g := &CrossGroup{}
	err := r.db.QueryRowContext(ctx, `SELECT id, COALESCE(servers,'[]'), COALESCE(merge_servers,'[]')
		FROM cross_group WHERE id = ? LIMIT 1`, id).Scan(&g.ID, &g.ServersJSON, &g.MergeServersJSON)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return g, nil
}

func (r *CrossGroupRepo) Insert(ctx context.Context, g *CrossGroup) error {
	now := time.Now()
	_, err := r.db.ExecContext(ctx, `INSERT INTO cross_group
		(insert_time, update_time, id, servers, merge_servers) VALUES (?,?,?,?,?)`,
		nullTime(now), nullTime(now), g.ID, g.ServersJSON, g.MergeServersJSON)
	return err
}

func (r *CrossGroupRepo) Update(ctx context.Context, g *CrossGroup) error {
	_, err := r.db.ExecContext(ctx, `UPDATE cross_group SET update_time=?, servers=?, merge_servers=? WHERE id=?`,
		nullTime(time.Now()), g.ServersJSON, g.MergeServersJSON, g.ID)
	return err
}

// CrossGroupSystem mirrors cross `cross_group_system`.
type CrossGroupSystem struct {
	ID            int64
	NextGroupTime time.Time
}

type CrossGroupSystemRepo struct{ db *sql.DB }

func NewCrossGroupSystemRepo(db *sql.DB) *CrossGroupSystemRepo {
	return &CrossGroupSystemRepo{db: db}
}

func (r *CrossGroupSystemRepo) Get(ctx context.Context, id int64) (*CrossGroupSystem, error) {
	c := &CrossGroupSystem{}
	var t sql.NullTime
	err := r.db.QueryRowContext(ctx, `SELECT id, next_group_time FROM cross_group_system WHERE id = ? LIMIT 1`, id).
		Scan(&c.ID, &t)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	c.NextGroupTime = timeVal(t)
	return c, nil
}

func (r *CrossGroupSystemRepo) Insert(ctx context.Context, c *CrossGroupSystem) error {
	now := time.Now()
	_, err := r.db.ExecContext(ctx, `INSERT INTO cross_group_system
		(insert_time, update_time, id, next_group_time) VALUES (?,?,?,?)`,
		nullTime(now), nullTime(now), c.ID, nullTime(c.NextGroupTime))
	return err
}

func (r *CrossGroupSystemRepo) Update(ctx context.Context, c *CrossGroupSystem) error {
	_, err := r.db.ExecContext(ctx, `UPDATE cross_group_system SET update_time=?, next_group_time=? WHERE id=?`,
		nullTime(time.Now()), nullTime(c.NextGroupTime), c.ID)
	return err
}

// ArenaRanker mirrors cross `arena_ranker` (column typo cross_croup kept).
type ArenaRanker struct {
	ID             int64
	CrossGroup     int32
	Season         int32
	PlayerID       int64
	Nick           string
	ServerID       int32
	Score          int64
	DailyRank      int32
	SeasonRank     int32
	Robot          bool
	RobotNick      string
	RobotImage     int32
	RobotHead      int32
	RobotFighting  int64
	MonsterIDsJSON string
	HasFight       bool
	RobotCfg       int32
}

type ArenaRankerRepo struct{ db *sql.DB }

func NewArenaRankerRepo(db *sql.DB) *ArenaRankerRepo { return &ArenaRankerRepo{db: db} }

const arenaRankerColumns = `id, COALESCE(cross_croup,0), COALESCE(season,0), COALESCE(player_id,0),
	COALESCE(nick,''), COALESCE(server_id,0), COALESCE(score,0), COALESCE(daily_rank,0),
	COALESCE(season_rank,0), COALESCE(robot,'false'), COALESCE(robot_nick,''), COALESCE(robot_image,0),
	COALESCE(robot_head,0), COALESCE(robot_fighting,0), COALESCE(monster_ids,'[]'),
	COALESCE(has_fight,'false'), COALESCE(robot_cfg,0)`

func scanArenaRanker(sc rowScanner) (*ArenaRanker, error) {
	a := &ArenaRanker{}
	var robot, hasFight string
	if err := sc.Scan(&a.ID, &a.CrossGroup, &a.Season, &a.PlayerID, &a.Nick, &a.ServerID, &a.Score,
		&a.DailyRank, &a.SeasonRank, &robot, &a.RobotNick, &a.RobotImage, &a.RobotHead, &a.RobotFighting,
		&a.MonsterIDsJSON, &hasFight, &a.RobotCfg); err != nil {
		return nil, err
	}
	a.Robot = parseBool(robot)
	a.HasFight = parseBool(hasFight)
	if a.MonsterIDsJSON == "" {
		a.MonsterIDsJSON = "[]"
	}
	return a, nil
}

func (r *ArenaRankerRepo) Get(ctx context.Context, crossGroup, season int32, playerID int64) (*ArenaRanker, error) {
	a, err := scanArenaRanker(r.db.QueryRowContext(ctx,
		"SELECT "+arenaRankerColumns+" FROM arena_ranker WHERE cross_croup = ? AND season = ? AND player_id = ? LIMIT 1",
		crossGroup, season, playerID))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return a, nil
}

func (r *ArenaRankerRepo) ListByGroupSeason(ctx context.Context, crossGroup, season int32) ([]*ArenaRanker, error) {
	rows, err := r.db.QueryContext(ctx,
		"SELECT "+arenaRankerColumns+" FROM arena_ranker WHERE cross_croup = ? AND season = ? ORDER BY id",
		crossGroup, season)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*ArenaRanker
	for rows.Next() {
		a, err := scanArenaRanker(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (r *ArenaRankerRepo) Insert(ctx context.Context, a *ArenaRanker) error {
	now := time.Now()
	if a.MonsterIDsJSON == "" {
		a.MonsterIDsJSON = "[]"
	}
	res, err := r.db.ExecContext(ctx, `INSERT INTO arena_ranker
		(insert_time, update_time, cross_croup, season, player_id, nick, server_id, score, daily_rank,
		 season_rank, robot, robot_nick, robot_image, robot_head, robot_fighting, monster_ids, has_fight, robot_cfg)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		nullTime(now), nullTime(now), a.CrossGroup, a.Season, a.PlayerID, a.Nick, a.ServerID, a.Score,
		a.DailyRank, a.SeasonRank, boolStr(a.Robot), a.RobotNick, a.RobotImage, a.RobotHead, a.RobotFighting,
		a.MonsterIDsJSON, boolStr(a.HasFight), a.RobotCfg)
	if err != nil {
		return err
	}
	if id, err := res.LastInsertId(); err == nil {
		a.ID = id
	}
	return nil
}

// InsertAll inserts rows in one transaction (used by buildRobots).
func (r *ArenaRankerRepo) InsertAll(ctx context.Context, rows []*ArenaRanker) error {
	if len(rows) == 0 {
		return nil
	}
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	stmt, err := tx.PrepareContext(ctx, `INSERT INTO arena_ranker
		(insert_time, update_time, cross_croup, season, player_id, nick, server_id, score, daily_rank,
		 season_rank, robot, robot_nick, robot_image, robot_head, robot_fighting, monster_ids, has_fight, robot_cfg)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`)
	if err != nil {
		_ = tx.Rollback()
		return err
	}
	defer stmt.Close()
	now := time.Now()
	for _, a := range rows {
		if a.MonsterIDsJSON == "" {
			a.MonsterIDsJSON = "[]"
		}
		res, err := stmt.ExecContext(ctx, nullTime(now), nullTime(now), a.CrossGroup, a.Season, a.PlayerID,
			a.Nick, a.ServerID, a.Score, a.DailyRank, a.SeasonRank, boolStr(a.Robot), a.RobotNick,
			a.RobotImage, a.RobotHead, a.RobotFighting, a.MonsterIDsJSON, boolStr(a.HasFight), a.RobotCfg)
		if err != nil {
			_ = tx.Rollback()
			return err
		}
		if id, err := res.LastInsertId(); err == nil {
			a.ID = id
		}
	}
	return tx.Commit()
}

func (r *ArenaRankerRepo) Update(ctx context.Context, a *ArenaRanker) error {
	_, err := r.db.ExecContext(ctx, `UPDATE arena_ranker SET
		update_time=?, nick=?, server_id=?, score=?, daily_rank=?, season_rank=?, robot=?,
		robot_nick=?, robot_image=?, robot_head=?, robot_fighting=?, monster_ids=?, has_fight=?, robot_cfg=?
		WHERE id=?`,
		nullTime(time.Now()), a.Nick, a.ServerID, a.Score, a.DailyRank, a.SeasonRank, boolStr(a.Robot),
		a.RobotNick, a.RobotImage, a.RobotHead, a.RobotFighting, a.MonsterIDsJSON, boolStr(a.HasFight), a.RobotCfg, a.ID)
	return err
}

// ArenaSeason mirrors cross `arena_season` (id is the cross group id).
type ArenaSeason struct {
	ID       int32
	Season   int32
	TopsJSON string
}

type ArenaSeasonRepo struct{ db *sql.DB }

func NewArenaSeasonRepo(db *sql.DB) *ArenaSeasonRepo { return &ArenaSeasonRepo{db: db} }

func (r *ArenaSeasonRepo) ListAll(ctx context.Context) ([]*ArenaSeason, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, COALESCE(season,0), COALESCE(tops,'[]') FROM arena_season ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*ArenaSeason
	for rows.Next() {
		a := &ArenaSeason{}
		if err := rows.Scan(&a.ID, &a.Season, &a.TopsJSON); err != nil {
			return nil, err
		}
		if a.TopsJSON == "" {
			a.TopsJSON = "[]"
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (r *ArenaSeasonRepo) Get(ctx context.Context, id int32) (*ArenaSeason, error) {
	a := &ArenaSeason{}
	err := r.db.QueryRowContext(ctx, `SELECT id, COALESCE(season,0), COALESCE(tops,'[]') FROM arena_season WHERE id = ? LIMIT 1`, id).
		Scan(&a.ID, &a.Season, &a.TopsJSON)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if a.TopsJSON == "" {
		a.TopsJSON = "[]"
	}
	return a, nil
}

func (r *ArenaSeasonRepo) Insert(ctx context.Context, a *ArenaSeason) error {
	now := time.Now()
	if a.TopsJSON == "" {
		a.TopsJSON = "[]"
	}
	_, err := r.db.ExecContext(ctx, `INSERT INTO arena_season (insert_time, update_time, id, season, tops) VALUES (?,?,?,?,?)`,
		nullTime(now), nullTime(now), a.ID, a.Season, a.TopsJSON)
	return err
}

func (r *ArenaSeasonRepo) Update(ctx context.Context, a *ArenaSeason) error {
	_, err := r.db.ExecContext(ctx, `UPDATE arena_season SET update_time=?, season=?, tops=? WHERE id=?`,
		nullTime(time.Now()), a.Season, a.TopsJSON, a.ID)
	return err
}

// ArenaSystem mirrors cross `arena_system` (single row id=1).
type ArenaSystem struct {
	ID         int64
	SettleTime time.Time
	DailyTime  time.Time
}

type ArenaSystemRepo struct{ db *sql.DB }

func NewArenaSystemRepo(db *sql.DB) *ArenaSystemRepo { return &ArenaSystemRepo{db: db} }

func (r *ArenaSystemRepo) Get(ctx context.Context, id int64) (*ArenaSystem, error) {
	a := &ArenaSystem{}
	var settle, daily sql.NullTime
	err := r.db.QueryRowContext(ctx, `SELECT id, settle_time, daily_time FROM arena_system WHERE id = ? LIMIT 1`, id).
		Scan(&a.ID, &settle, &daily)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	a.SettleTime = timeVal(settle)
	a.DailyTime = timeVal(daily)
	return a, nil
}

func (r *ArenaSystemRepo) Insert(ctx context.Context, a *ArenaSystem) error {
	now := time.Now()
	_, err := r.db.ExecContext(ctx, `INSERT INTO arena_system (insert_time, update_time, id, settle_time, daily_time) VALUES (?,?,?,?,?)`,
		nullTime(now), nullTime(now), a.ID, nullTime(a.SettleTime), nullTime(a.DailyTime))
	return err
}

func (r *ArenaSystemRepo) Update(ctx context.Context, a *ArenaSystem) error {
	_, err := r.db.ExecContext(ctx, `UPDATE arena_system SET update_time=?, settle_time=?, daily_time=? WHERE id=?`,
		nullTime(time.Now()), nullTime(a.SettleTime), nullTime(a.DailyTime), a.ID)
	return err
}

// ChatCross mirrors cross `chat_cross`.
type ChatCross struct {
	ID           int64
	SpeakerID    int64
	SpeakerNick  string
	Head         string
	Sex          int32
	Content      string
	OriContent   string
	Doubt        bool
	Level        int32
	VipLevel     int32
	GroupID      int32
	GameServerID int32
	InsertTime   time.Time
}

type ChatCrossRepo struct{ db *sql.DB }

func NewChatCrossRepo(db *sql.DB) *ChatCrossRepo { return &ChatCrossRepo{db: db} }

func (r *ChatCrossRepo) Insert(ctx context.Context, c *ChatCross) error {
	now := time.Now().Truncate(time.Second)
	res, err := r.db.ExecContext(ctx, `INSERT INTO chat_cross
		(insert_time, update_time, speaker_id, speaker_nick, head, sex, content, ori_content, doubt, level, vip_level, group_id, game_server_id)
		VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		nullTime(now), nullTime(now), c.SpeakerID, c.SpeakerNick, c.Head, c.Sex, c.Content, c.OriContent,
		boolStr(c.Doubt), c.Level, c.VipLevel, c.GroupID, c.GameServerID)
	if err != nil {
		return err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	c.ID = id
	c.InsertTime = now
	return nil
}
