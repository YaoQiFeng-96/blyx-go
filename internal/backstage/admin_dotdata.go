package backstage

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log/slog"
	"math"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/YaoQiFeng-96/blyx-go/internal/store"
)

func registerAdminDotData(s *Server) {
	s.registerAdminRoute("/loginDotData/data.auth", "LoginDotDataController", s.handleLoginDotData)
	s.registerAdminRoute("/bossDotData/data.auth", "BossDotDataController", s.handleBossDotData)
	s.registerAdminRoute("/fogDotData/data.auth", "FogDotDataController", s.handleFogDotData)
	s.registerAdminRoute("/taskDotData/data.auth", "TaskDotDataController", s.handleTaskDotData)
	s.registerAdminRoute("/guideDotData/data.auth", "GuideDotDataController", s.handleGuideDotData)
	s.registerAdminRoute("/recruitDotData/data.auth", "RecruitDotDataController", s.handleRecruitDotData)
	s.registerAdminRoute("/recruitRefreshDotData/data.auth", "RecruitRefreshDotDataController", s.handleRecruitRefreshDotData)
}

func formInt64OK(v url.Values, key string) (int64, bool) {
	s := v.Get(key)
	if s == "" {
		return 0, false
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0, false
	}
	return n, true
}

func parseInt32(s string) (int32, error) {
	n, err := strconv.ParseInt(s, 10, 32)
	return int32(n), err
}

// ---- login dot queue (LoginDotDataService + DotDataTimer) ----

type loginDotData struct {
	ChannelID int64
	OpenID    string
	DateStr   string
	Timing    int32
	Time      time.Time
}

func (s *Server) addLoginDot(d *loginDotData) {
	if d == nil {
		return
	}
	s.loginDotMu.Lock()
	s.loginDotQueue = append(s.loginDotQueue, d)
	s.loginDotMu.Unlock()
}

func (s *Server) addLoginDotNow(channelID int64, openID string, timing int32) {
	now := time.Now()
	s.addLoginDot(&loginDotData{
		ChannelID: channelID,
		OpenID:    openID,
		DateStr:   now.Format("20060102"),
		Timing:    timing,
		Time:      now.Truncate(time.Second),
	})
}

// GET/POST /api/loginDot?channelId=&openId=&timing=
// (Java forwards to backstageMainUrl + /api/loginDotMain; the Go backstage is
// the main instance so it enqueues directly.)
func (s *Server) handleLoginDot(w http.ResponseWriter, r *http.Request) *Error {
	return s.enqueueLoginDotForm(w, r)
}

// GET/POST /api/loginDotMain?channelId=&openId=&timing=
func (s *Server) handleLoginDotMain(w http.ResponseWriter, r *http.Request) *Error {
	return s.enqueueLoginDotForm(w, r)
}

func (s *Server) enqueueLoginDotForm(w http.ResponseWriter, r *http.Request) *Error {
	_ = r.ParseForm()
	channelID, ok := formInt64OK(r.Form, "channelId")
	openID := r.FormValue("openId")
	timing, err := parseInt32(r.FormValue("timing"))
	if !ok || openID == "" || err != nil {
		return newError(tipsErrorParam, "参数错误")
	}
	s.addLoginDotNow(channelID, openID, timing)
	writeOK(w, nil)
	return nil
}

// POST /api/loginDotReport body LoginTimingTable
func (s *Server) handleLoginDotReport(w http.ResponseWriter, r *http.Request) *Error {
	var table struct {
		Datas []struct {
			ChannelID int64  `json:"channelId"`
			OpenID    string `json:"openId"`
			Timing    int32  `json:"timing"`
			Time      int64  `json:"time"`
		} `json:"datas"`
	}
	if err := json.NewDecoder(r.Body).Decode(&table); err != nil {
		return newError(tipsErrorParam, "参数错误")
	}
	for _, d := range table.Datas {
		t := time.UnixMilli(d.Time).In(time.Local).Truncate(time.Second)
		s.addLoginDot(&loginDotData{
			ChannelID: d.ChannelID,
			OpenID:    d.OpenID,
			DateStr:   t.Format("20060102"),
			Timing:    d.Timing,
			Time:      t,
		})
	}
	writeOK(w, nil)
	return nil
}

