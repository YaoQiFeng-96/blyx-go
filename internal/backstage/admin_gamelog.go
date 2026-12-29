package backstage

import (
	"context"
	"database/sql"
	"net/http"
	"net/url"
	"strings"
	"time"
)

func registerAdminGamelog(s *Server) {
	s.registerAdminRoute("/gamelog/itemLogs.auth", "GameLogController", s.handleGamelogItem)
	s.registerAdminRoute("/gamelog/equipLogs.auth", "GameLogController", s.handleGamelogEquip)
	s.registerAdminRoute("/gamelog/goldLogs.auth", "GameLogController", s.handleGamelogGold)
	s.registerAdminRoute("/gamelog/diamondLogs.auth", "GameLogController", s.handleGamelogDiamond)
	s.registerAdminRoute("/gamelog/playerExpLogs.auth", "GameLogController", s.handleGamelogPlayerExp)
	s.registerAdminRoute("/gamelog/heroLogs.auth", "GameLogController", s.handleGamelogHero)
	s.registerAdminRoute("/gamelog/heroFightingLogs.auth", "GameLogController", s.handleGamelogHeroFighting)
	s.registerAdminRoute("/gamelog/meatLogs.auth", "GameLogController", s.handleGamelogMeat)
	s.registerAdminRoute("/gamelog/woodLogs.auth", "GameLogController", s.handleGamelogWood)
	s.registerAdminRoute("/gamelog/mineLogs.auth", "GameLogController", s.handleGamelogMine)
	s.registerAdminRoute("/gamelog/mailLogs.auth", "GameLogController", s.handleGamelogMail)
	s.registerAdminRoute("/gamelog/playerFightingLogs.auth", "GameLogController", s.handleGamelogPlayerFighting)
}

type gamelogQuery struct {
	ServerUID int
	StartTime int64
	EndTime   int64
	PlayerID  int64
	Cause     int
	Page      int
	Limit     int
}

func parseGamelogQuery(form url.Values) gamelogQuery {
	return gamelogQuery{
		ServerUID: formInt(form, "serverUid"),
		StartTime: formInt64(form, "startTime"),
		EndTime:   formInt64(form, "endTime"),
		PlayerID:  formInt64(form, "playerId"),
		Cause:     formInt(form, "cause"),
		Page:      formInt(form, "page"),
		Limit:     formInt(form, "limit"),
	}
}

// logTableNameAndWhere ports LogTableService.queryDatas up to the SQL where
// clause: month table from startTime (or now), owner_id/time/game_cause filters.
func logTableNameAndWhere(base string, q gamelogQuery, now time.Time) (string, string, []any) {
	ymSec := q.StartTime
	if ymSec <= 0 {
		ymSec = now.Unix()
	}
	yearMonth := formatMs(ymSec*1000, "200601")
	table := base + "_" + yearMonth
	conds := make([]string, 0, 4)
	args := make([]any, 0, 4)
	if q.PlayerID > 0 {
		conds = append(conds, "owner_id = ?")
		args = append(args, q.PlayerID)
	}
	if q.StartTime > 0 {
		conds = append(conds, "time >= ?")
		args = append(args, formatMs(q.StartTime*1000, "2006-01-02 15:04:05"))
	}
	if q.EndTime > 0 {
		conds = append(conds, "time <= ?")
		args = append(args, formatMs(q.EndTime*1000+millisPerDay, "2006-01-02 15:04:05"))
	}
	if q.Cause > 0 {
		conds = append(conds, "game_cause = ?")
		args = append(args, q.Cause)
	}
	where := ""
	if len(conds) > 0 {
		where = " WHERE " + strings.Join(conds, " AND ")
	}
	return table, where, args
}

func (s *Server) gamelogDBAndWhere(ctx context.Context, form url.Values) (*sql.DB, string, string, []any, *adminError) {
	q := parseGamelogQuery(form)
	if q.ServerUID <= 0 {
		return nil, "", "", nil, adminErr(tipsGameServerMiss, "未找到UID为%s的服务器信息", q.ServerUID)
	}
	sv, err := getServerByID(ctx, s.store.db, int32(q.ServerUID))
	if err != nil {
		return nil, "", "", nil, adminInternal("gamelog.server", err)
	}
	if sv == nil {
		return nil, "", "", nil, adminErr(tipsGameServerMiss, "未找到UID为%s的服务器信息", q.ServerUID)
	}
	ldb, err := s.logDBFor(ctx, int32(q.ServerUID))
	if err != nil {
		return nil, "", "", nil, adminInternal("gamelog.db", err)
	}
	if ldb == nil {
		return nil, "", "", nil, adminInternal("gamelog.db", sql.ErrConnDone)
	}
	return ldb, "", "", nil, nil
}