func (s *Server) dotDataTimerLoop(stop <-chan struct{}) {
	timer := time.NewTimer(5 * time.Second)
	defer timer.Stop()
	select {
	case <-stop:
		return
	case <-timer.C:
	}
	runSave := func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		s.saveLoginDots(ctx)
	}
	runStat := func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		s.saveLoginDotStatistic(ctx, time.Now())
	}
	runSave()
	runStat()
	tick1 := time.NewTicker(time.Minute)
	defer tick1.Stop()
	tick2 := time.NewTicker(time.Hour)
	defer tick2.Stop()
	for {
		select {
		case <-stop:
			return
		case <-tick1.C:
			runSave()
		case <-tick2.C:
			runStat()
		}
	}
}

// saveLoginDots ports LoginDotDataService.runForSaveDot: drain the queue and
// insert batches of 500 into backlog.dot_data_login_YYYYMM.
func (s *Server) saveLoginDots(ctx context.Context) {
	s.loginDotMu.Lock()
	if len(s.loginDotQueue) == 0 {
		s.loginDotMu.Unlock()
		return
	}
	if s.backlog == nil {
		s.loginDotMu.Unlock()
		slog.Warn("loginDot save skipped: backlog db is nil")
		return
	}
	items := s.loginDotQueue
	s.loginDotQueue = nil
	s.loginDotMu.Unlock()

	byMonth := map[string][]*loginDotData{}
	months := make([]string, 0)
	for _, d := range items {
		month := d.Time.Format("200601")
		if _, ok := byMonth[month]; !ok {
			months = append(months, month)
		}
		byMonth[month] = append(byMonth[month], d)
	}
	sort.Strings(months)
	for _, month := range months {
		table := "dot_data_login_" + month
		rows := byMonth[month]
		if err := s.ensureDotLoginTable(ctx, table); err != nil {
			slog.Error("loginDot ensure table failed", "table", table, "err", err)
			continue
		}
		for i := 0; i < len(rows); i += 500 {
			end := i + 500
			if end > len(rows) {
				end = len(rows)
			}
			if err := s.insertLoginDotBatch(ctx, table, rows[i:end]); err != nil {
				slog.Error("loginDot insert batch failed", "table", table, "err", err)
			}
		}
	}
}