// ---- number thing log (most log types) ----

type gamelogThingScan func(sc interface{ Scan(dest ...any) error }) (any, error)

type numberThingLogJSON struct {
	InsertTime    *int64 `json:"insertTime"`
	UpdateTime    *int64 `json:"updateTime"`
	ID            int64  `json:"id"`
	OwnerID       int64  `json:"ownerId"`
	OwnerName     string `json:"ownerName"`
	ThingID       int32  `json:"thingId"`
	ThingName     string `json:"thingName"`
	Delta         int64  `json:"delta"`
	Curr          int64  `json:"curr"`
	GameCause     int32  `json:"gameCause"`
	GameCauseText string `json:"gameCauseText"`
	Time          *int64 `json:"time"`
	Remark        string `json:"remark"`
}

const numberThingLogCols = "insert_time, update_time, id, owner_id, COALESCE(owner_name,''), thing_id, COALESCE(thing_name,''), delta, curr, game_cause, COALESCE(game_cause_text,''), `time`, COALESCE(remark,'')"

func scanNumberThingLog(sc interface{ Scan(dest ...any) error }) (*numberThingLogJSON, error) {
	r := &numberThingLogJSON{}
	var it, ut, tm sql.NullTime
	if err := sc.Scan(&it, &ut, &r.ID, &r.OwnerID, &r.OwnerName, &r.ThingID, &r.ThingName, &r.Delta, &r.Curr, &r.GameCause, &r.GameCauseText, &tm, &r.Remark); err != nil {
		return nil, err
	}
	r.InsertTime, r.UpdateTime = msPtr(timeVal(it)), msPtr(timeVal(ut))
	r.Time = msPtr(timeVal(tm))
	return r, nil
}

func (s *Server) handleGamelogNumberThing(w http.ResponseWriter, r *http.Request, form url.Values, base string) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	q := parseGamelogQuery(form)
	if q.ServerUID <= 0 {
		return adminErr(tipsGameServerMiss, "未找到UID为%s的服务器信息", q.ServerUID)
	}
	sv, err := getServerByID(ctx, s.store.db, int32(q.ServerUID))
	if err != nil {
		return adminInternal("gamelog.server", err)
	}
	if sv == nil {
		return adminErr(tipsGameServerMiss, "未找到UID为%s的服务器信息", q.ServerUID)
	}
	ldb, err := s.logDBFor(ctx, int32(q.ServerUID))
	if err != nil {
		return adminInternal("gamelog.db", err)
	}
	if ldb == nil {
		return adminInternal("gamelog.db", sql.ErrConnDone)
	}
	table, where, args := logTableNameAndWhere(base, q, time.Now())
	var count int64
	if err := ldb.QueryRowContext(ctx, "SELECT COUNT(*) FROM "+table+where, args...).Scan(&count); err != nil {
		return adminInternal("gamelog.count", err)
	}
	page, pageSize := q.Page, q.Limit
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 50
	}
	qargs := append(append([]any{}, args...), (page-1)*pageSize, pageSize)
	rows, err := ldb.QueryContext(ctx, "SELECT "+numberThingLogCols+" FROM "+table+where+" ORDER BY id DESC LIMIT ?, ?", qargs...)
	if err != nil {
		return adminInternal("gamelog.query", err)
	}
	defer rows.Close()
	out := make([]*numberThingLogJSON, 0)
	for rows.Next() {
		row, err := scanNumberThingLog(rows)
		if err != nil {
			return adminInternal("gamelog.scan", err)
		}
		out = append(out, row)
	}
	if err := rows.Err(); err != nil {
		return adminInternal("gamelog.rows", err)
	}
	writeAdminOK(w, pageDataJSON{Count: count, Data: out})
	return nil
}