func (s *Server) ensureDotLoginTable(ctx context.Context, table string) error {
	_, err := s.backlog.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS `+table+` (
		insert_time datetime DEFAULT NULL,
		update_time datetime DEFAULT NULL,
		id bigint NOT NULL AUTO_INCREMENT,
		channel_id bigint DEFAULT '0',
		open_id varchar(255) DEFAULT '',
		date_str varchar(255) DEFAULT '',
		timing int DEFAULT '0',
		time datetime DEFAULT NULL,
		PRIMARY KEY (id),
		KEY channelid_datestr (channel_id, date_str) USING BTREE
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`)
	return err
}

func (s *Server) insertLoginDotBatch(ctx context.Context, table string, rows []*loginDotData) error {
	tx, err := s.backlog.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	now := time.Now().Truncate(time.Second)
	for _, d := range rows {
		if _, err := tx.ExecContext(ctx, `INSERT INTO `+table+`
			(insert_time, update_time, channel_id, open_id, date_str, timing, time)
			VALUES (?,?,?,?,?,?,?)`,
			now, now, d.ChannelID, d.OpenID, d.DateStr, d.Timing, d.Time); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// ---- dot_data_login_statistic ----

type loginDotDataStatisticJSON struct {
	InsertTime             *int64 `json:"insertTime"`
	UpdateTime             *int64 `json:"updateTime"`
	ID                     int64  `json:"id"`
	ChannelID              int64  `json:"channelId"`
	DateStr                string `json:"dateStr"`
	ReqResURLBegin         int32  `json:"reqResUrlBegin"`
	ReqResURLSucess        int32  `json:"reqResUrlSucess"`
	ReqResURLFail          int32  `json:"reqResUrlFail"`
	SdkLoginBegin          int32  `json:"sdkLoginBegin"`
	SdkLoginSucess         int32  `json:"sdkLoginSucess"`
	SdkLoginFail           int32  `json:"sdkLoginFail"`
	ReqServerVerifyBegin   int32  `json:"reqServerVerifyBegin"`
	ReqServerVerifySucess  int32  `json:"reqServerVerifySucess"`
	ReqServerVerifyFail    int32  `json:"reqServerVerifyFail"`
	ReqServerListBegin     int32  `json:"reqServerListBegin"`
	ReqServerListSucess    int32  `json:"reqServerListSucess"`
	ReqServerListFail      int32  `json:"reqServerListFail"`
	StartGame              int32  `json:"startGame"`
	ReqSocketConnectSucess int32  `json:"reqSocketConnectSucess"`
	ReqSocketLoginBegin    int32  `json:"reqSocketLoginBegin"`
	ReqSocketLoginSucess   int32  `json:"reqSocketLoginSucess"`
	ReqSocketLoginFail     int32  `json:"reqSocketLoginFail"`
	CreateSucc             int32  `json:"createSucc"`
	ReqServerPushDataEnd   int32  `json:"reqServerPushDataEnd"`
	InGame                 int32  `json:"inGame"`
}

var loginDotStatisticCols = []string{
	"req_res_url_begin", "req_res_url_sucess", "req_res_url_fail",
	"sdk_login_begin", "sdk_login_sucess", "sdk_login_fail",
	"req_server_verify_begin", "req_server_verify_sucess", "req_server_verify_fail",
	"req_server_list_begin", "req_server_list_sucess", "req_server_list_fail",
	"start_game", "req_socket_connect_sucess", "req_socket_login_begin",
	"req_socket_login_sucess", "req_socket_login_fail", "create_succ",
	"req_server_push_data_end", "in_game",
}

func setLoginDotStatisticField(v *loginDotDataStatisticJSON, timing int32, num int32) {
	switch timing {
	case 1:
		v.ReqResURLBegin = num
	case 2:
		v.ReqResURLSucess = num
	case 3:
		v.ReqResURLFail = num
	case 4:
		v.SdkLoginBegin = num
	case 5:
		v.SdkLoginSucess = num
	case 6:
		v.SdkLoginFail = num
	case 7:
		v.ReqServerVerifyBegin = num
	case 8:
		v.ReqServerVerifySucess = num
	case 9:
		v.ReqServerVerifyFail = num
	case 10:
		v.ReqServerListBegin = num
	case 11:
		v.ReqServerListSucess = num
	case 12:
		v.ReqServerListFail = num
	case 13:
		v.StartGame = num
	case 14:
		v.ReqSocketConnectSucess = num
	case 15:
		v.ReqSocketLoginBegin = num
	case 16:
		v.ReqSocketLoginSucess = num
	case 17:
		v.ReqSocketLoginFail = num
	case 18:
		v.CreateSucc = num
	case 19:
		v.ReqServerPushDataEnd = num
	case 20:
		v.InGame = num
	}
}

// saveLoginDotStatistic ports LoginDotDataService.statistic +
// LoginDotDataStatisticService.runForSaveStatistic: aggregate today's
// dot_data_login_YYYYMM per channel/timing into dot_data_login_statistic.
func (s *Server) saveLoginDotStatistic(ctx context.Context, now time.Time) {
	if s.backlog == nil {
		return
	}
	table := "dot_data_login_" + now.Format("200601")
	dateStr := now.Format("20060102")
	rows, err := s.backlog.QueryContext(ctx,
		"SELECT channel_id, date_str, timing, COUNT(DISTINCT open_id) FROM "+table+" WHERE date_str = ? GROUP BY channel_id, date_str, timing",
		dateStr)
	if err != nil {
		if !store.IsNoSuchTable(err) {
			slog.Warn("loginDot statistic query failed", "table", table, "err", err)
		}
		return
	}
	defer rows.Close()
	byChannel := map[int64]*loginDotDataStatisticJSON{}
	order := make([]int64, 0)
	for rows.Next() {
		var channelID int64
		var ds string
		var timing int32
		var num int64
		if err := rows.Scan(&channelID, &ds, &timing, &num); err != nil {
			slog.Warn("loginDot statistic scan failed", "err", err)
			return
		}
		v := byChannel[channelID]
		if v == nil {
			v = &loginDotDataStatisticJSON{ChannelID: channelID, DateStr: ds}
			byChannel[channelID] = v
			order = append(order, channelID)
		}
		setLoginDotStatisticField(v, timing, int32(num))
	}
	if err := rows.Err(); err != nil {
		slog.Warn("loginDot statistic iterate failed", "err", err)
		return
	}
	for _, channelID := range order {
		if err := s.upsertLoginDotStatistic(ctx, byChannel[channelID]); err != nil {
			slog.Error("loginDot statistic upsert failed", "channelID", channelID, "err", err)
		}
	}
}

func (s *Server) upsertLoginDotStatistic(ctx context.Context, v *loginDotDataStatisticJSON) error {
	now := time.Now().Truncate(time.Second)
	vals := []any{
		now, now, v.ChannelID, v.DateStr,
		v.ReqResURLBegin, v.ReqResURLSucess, v.ReqResURLFail,
		v.SdkLoginBegin, v.SdkLoginSucess, v.SdkLoginFail,
		v.ReqServerVerifyBegin, v.ReqServerVerifySucess, v.ReqServerVerifyFail,
		v.ReqServerListBegin, v.ReqServerListSucess, v.ReqServerListFail,
		v.StartGame, v.ReqSocketConnectSucess, v.ReqSocketLoginBegin,
		v.ReqSocketLoginSucess, v.ReqSocketLoginFail, v.CreateSucc,
		v.ReqServerPushDataEnd, v.InGame,
	}
	cols := "insert_time, update_time, channel_id, date_str, " + strings.Join(loginDotStatisticCols, ", ")
	ph := strings.TrimSuffix(strings.Repeat("?,", 24), ",")
	updates := make([]string, 0, len(loginDotStatisticCols)+1)
	updates = append(updates, "update_time=VALUES(update_time)")
	for _, col := range loginDotStatisticCols {
		updates = append(updates, col+"=VALUES("+col+")")
	}
	_, err := s.store.db.ExecContext(ctx, "INSERT INTO dot_data_login_statistic ("+cols+") VALUES ("+ph+") ON DUPLICATE KEY UPDATE "+strings.Join(updates, ", "), vals...)
	return err
}

func loadLoginDotStatisticCols() string {
	return `insert_time, update_time, id, channel_id, COALESCE(date_str,''), ` + strings.Join(loginDotStatisticCols, ", ")
}

func scanLoginDotStatistic(sc interface{ Scan(dest ...any) error }) (*loginDotDataStatisticJSON, error) {
	v := &loginDotDataStatisticJSON{}
	var it, ut sql.NullTime
	var vals [20]int32
	dest := []any{&it, &ut, &v.ID, &v.ChannelID, &v.DateStr}
	for i := range vals {
		dest = append(dest, &vals[i])
	}
	if err := sc.Scan(dest...); err != nil {
		return nil, err
	}
	v.InsertTime = msPtr(timeVal(it))
	v.UpdateTime = msPtr(timeVal(ut))
	v.ReqResURLBegin = vals[0]
	v.ReqResURLSucess = vals[1]
	v.ReqResURLFail = vals[2]
	v.SdkLoginBegin = vals[3]
	v.SdkLoginSucess = vals[4]
	v.SdkLoginFail = vals[5]
	v.ReqServerVerifyBegin = vals[6]
	v.ReqServerVerifySucess = vals[7]
	v.ReqServerVerifyFail = vals[8]
	v.ReqServerListBegin = vals[9]
	v.ReqServerListSucess = vals[10]
	v.ReqServerListFail = vals[11]
	v.StartGame = vals[12]
	v.ReqSocketConnectSucess = vals[13]
	v.ReqSocketLoginBegin = vals[14]
	v.ReqSocketLoginSucess = vals[15]
	v.ReqSocketLoginFail = vals[16]
	v.CreateSucc = vals[17]
	v.ReqServerPushDataEnd = vals[18]
	v.InGame = vals[19]
	return v, nil
}

func (s *Server) handleLoginDotData(w http.ResponseWriter, r *http.Request, form url.Values, sess *adminSession) *adminError {
	channelID, aerr := s.currChannel(sess.UserID)
	if aerr != nil {
		return aerr
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	q := "SELECT " + loadLoginDotStatisticCols() + " FROM dot_data_login_statistic WHERE channel_id = ?"
	args := []any{channelID}
	if st := formInt64(form, "startTime"); st > 0 {
		q += " AND date_str >= ?"
		args = append(args, formatMs(st*1000, "20060102"))
	}
	if et := formInt64(form, "endTime"); et > 0 {
		q += " AND date_str <= ?"
		args = append(args, formatMs(et*1000, "20060102"))
	}
	q += " ORDER BY date_str DESC"
	rows, err := s.store.db.QueryContext(ctx, q, args...)
	if err != nil {
		return adminInternal("loginDotData.query", err)
	}
	defer rows.Close()
	out := make([]*loginDotDataStatisticJSON, 0)
	for rows.Next() {
		v, err := scanLoginDotStatistic(rows)
		if err != nil {
			return adminInternal("loginDotData.scan", err)
		}
		out = append(out, v)
	}
	if err := rows.Err(); err != nil {
		return adminInternal("loginDotData.rows", err)
	}
	writeAdminOK(w, pageDataJSON{Count: int64(len(out)), Data: out})
	return nil
}

// ---- shared helpers for dot controllers ----

func roundHalfUpInt(x float64) float64 {
	if x >= 0 {
		return math.Floor(x + 0.5)
	}
	return math.Ceil(x - 0.5)
}

func roundHalfDownInt(x float64) float64 {
	if x >= 0 {
		return math.Floor(x + 0.5 - 1e-9)
	}
	return math.Ceil(x - 0.5 + 1e-9)
}

func formatPercentFloat32(v float32, halfDown bool) string {
	scaled := float64(v) * 100
	var r float64
	if halfDown {
		r = roundHalfDownInt(scaled)
	} else {
		r = roundHalfUpInt(scaled)
	}
	return fmt.Sprintf("%.2f%%", r/100)
}

func (s *Server) playerLevelNums(ctx context.Context, ldb *sql.DB, sv *dbServer) ([]struct {
	Level int32
	Num   int64
}, error) {
	out := make([]struct {
		Level int32
		Num   int64
	}, 0)
	query := func(db *sql.DB, sqlText string, args ...interface{}) error {
		rows, err := db.QueryContext(ctx, sqlText, args...)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var lv int32
			var n int64
			if err := rows.Scan(&lv, &n); err != nil {
				return err
			}
			out = append(out, struct {
				Level int32
				Num   int64
			}{lv, n})
		}
		return rows.Err()
	}
	err := query(ldb, "SELECT COALESCE(`level`,0), COUNT(1) FROM `player` WHERE platform_id = ? AND server_id = ? GROUP BY `level`", sv.PlatformID, sv.ServerID)
	if err != nil && (store.IsNoSuchTable(err) || strings.Contains(err.Error(), "1146")) {
		if s.gameDB != nil {
			out = out[:0]
			// game 库的 player 表没有 platform_id 列，回退时仅按 server_id 过滤。
			err = query(s.gameDB, "SELECT COALESCE(`level`,0), COUNT(1) FROM `player` WHERE server_id = ? GROUP BY `level`", sv.ServerID)
		} else {
			return out, nil
		}
	}
	return out, err
}

func countCanLevels(levelVos []struct {
	Level int32
	Num   int64
}, level int32) int64 {
	var can int64
	for _, lv := range levelVos {
		if lv.Level >= level {
			can += lv.Num
		}
	}
	return can
}

// ---- bossDotData ----

type bossDotDataResultJSON struct {
	BossID          int32  `json:"bossId"`
	BossName        string `json:"bossName"`
	Level           int32  `json:"level"`
	CanChallengeNum int64  `json:"canChallengeNum"`
	ChallengeNum    int64  `json:"challengeNum"`
	PlayerNum       int64  `json:"playerNum"`
	KillNum         int64  `json:"killNum"`
	MinFighting     int64  `json:"minFighting"`
	KillRate        string `json:"killRate"`
}

func (s *Server) handleBossDotData(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	serverUID := int32(formInt(form, "serverUid"))
	sv, err := getServerByID(r.Context(), s.store.db, serverUID)
	if err != nil {
		return adminInternal("bossDot.server", err)
	}
	if sv == nil {
		return adminErr(tipsGameServerMiss, "未找到UID为%s的服务器信息", serverUID)
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	ldb, err := s.logDBFor(ctx, serverUID)
	if err != nil {
		return adminInternal("bossDot.logdb", err)
	}
	rows, err := ldb.QueryContext(ctx, "SELECT boss_id, COALESCE(MAX(boss_name),''), COALESCE(`level`,0), COUNT(1), COUNT(DISTINCT player_id), COALESCE(MIN(fighting),0), COALESCE(timing,0) FROM `mainline_boss_dot` GROUP BY boss_id, `level`, timing")
	if err != nil {
		return adminInternal("bossDot.query", err)
	}
	type bossGroup struct {
		BossID       int32
		BossName     string
		Level        int32
		ChallengeNum int64
		PlayerNum    int64
		MinFighting  int64
		Timing       int32
	}
	groups := make([]bossGroup, 0)
	for rows.Next() {
		var g bossGroup
		if err := rows.Scan(&g.BossID, &g.BossName, &g.Level, &g.ChallengeNum, &g.PlayerNum, &g.MinFighting, &g.Timing); err != nil {
			rows.Close()
			return adminInternal("bossDot.scan", err)
		}
		groups = append(groups, g)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return adminInternal("bossDot.rows", err)
	}
	rows.Close()
	levelVos, err := s.playerLevelNums(ctx, ldb, sv)
	if err != nil {
		return adminInternal("bossDot.players", err)
	}
	resultMap := map[int32]*bossDotDataResultJSON{}
	order := make([]int32, 0)
	for _, g := range groups {
		res := resultMap[g.BossID]
		if res == nil {
			res = &bossDotDataResultJSON{BossID: g.BossID, BossName: g.BossName}
			resultMap[g.BossID] = res
			order = append(order, g.BossID)
		}
		if g.Timing == 1 {
			res.CanChallengeNum = countCanLevels(levelVos, g.Level)
			res.ChallengeNum = g.ChallengeNum
			res.PlayerNum = g.PlayerNum
		} else if g.Timing == 2 {
			res.KillNum = g.ChallengeNum
			res.MinFighting = g.MinFighting
		}
	}
	out := make([]*bossDotDataResultJSON, 0, len(order))
	for _, id := range order {
		out = append(out, resultMap[id])
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].BossID < out[j].BossID })
	writeAdminOK(w, pageDataJSON{Count: int64(len(out)), Data: out})
	return nil
}

// ---- fogDotData ----

type fogDotDataResultJSON struct {
	FogID       int32  `json:"fogId"`
	MinFighting int64  `json:"minFighting"`
	Num         int64  `json:"num"`
	CanNum      int64  `json:"canNum"`
	Rate        string `json:"rate"`
}

func (s *Server) handleFogDotData(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	serverUID := int32(formInt(form, "serverUid"))
	sv, err := getServerByID(r.Context(), s.store.db, serverUID)
	if err != nil {
		return adminInternal("fogDot.server", err)
	}
	if sv == nil {
		return adminErr(tipsGameServerMiss, "未找到UID为%s的服务器信息", serverUID)
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	ldb, err := s.logDBFor(ctx, serverUID)
	if err != nil {
		return adminInternal("fogDot.logdb", err)
	}
	rows, err := ldb.QueryContext(ctx, "SELECT fog_id, COUNT(1), COALESCE(MIN(fighting),0), COALESCE(`level`,0) FROM `mainline_fog_dot` GROUP BY fog_id, `level`")
	if err != nil {
		return adminInternal("fogDot.query", err)
	}
	type fogGroup struct {
		FogID       int32
		Num         int64
		MinFighting int64
		Level       int32
	}
	groups := make([]fogGroup, 0)
	for rows.Next() {
		var g fogGroup
		if err := rows.Scan(&g.FogID, &g.Num, &g.MinFighting, &g.Level); err != nil {
			rows.Close()
			return adminInternal("fogDot.scan", err)
		}
		groups = append(groups, g)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return adminInternal("fogDot.rows", err)
	}
	rows.Close()
	levelVos, err := s.playerLevelNums(ctx, ldb, sv)
	if err != nil {
		return adminInternal("fogDot.players", err)
	}
	out := make([]*fogDotDataResultJSON, 0, len(groups))
	for _, g := range groups {
		canNum := countCanLevels(levelVos, g.Level)
		res := &fogDotDataResultJSON{FogID: g.FogID, CanNum: canNum, Num: g.Num, MinFighting: g.MinFighting}
		if canNum > 0 {
			rate := float32(g.Num) / float32(canNum) * 100
			res.Rate = formatPercentFloat32(rate, false)
		}
		out = append(out, res)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].FogID < out[j].FogID })
	writeAdminOK(w, pageDataJSON{Count: int64(len(out)), Data: out})
	return nil
}

// ---- taskDotData ----

type taskDotDataResultJSON struct {
	TaskID     int32   `json:"taskId"`
	TaskName   string  `json:"taskName"`
	StartNum   int64   `json:"startNum"`
	FinishNum  int64   `json:"finishNum"`
	FinishRate float32 `json:"finishRate"`
}

func (s *Server) handleTaskDotData(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	serverUID := int32(formInt(form, "serverUid"))
	sv, err := getServerByID(r.Context(), s.store.db, serverUID)
	if err != nil {
		return adminInternal("taskDot.server", err)
	}
	if sv == nil {
		return adminErr(tipsGameServerMiss, "未找到UID为%s的服务器信息", serverUID)
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	ldb, err := s.logDBFor(ctx, serverUID)
	if err != nil {
		return adminInternal("taskDot.logdb", err)
	}
	rows, err := ldb.QueryContext(ctx, "SELECT task_id, COALESCE(MAX(task_name),''), COALESCE(timing,0), COUNT(1) FROM `mainline_task_dot` GROUP BY task_id, timing")
	if err != nil {
		return adminInternal("taskDot.query", err)
	}
	type taskGroup struct {
		TaskID   int32
		TaskName string
		Timing   int32
		Num      int64
	}
	groups := make([]taskGroup, 0)
	for rows.Next() {
		var g taskGroup
		if err := rows.Scan(&g.TaskID, &g.TaskName, &g.Timing, &g.Num); err != nil {
			rows.Close()
			return adminInternal("taskDot.scan", err)
		}
		groups = append(groups, g)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return adminInternal("taskDot.rows", err)
	}
	rows.Close()
	taskMap := map[int32]*taskDotDataResultJSON{}
	order := make([]int32, 0)
	for _, g := range groups {
		res := taskMap[g.TaskID]
		if res == nil {
			res = &taskDotDataResultJSON{TaskID: g.TaskID, TaskName: g.TaskName}
			taskMap[g.TaskID] = res
			order = append(order, g.TaskID)
		}
		if g.Timing == 1 {
			res.StartNum += g.Num
		} else if g.Timing == 2 {
			res.FinishNum += g.Num
		}
	}
	out := make([]*taskDotDataResultJSON, 0, len(order))
	for _, id := range order {
		out = append(out, taskMap[id])
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].TaskID < out[j].TaskID })
	for _, res := range out {
		if res.StartNum <= 0 {
			continue
		}
		res.FinishRate = float32(res.FinishNum) / float32(res.StartNum)
	}
	writeAdminOK(w, pageDataJSON{Count: int64(len(out)), Data: out})
	return nil
}

// ---- guideDotData ----

type guideDotDataResultJSON struct {
	GuideID   int32  `json:"guideId"`
	GuideName string `json:"guideName"`
	Step      int32  `json:"step"`
	Num       int32  `json:"num"`
	LoseNum   int32  `json:"loseNum"`
	LoseRate  string `json:"loseRate"`
}

func (s *Server) handleGuideDotData(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	serverUID := int32(formInt(form, "serverUid"))
	sv, err := getServerByID(r.Context(), s.store.db, serverUID)
	if err != nil {
		return adminInternal("guideDot.server", err)
	}
	if sv == nil {
		return adminErr(tipsGameServerMiss, "未找到UID为%s的服务器信息", serverUID)
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	ldb, err := s.logDBFor(ctx, serverUID)
	if err != nil {
		return adminInternal("guideDot.logdb", err)
	}
	rows, err := ldb.QueryContext(ctx, "SELECT guide_id, COALESCE(MAX(guide_name),''), COALESCE(step,0), COUNT(1) FROM `guide_dot` GROUP BY guide_id, step")
	if err != nil {
		return adminInternal("guideDot.query", err)
	}
	type guideGroup struct {
		GuideID   int32
		GuideName string
		Step      int32
		Num       int32
	}
	groups := make([]guideGroup, 0)
	for rows.Next() {
		var g guideGroup
		if err := rows.Scan(&g.GuideID, &g.GuideName, &g.Step, &g.Num); err != nil {
			rows.Close()
			return adminInternal("guideDot.scan", err)
		}
		groups = append(groups, g)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return adminInternal("guideDot.rows", err)
	}
	rows.Close()
	resultMap := map[string]*guideDotDataResultJSON{}
	order := make([]string, 0)
	for _, g := range groups {
		key := fmt.Sprintf("%d_%d", g.GuideID, g.Step)
		res := resultMap[key]
		if res == nil {
			res = &guideDotDataResultJSON{GuideID: g.GuideID, GuideName: g.GuideName, Step: g.Step}
			resultMap[key] = res
			order = append(order, key)
		}
		res.Num = g.Num
	}
	out := make([]*guideDotDataResultJSON, 0, len(order))
	for _, key := range order {
		out = append(out, resultMap[key])
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].GuideID != out[j].GuideID {
			return out[i].GuideID < out[j].GuideID
		}
		return out[i].Step < out[j].Step
	})
	totalLose := int32(0)
	for i := 0; i < len(out); i++ {
		res := out[i]
		loseNum := int32(0)
		if i > 0 {
			loseNum = out[i-1].Num - res.Num
			res.LoseNum = loseNum
			totalLose += loseNum
		} else {
			res.LoseNum = 0
		}
		if res.Num > 0 {
			rate := float32(loseNum) / float32(res.Num) * 100
			res.LoseRate = formatPercentFloat32(rate, true)
		} else {
			res.LoseRate = ""
		}
	}
	finishNum := int32(0)
	if len(out) > 0 {
		finishNum = out[len(out)-1].Num
	}
	totalVo := &guideDotDataResultJSON{GuideName: "流失汇总", LoseNum: totalLose}
	if finishNum+totalLose > 0 {
		rate := float32(totalLose) / float32(finishNum+totalLose) * 100
		totalVo.LoseRate = formatPercentFloat32(rate, true)
	} else {
		totalVo.LoseRate = ""
	}
	out = append(out, totalVo)
	writeAdminOK(w, pageDataJSON{Count: int64(len(out)), Data: out})
	return nil
}

// ---- recruitDotData / recruitRefreshDotData ----

type recruitDotDataResultJSON struct {
	DateStr    string `json:"dateStr"`
	Num0to10   int32  `json:"num0to10"`
	Num11to20  int32  `json:"num11to20"`
	Num21toMax int32  `json:"num21toMax"`
	JoinNum    int32  `json:"joinNum"`
	CreateNum  int32  `json:"createNum"`
}

func (s *Server) handleRecruitDotData(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	return s.handleRecruitDot(w, r, form, "recruit_prize_draw_log")
}

func (s *Server) handleRecruitRefreshDotData(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	return s.handleRecruitDot(w, r, form, "recruit_refresh_log")
}

func (s *Server) handleRecruitDot(w http.ResponseWriter, r *http.Request, form url.Values, base string) *adminError {
	serverUID := int32(formInt(form, "serverUid"))
	sv, err := getServerByID(r.Context(), s.store.db, serverUID)
	if err != nil {
		return adminInternal("recruitDot.server", err)
	}
	if sv == nil {
		return adminErr(tipsGameServerMiss, "未找到UID为%s的服务器信息", serverUID)
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	ldb, err := s.logDBFor(ctx, serverUID)
	if err != nil {
		return adminInternal("recruitDot.logdb", err)
	}
	now := time.Now()
	startTime := formInt64(form, "startTime") * 1000
	if startTime <= 0 {
		startTime = now.UnixMilli()
	}
	endTime := formInt64(form, "endTime") * 1000
	if endTime <= 0 {
		endTime = now.UnixMilli()
	}
	startStr := formatMs(startTime, "20060102")
	endStr := formatMs(endTime, "20060102")
	table := base + "_" + formatMs(startTime, "200601")
	rows, err := ldb.QueryContext(ctx, "SELECT pid, date_str, COUNT(1) FROM "+table+" WHERE date_str >= ? AND date_str <= ? GROUP BY pid, date_str", startStr, endStr)
	if err != nil {
		if store.IsNoSuchTable(err) {
			writeAdminOK(w, pageDataJSON{Count: 0, Data: []*recruitDotDataResultJSON{}})
			return nil
		}
		return adminInternal("recruitDot.query", err)
	}
	type recruitGroup struct {
		Pid     int64
		DateStr string
		Num     int64
	}
	groups := make([]recruitGroup, 0)
	for rows.Next() {
		var g recruitGroup
		if err := rows.Scan(&g.Pid, &g.DateStr, &g.Num); err != nil {
			rows.Close()
			return adminInternal("recruitDot.scan", err)
		}
		groups = append(groups, g)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return adminInternal("recruitDot.rows", err)
	}
	rows.Close()
	resultMap := map[string]*recruitDotDataResultJSON{}
	for _, g := range groups {
		res := resultMap[g.DateStr]
		if res == nil {
			res = &recruitDotDataResultJSON{DateStr: g.DateStr}
			resultMap[g.DateStr] = res
		}
		if g.Num <= 10 {
			res.Num0to10++
		} else if g.Num <= 20 {
			res.Num11to20++
		} else {
			res.Num21toMax++
		}
	}
	out := make([]*recruitDotDataResultJSON, 0, len(resultMap))
	for _, res := range resultMap {
		out = append(out, res)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].DateStr < out[j].DateStr })
	var createNum int32
	if rt, err := getRuntime(ctx, s.store.db, serverUID); err != nil {
		return adminInternal("recruitDot.runtime", err)
	} else if rt != nil {
		createNum = rt.CreateNum
	}
	for _, res := range out {
		// Java quirk: joinNum adds num11to20 twice.
		res.JoinNum = res.Num0to10 + res.Num11to20 + res.Num11to20
		res.CreateNum = createNum
	}
	writeAdminOK(w, pageDataJSON{Count: int64(len(out)), Data: out})
	return nil
}