func (s *Server) handleGamelogItem(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	return s.handleGamelogNumberThing(w, r, form, "item_log")
}
func (s *Server) handleGamelogGold(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	return s.handleGamelogNumberThing(w, r, form, "gold_log")
}
func (s *Server) handleGamelogDiamond(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	return s.handleGamelogNumberThing(w, r, form, "diamond_log")
}
func (s *Server) handleGamelogHero(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	return s.handleGamelogNumberThing(w, r, form, "hero_log")
}
func (s *Server) handleGamelogMeat(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	return s.handleGamelogNumberThing(w, r, form, "meat_log")
}
func (s *Server) handleGamelogWood(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	return s.handleGamelogNumberThing(w, r, form, "wood_log")
}
func (s *Server) handleGamelogMine(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	return s.handleGamelogNumberThing(w, r, form, "mine_log")
}
func (s *Server) handleGamelogPlayerFighting(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	return s.handleGamelogNumberThing(w, r, form, "player_fighting_log")
}

// ---- equip log ----

type equipLogJSON struct {
	numberThingLogJSON
	InstanceID   int64  `json:"instanceId"`
	InstanceData string `json:"instanceData"`
}

const equipLogCols = "insert_time, update_time, instance_id, COALESCE(instance_data,''), id, owner_id, COALESCE(owner_name,''), thing_id, COALESCE(thing_name,''), delta, curr, game_cause, COALESCE(game_cause_text,''), `time`, COALESCE(remark,'')"

func (s *Server) handleGamelogEquip(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	q := parseGamelogQuery(form)
	if q.ServerUID <= 0 {
		return adminErr(tipsGameServerMiss, "未找到UID为%s的服务器信息", q.ServerUID)
	}
	sv, err := getServerByID(ctx, s.store.db, int32(q.ServerUID))
	if err != nil {
		return adminInternal("gamelog.server", err)
	}
	if sv == nil {
		return adminErr(tipsGameServerMiss, "未找到UID为%s的服务器信息", q.ServerUID)
	}
	ldb, err := s.logDBFor(ctx, int32(q.ServerUID))
	if err != nil {
		return adminInternal("gamelog.db", err)
	}
	if ldb == nil {
		return adminInternal("gamelog.db", sql.ErrConnDone)
	}
	table, where, args := logTableNameAndWhere("equip_log", q, time.Now())
	var count int64
	if err := ldb.QueryRowContext(ctx, "SELECT COUNT(*) FROM "+table+where, args...).Scan(&count); err != nil {
		return adminInternal("gamelog.count", err)
	}
	page, pageSize := q.Page, q.Limit
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 50
	}
	qargs := append(append([]any{}, args...), (page-1)*pageSize, pageSize)
	rows, err := ldb.QueryContext(ctx, "SELECT "+equipLogCols+" FROM "+table+where+" ORDER BY id DESC LIMIT ?, ?", qargs...)
	if err != nil {
		return adminInternal("gamelog.query", err)
	}
	defer rows.Close()
	out := make([]*equipLogJSON, 0)
	for rows.Next() {
		e := &equipLogJSON{}
		var it, ut, tm sql.NullTime
		if err := rows.Scan(&it, &ut, &e.InstanceID, &e.InstanceData, &e.ID, &e.OwnerID, &e.OwnerName, &e.ThingID, &e.ThingName, &e.Delta, &e.Curr, &e.GameCause, &e.GameCauseText, &tm, &e.Remark); err != nil {
			return adminInternal("gamelog.scan", err)
		}
		e.InsertTime, e.UpdateTime = msPtr(timeVal(it)), msPtr(timeVal(ut))
		e.Time = msPtr(timeVal(tm))
		out = append(out, e)
	}
	if err := rows.Err(); err != nil {
		return adminInternal("gamelog.rows", err)
	}
	writeAdminOK(w, pageDataJSON{Count: count, Data: out})
	return nil
}

// ---- player exp log ----

type playerExpLogJSON struct {
	numberThingLogJSON
	OldLevel  int32 `json:"oldLevel"`
	CurrLevel int32 `json:"currLevel"`
}

const playerExpLogCols = "insert_time, update_time, old_level, curr_level, id, owner_id, COALESCE(owner_name,''), thing_id, COALESCE(thing_name,''), delta, curr, game_cause, COALESCE(game_cause_text,''), `time`, COALESCE(remark,'')"

func (s *Server) handleGamelogPlayerExp(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	q := parseGamelogQuery(form)
	if q.ServerUID <= 0 {
		return adminErr(tipsGameServerMiss, "未找到UID为%s的服务器信息", q.ServerUID)
	}
	sv, err := getServerByID(ctx, s.store.db, int32(q.ServerUID))
	if err != nil {
		return adminInternal("gamelog.server", err)
	}
	if sv == nil {
		return adminErr(tipsGameServerMiss, "未找到UID为%s的服务器信息", q.ServerUID)
	}
	ldb, err := s.logDBFor(ctx, int32(q.ServerUID))
	if err != nil {
		return adminInternal("gamelog.db", err)
	}
	if ldb == nil {
		return adminInternal("gamelog.db", sql.ErrConnDone)
	}
	table, where, args := logTableNameAndWhere("player_exp_log", q, time.Now())
	var count int64
	if err := ldb.QueryRowContext(ctx, "SELECT COUNT(*) FROM "+table+where, args...).Scan(&count); err != nil {
		return adminInternal("gamelog.count", err)
	}
	page, pageSize := q.Page, q.Limit
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 50
	}
	qargs := append(append([]any{}, args...), (page-1)*pageSize, pageSize)
	rows, err := ldb.QueryContext(ctx, "SELECT "+playerExpLogCols+" FROM "+table+where+" ORDER BY id DESC LIMIT ?, ?", qargs...)
	if err != nil {
		return adminInternal("gamelog.query", err)
	}
	defer rows.Close()
	out := make([]*playerExpLogJSON, 0)
	for rows.Next() {
		e := &playerExpLogJSON{}
		var it, ut, tm sql.NullTime
		if err := rows.Scan(&it, &ut, &e.OldLevel, &e.CurrLevel, &e.ID, &e.OwnerID, &e.OwnerName, &e.ThingID, &e.ThingName, &e.Delta, &e.Curr, &e.GameCause, &e.GameCauseText, &tm, &e.Remark); err != nil {
			return adminInternal("gamelog.scan", err)
		}
		e.InsertTime, e.UpdateTime = msPtr(timeVal(it)), msPtr(timeVal(ut))
		e.Time = msPtr(timeVal(tm))
		out = append(out, e)
	}
	if err := rows.Err(); err != nil {
		return adminInternal("gamelog.rows", err)
	}
	writeAdminOK(w, pageDataJSON{Count: count, Data: out})
	return nil
}

// ---- hero fighting log ----

type heroFightingLogJSON struct {
	numberThingLogJSON
	HeroID int64 `json:"heroId"`
}

const heroFightingLogCols = "insert_time, update_time, hero_id, id, owner_id, COALESCE(owner_name,''), thing_id, COALESCE(thing_name,''), delta, curr, game_cause, COALESCE(game_cause_text,''), `time`, COALESCE(remark,'')"

func (s *Server) handleGamelogHeroFighting(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	q := parseGamelogQuery(form)
	if q.ServerUID <= 0 {
		return adminErr(tipsGameServerMiss, "未找到UID为%s的服务器信息", q.ServerUID)
	}
	sv, err := getServerByID(ctx, s.store.db, int32(q.ServerUID))
	if err != nil {
		return adminInternal("gamelog.server", err)
	}
	if sv == nil {
		return adminErr(tipsGameServerMiss, "未找到UID为%s的服务器信息", q.ServerUID)
	}
	ldb, err := s.logDBFor(ctx, int32(q.ServerUID))
	if err != nil {
		return adminInternal("gamelog.db", err)
	}
	if ldb == nil {
		return adminInternal("gamelog.db", sql.ErrConnDone)
	}
	table, where, args := logTableNameAndWhere("hero_fighting_log", q, time.Now())
	var count int64
	if err := ldb.QueryRowContext(ctx, "SELECT COUNT(*) FROM "+table+where, args...).Scan(&count); err != nil {
		return adminInternal("gamelog.count", err)
	}
	page, pageSize := q.Page, q.Limit
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 50
	}
	qargs := append(append([]any{}, args...), (page-1)*pageSize, pageSize)
	rows, err := ldb.QueryContext(ctx, "SELECT "+heroFightingLogCols+" FROM "+table+where+" ORDER BY id DESC LIMIT ?, ?", qargs...)
	if err != nil {
		return adminInternal("gamelog.query", err)
	}
	defer rows.Close()
	out := make([]*heroFightingLogJSON, 0)
	for rows.Next() {
		e := &heroFightingLogJSON{}
		var it, ut, tm sql.NullTime
		if err := rows.Scan(&it, &ut, &e.HeroID, &e.ID, &e.OwnerID, &e.OwnerName, &e.ThingID, &e.ThingName, &e.Delta, &e.Curr, &e.GameCause, &e.GameCauseText, &tm, &e.Remark); err != nil {
			return adminInternal("gamelog.scan", err)
		}
		e.InsertTime, e.UpdateTime = msPtr(timeVal(it)), msPtr(timeVal(ut))
		e.Time = msPtr(timeVal(tm))
		out = append(out, e)
	}
	if err := rows.Err(); err != nil {
		return adminInternal("gamelog.rows", err)
	}
	writeAdminOK(w, pageDataJSON{Count: count, Data: out})
	return nil
}

// ---- mail log ----

type mailLogJSON struct {
	InsertTime    *int64 `json:"insertTime"`
	UpdateTime    *int64 `json:"updateTime"`
	ID            int64  `json:"id"`
	OriMailID     int64  `json:"oriMailId"`
	OwnerID       int64  `json:"ownerId"`
	OwnerName     string `json:"ownerName"`
	Template      int32  `json:"template"`
	TitleArgs     string `json:"titleArgs"`
	ContentArgs   string `json:"contentArgs"`
	Attachment    string `json:"attachment"`
	Read          bool   `json:"read"`
	Receive       bool   `json:"receive"`
	ExpireTime    *int64 `json:"expireTime"`
	GameCause     int32  `json:"gameCause"`
	GameCauseText string `json:"gameCauseText"`
	FromPoolID    int64  `json:"fromPoolId"`
	Time          *int64 `json:"time"`
}

const mailLogCols = "insert_time, update_time, id, ori_mail_id, owner_id, COALESCE(owner_name,''), template, COALESCE(title_args,''), COALESCE(content_args,''), COALESCE(attachment,''), COALESCE(`read`,'false'), COALESCE(`receive`,'false'), expire_time, game_cause, COALESCE(game_cause_text,''), from_pool_id, `time`"

func (s *Server) handleGamelogMail(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	q := parseGamelogQuery(form)
	if q.ServerUID <= 0 {
		return adminErr(tipsGameServerMiss, "未找到UID为%s的服务器信息", q.ServerUID)
	}
	sv, err := getServerByID(ctx, s.store.db, int32(q.ServerUID))
	if err != nil {
		return adminInternal("gamelog.server", err)
	}
	if sv == nil {
		return adminErr(tipsGameServerMiss, "未找到UID为%s的服务器信息", q.ServerUID)
	}
	ldb, err := s.logDBFor(ctx, int32(q.ServerUID))
	if err != nil {
		return adminInternal("gamelog.db", err)
	}
	if ldb == nil {
		return adminInternal("gamelog.db", sql.ErrConnDone)
	}
	table, where, args := logTableNameAndWhere("mail_log", q, time.Now())
	var count int64
	if err := ldb.QueryRowContext(ctx, "SELECT COUNT(*) FROM "+table+where, args...).Scan(&count); err != nil {
		return adminInternal("gamelog.count", err)
	}
	page, pageSize := q.Page, q.Limit
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 50
	}
	qargs := append(append([]any{}, args...), (page-1)*pageSize, pageSize)
	rows, err := ldb.QueryContext(ctx, "SELECT "+mailLogCols+" FROM "+table+where+" ORDER BY id DESC LIMIT ?, ?", qargs...)
	if err != nil {
		return adminInternal("gamelog.query", err)
	}
	defer rows.Close()
	out := make([]*mailLogJSON, 0)
	for rows.Next() {
		e := &mailLogJSON{}
		var it, ut, et, tm sql.NullTime
		var readStr, recvStr string
		if err := rows.Scan(&it, &ut, &e.ID, &e.OriMailID, &e.OwnerID, &e.OwnerName, &e.Template, &e.TitleArgs, &e.ContentArgs, &e.Attachment, &readStr, &recvStr, &et, &e.GameCause, &e.GameCauseText, &e.FromPoolID, &tm); err != nil {
			return adminInternal("gamelog.scan", err)
		}
		e.InsertTime, e.UpdateTime = msPtr(timeVal(it)), msPtr(timeVal(ut))
		e.ExpireTime, e.Time = msPtr(timeVal(et)), msPtr(timeVal(tm))
		e.Read, e.Receive = scanBool(readStr), scanBool(recvStr)
		out = append(out, e)
	}
	if err := rows.Err(); err != nil {
		return adminInternal("gamelog.rows", err)
	}
	writeAdminOK(w, pageDataJSON{Count: count, Data: out})
	return nil
}
