package backstage

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Error is a business error returned to the client in the RuoYi-style envelope
// {code, message, data:""} (Java: BusinessException + ResponseResultAdvice).
type Error struct {
	Code    int32
	Message string
}

func (e *Error) Error() string { return e.Message }

// newError reproduces Java BusinessException.getMessage():
// desc + Arrays.toString(params), e.g. "未找到渠道%s下版本编号为%s的版本信息[2, 10011]".
func newError(code int32, desc string, params ...any) *Error {
	parts := make([]string, len(params))
	for i, p := range params {
		parts[i] = fmt.Sprint(p)
	}
	if params == nil {
		return &Error{Code: code, Message: desc + " "}
	}
	return &Error{Code: code, Message: desc + "[" + strings.Join(parts, ", ") + "]"}
}

// TipsCode subset ported from x1-backstage/module/TipsCode.java.
const (
	tipsErrorParam           int32 = 100003
	tipsChannelMiss          int32 = 200003
	tipsRegionMiss           int32 = 200004
	tipsClientVersionMissing int32 = 200018
)

// ServerType values.
const (
	serverTypeTest   int32 = 1
	serverTypeReview int32 = 2
	serverTypeNormal int32 = 3
)

type result struct {
	Code    int32  `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data"`
}

// VersionInfo is the /api/versionInfo payload.
type VersionInfo struct {
	RemoteURL         string `json:"remoteUrl"`
	ResourceVersion   string `json:"resourceVersion"`
	PcResourceVersion string `json:"pcResourceVersion"`
}

// PlayerVo is one "my server" entry in /api/serversList.
type PlayerVo struct {
	ServerID int32  `json:"serverId"`
	Nick     string `json:"nick"`
	Level    int32  `json:"level"`
	Head     string `json:"head"`
}

// GameRegionVo is one region entry in /api/serversList.
type GameRegionVo struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// GameServerVo is one server entry in /api/serversList and /api/serverInRegion.
type GameServerVo struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	IP         string `json:"ip"`
	Port       int32  `json:"port"`
	Status     int32  `json:"status"`
	SocketType string `json:"socketType"`
}

// ServerList is the /api/serversList payload.
type ServerList struct {
	Title   string         `json:"title"`
	Content string         `json:"content"`
	Players []PlayerVo     `json:"players"`
	Regions []GameRegionVo `json:"regions"`
	Servers []GameServerVo `json:"servers"`
}

func toGameServerVo(g *GameServer) GameServerVo {
	return GameServerVo{
		ID:         int64(g.ServerID),
		Name:       g.Name,
		IP:         g.ExternalIP,
		Port:       g.TCPPort,
		Status:     g.Status,
		SocketType: g.SocketType,
	}
}

// Server is the backstage HTTP server for client-facing /api/* endpoints.
type Server struct {
	port       int
	store      *Store
	backlog    *sql.DB
	mux        *http.ServeMux
	httpSrv    *http.Server
	listenAddr string

	adminMu           sync.RWMutex
	adminTokens       map[string]*adminSession
	adminUserTokens   map[int64]string
	adminAuth         map[string]string
	adminCurrChannels map[int64]int64

	mailQueueMu  sync.Mutex
	mailQueue    []*dbMailSystem
	mailStopCh   chan struct{}
	mailStopOnce sync.Once

	godFingerStopCh   chan struct{}
	godFingerStopOnce sync.Once

	logDB   *sql.DB
	gameDB  *sql.DB
	logDBMu sync.Mutex
	logDBs  map[string]*sql.DB

	loginDotMu      sync.Mutex
	loginDotQueue   []*loginDotData
	dotDataStopCh   chan struct{}
	dotDataStopOnce sync.Once

	statsStopCh   chan struct{}
	statsStopOnce sync.Once

	rechargeStopCh   chan struct{}
	rechargeStopOnce sync.Once

	backstageKey       string
	hotfixCodeFolder   string
	hotfixDesignFolder string

	fixMu          sync.Mutex
	fixCodeQueue   []*fixCodeTask
	fixDesignQueue []*fixDesignTask
	fixStopCh      chan struct{}
	fixStopOnce    sync.Once
}

// New creates a backstage HTTP server. backlogDB is optional (x1_backlog for
// user_log_YYYYMM operation logs).
func New(port int, db *sql.DB, backlogDB ...*sql.DB) *Server {
	s := &Server{
		port:            port,
		store:           NewStore(db),
		mux:             http.NewServeMux(),
		adminTokens:     make(map[string]*adminSession),
		adminUserTokens: make(map[int64]string),
		adminAuth:       make(map[string]string),
		logDBs:          map[string]*sql.DB{},
	}
	if len(backlogDB) > 0 {
		s.backlog = backlogDB[0]
	}
	registerAdminFramework(s)
	registerAdminGameserver(s)
	registerAdminMail(s)
	registerAdminPlayer(s)
	registerAdminStats(s)
	registerAdminDotData(s)
	registerAdminConfig(s)
	registerAdminRecharge(s)
	registerAdminGamelog(s)
	registerAdminHotfix(s)
	registerAdminIssueplatform(s)
	registerGM(s)
	registerAccount(s)
	{
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		if err := s.ensureAccountTable(ctx); err != nil {
			slog.Warn("ensure account table failed", "err", err)
		}
		if err := s.SyncMenus(ctx); err != nil {
			slog.Warn("sync menus failed", "err", err)
		}
		if err := s.SyncAPIDocs(ctx); err != nil {
			slog.Warn("sync api docs failed", "err", err)
		}
		cancel()
	}
	s.mux.HandleFunc("/api/versionInfo", s.guard(s.handleVersionInfo))
	s.mux.HandleFunc("/api/serversList", s.guard(s.handleServersList))
	s.mux.HandleFunc("/api/serverInRegion", s.guard(s.handleServerInRegion))
	s.mux.HandleFunc("/api/clientLog", s.guard(s.handleClientLog))
	s.mux.HandleFunc("/api/loginDot", s.guard(s.handleLoginDot))
	s.mux.HandleFunc("/api/loginDotMain", s.guard(s.handleLoginDotMain))
	s.mux.HandleFunc("/api/loginDotReport", s.guard(s.handleLoginDotReport))
	s.mux.HandleFunc("/api/playerReport", s.guard(s.handlePlayerReport))
	s.mux.HandleFunc("/api/heartBeat", s.handleHeartBeat)
	s.mux.HandleFunc("/api/isWhiteList", s.handleIsWhiteList)
	s.mux.HandleFunc("/api/canUseCode", s.handleCanUseCode)
	return s
}

// SetLogDB sets the default game log database (x1_4_log) used when game_db
// has no row for a server (DataBaseManager.getLogDb fallback).
func (s *Server) SetLogDB(db *sql.DB) { s.logDB = db }

// SetGameDB sets the game database used by dot endpoints that need player
// level distribution (Java BossDotData/FogDotData query player in log db).
func (s *Server) SetGameDB(db *sql.DB) { s.gameDB = db }

// Start listens and serves HTTP.
func (s *Server) Start() error {
	ln, err := net.Listen("tcp", fmt.Sprintf(":%d", s.port))
	if err != nil {
		return err
	}
	s.listenAddr = ln.Addr().String()
	s.httpSrv = &http.Server{Handler: s.mux, ReadHeaderTimeout: 10 * time.Second}
	go func() {
		if err := s.httpSrv.Serve(ln); err != nil && err != http.ErrServerClosed {
			slog.Error("backstage http server stopped", "err", err)
		}
	}()
	if s.mailStopCh == nil {
		s.mailStopCh = make(chan struct{})
		go s.mailTimerLoop(s.mailStopCh)
	}
	if s.godFingerStopCh == nil {
		s.godFingerStopCh = make(chan struct{})
		go s.godFingerTimerLoop(s.godFingerStopCh)
	}
	if s.dotDataStopCh == nil {
		s.dotDataStopCh = make(chan struct{})
		go s.dotDataTimerLoop(s.dotDataStopCh)
	}
	if s.statsStopCh == nil {
		s.statsStopCh = make(chan struct{})
		go s.statsTimerLoop(s.statsStopCh)
	}
	if s.rechargeStopCh == nil {
		s.rechargeStopCh = make(chan struct{})
		go s.rechargeTimerLoop(s.rechargeStopCh)
	}
	if s.fixStopCh == nil {
		s.fixStopCh = make(chan struct{})
		go s.fixTimerLoop(s.fixStopCh)
	}
	{
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		if err := fixGiftCodeConfigNames(ctx, s.store.db); err != nil {
			slog.Warn("fix gift code config names failed", "err", err)
		}
		if err := ensureIssueSettings(ctx, s.store.db); err != nil {
			slog.Warn("ensure issue platform settings failed", "err", err)
		}
		cancel()
	}
	return nil
}

// Addr returns the actual listen address.
func (s *Server) Addr() string { return s.listenAddr }

// Shutdown stops the HTTP server.
func (s *Server) Shutdown(ctx context.Context) error {
	if s.mailStopCh != nil {
		s.mailStopOnce.Do(func() { close(s.mailStopCh) })
	}
	if s.godFingerStopCh != nil {
		s.godFingerStopOnce.Do(func() { close(s.godFingerStopCh) })
	}
	if s.dotDataStopCh != nil {
		s.dotDataStopOnce.Do(func() { close(s.dotDataStopCh) })
	}
	if s.statsStopCh != nil {
		s.statsStopOnce.Do(func() { close(s.statsStopCh) })
	}
	if s.rechargeStopCh != nil {
		s.rechargeStopOnce.Do(func() { close(s.rechargeStopCh) })
	}
	if s.fixStopCh != nil {
		s.fixStopOnce.Do(func() { close(s.fixStopCh) })
	}
	if s.httpSrv == nil {
		return nil
	}
	return s.httpSrv.Shutdown(ctx)
}

// Handler exposes the mux (useful in tests).
func (s *Server) Handler() http.Handler { return s.mux }

func (s *Server) guard(h func(http.ResponseWriter, *http.Request) *Error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := h(w, r); err != nil {
			writeJSON(w, result{Code: err.Code, Message: err.Message, Data: ""})
		}
	}
}

func writeJSON(w http.ResponseWriter, res result) {
	w.Header().Set("Content-Type", "application/json;charset=UTF-8")
	_ = json.NewEncoder(w).Encode(res)
}

func writeOK(w http.ResponseWriter, data any) {
	writeJSON(w, result{Code: 0, Message: "SUCCESS", Data: data})
}

func queryInt64(r *http.Request, key string) (int64, bool) {
	v := r.URL.Query().Get(key)
	if v == "" {
		return 0, false
	}
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil {
		return 0, false
	}
	return n, true
}

func internalError(where string, err error) *Error {
	slog.Error("backstage internal error", "where", where, "err", err)
	return &Error{Code: 10002, Message: "处理请求失败"}
}

// GET /api/versionInfo?channelId=&versionId=
func (s *Server) handleVersionInfo(w http.ResponseWriter, r *http.Request) *Error {
	channelID, ok := queryInt64(r, "channelId")
	versionID, ok2 := queryInt64(r, "versionId")
	if !ok || !ok2 {
		return newError(tipsErrorParam, "参数错误")
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	cv, err := s.store.GetClientVersion(ctx, channelID, int32(versionID))
	if err != nil {
		return internalError("versionInfo", err)
	}
	if cv == nil {
		return newError(tipsClientVersionMissing, "未找到渠道%s下版本编号为%s的版本信息", channelID, versionID)
	}
	writeOK(w, VersionInfo{
		RemoteURL:         cv.RemoteURL,
		ResourceVersion:   cv.ResourceVersion,
		PcResourceVersion: cv.PcResourceVersion,
	})
	return nil
}

// GET /api/serversList?channelId=&openId=&versionId=
func (s *Server) handleServersList(w http.ResponseWriter, r *http.Request) *Error {
	channelID, ok := queryInt64(r, "channelId")
	if !ok {
		return newError(tipsErrorParam, "参数错误")
	}
	openID := r.URL.Query().Get("openId")
	versionID, _ := queryInt64(r, "versionId")

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	channel, err := s.store.GetGameChannel(ctx, channelID)
	if err != nil {
		return internalError("serversList.channel", err)
	}
	if channel == nil {
		return newError(tipsChannelMiss, "未找到ID为%s的渠道信息", channelID)
	}

	list := ServerList{
		Players: make([]PlayerVo, 0),
		Regions: make([]GameRegionVo, 0),
		Servers: make([]GameServerVo, 0),
	}
	bulletin, err := s.store.GetBulletin(ctx, channel.BulletinID)
	if err != nil {
		return internalError("serversList.bulletin", err)
	}
	if bulletin != nil {
		list.Title = bulletin.Title
		list.Content = bulletin.Content
	}

	// 版本对应的服类型；查不到版本时按测试服处理（与 Java 一致）
	serverType := serverTypeTest
	cv, err := s.store.GetClientVersion(ctx, channelID, int32(versionID))
	if err != nil {
		return internalError("serversList.version", err)
	}
	if cv != nil {
		switch cv.ServerType {
		case 1:
			serverType = serverTypeTest
		case 2:
			serverType = serverTypeReview
		case 3:
			serverType = serverTypeNormal
		default:
			serverType = serverTypeTest
		}
	}

	// 我的区服：玩家创过号的服务器
	players, err := s.store.ListPlayersByOpenID(ctx, channelID, openID)
	if err != nil {
		return internalError("serversList.players", err)
	}
	sort.SliceStable(players, func(i, j int) bool {
		ti, tj := players[i].LastLoginTime.Unix(), players[j].LastLoginTime.Unix()
		if ti != tj {
			return ti > tj
		}
		return players[i].Level > players[j].Level
	})
	serverIDs := make(map[int32]bool)
	for _, p := range players {
		server, err := s.store.GetGameServerByPlatformAndServer(ctx, p.PlatformID, p.ServerID)
		if err != nil {
			return internalError("serversList.playerServer", err)
		}
		if server == nil || server.ServerType != serverType {
			continue
		}
		list.Players = append(list.Players, PlayerVo{ServerID: p.ServerID, Nick: p.Nick, Level: p.Level, Head: p.Head})
		list.Servers = append(list.Servers, toGameServerVo(server))
		serverIDs[server.ServerID] = true
	}

	// 推荐区服：取未被我的区服覆盖、未隐藏、serverId 最大的推荐服
	relations, err := s.store.ListGameChannelServersByChannel(ctx, channelID)
	if err != nil {
		return internalError("serversList.relations", err)
	}
	var recommendServers []*GameServer
	for _, rel := range relations {
		if !rel.Recommend {
			continue
		}
		server, err := s.store.GetGameServerByID(ctx, rel.ServerUID)
		if err != nil {
			return internalError("serversList.recommendServer", err)
		}
		if server == nil {
			continue
		}
		recommendServers = append(recommendServers, server)
	}
	sort.SliceStable(recommendServers, func(i, j int) bool { return recommendServers[i].ServerID < recommendServers[j].ServerID })
	var recommend *GameServer
	for _, server := range recommendServers {
		if server.ServerType != serverType || serverIDs[server.ServerID] || server.Hide {
			continue
		}
		if recommend == nil || server.ServerID > recommend.ServerID {
			recommend = server
		}
	}
	if recommend != nil {
		list.Servers = append(list.Servers, toGameServerVo(recommend))
	}

	// 大区列表
	regions, err := s.store.ListGameRegionsByChannel(ctx, channelID)
	if err != nil {
		return internalError("serversList.regions", err)
	}
	for _, region := range regions {
		if region.ServerType != serverType {
			continue
		}
		list.Regions = append(list.Regions, GameRegionVo{ID: region.ID, Name: region.Name})
	}
	sort.SliceStable(list.Regions, func(i, j int) bool { return list.Regions[i].ID < list.Regions[j].ID })

	writeOK(w, list)
	return nil
}

// GET /api/serverInRegion?regionId=
func (s *Server) handleServerInRegion(w http.ResponseWriter, r *http.Request) *Error {
	regionID, ok := queryInt64(r, "regionId")
	if !ok {
		return newError(tipsErrorParam, "参数错误")
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	region, err := s.store.GetGameRegionByID(ctx, regionID)
	if err != nil {
		return internalError("serverInRegion.region", err)
	}
	out := make([]GameServerVo, 0)
	if region == nil {
		writeOK(w, out)
		return nil
	}
	relations, err := s.store.ListGameChannelServersByChannel(ctx, region.ChannelID)
	if err != nil {
		return internalError("serverInRegion.relations", err)
	}
	for _, rel := range relations {
		if rel.RegionID != region.RegionID {
			continue
		}
		server, err := s.store.GetGameServerByID(ctx, rel.ServerUID)
		if err != nil {
			return internalError("serverInRegion.server", err)
		}
		if server == nil || server.Hide {
			continue
		}
		out = append(out, toGameServerVo(server))
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	writeOK(w, out)
	return nil
}

// GET /api/clientLog?level=&title=&content=&playerId=&name=&data=
func (s *Server) handleClientLog(w http.ResponseWriter, r *http.Request) *Error {
	_ = r.ParseForm()
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	err := s.store.InsertClientLog(ctx, r.FormValue("level"), r.FormValue("title"), r.FormValue("content"), r.FormValue("playerId"), r.FormValue("name"), r.FormValue("data"))
	if err != nil {
		return internalError("clientLog", err)
	}
	writeOK(w, nil)
	return nil
}

// dotColumns maps LoginDotTiming values to dot_data_login_statistic columns.
var dotColumns = map[int]string{
	1:  "req_res_url_begin",
	2:  "req_res_url_sucess",
	3:  "req_res_url_fail",
	4:  "sdk_login_begin",
	5:  "sdk_login_sucess",
	6:  "sdk_login_fail",
	7:  "req_server_verify_begin",
	8:  "req_server_verify_sucess",
	9:  "req_server_verify_fail",
	10: "req_server_list_begin",
	11: "req_server_list_sucess",
	12: "req_server_list_fail",
	13: "start_game",
	14: "req_socket_connect_sucess",
	15: "req_socket_login_begin",
	16: "req_socket_login_sucess",
	17: "req_socket_login_fail",
	18: "create_succ",
	19: "req_server_push_data_end",
	20: "in_game",
}

// PlayerData is one player entry of the Java pojo PlayerTable.PlayerData.
type PlayerData struct {
	PlatformID    int64  `json:"platformId"`
	ChannelID     int64  `json:"channelId"`
	PlayerID      int64  `json:"playerId"`
	OpenID        string `json:"openId"`
	ServerID      int32  `json:"serverId"`
	Nick          string `json:"nick"`
	Head          string `json:"head"`
	Sex           int32  `json:"sex"`
	Level         int32  `json:"level"`
	Gold          int64  `json:"gold"`
	Diamond       int64  `json:"diamond"`
	Online        bool   `json:"online"`
	DailyOnline   int64  `json:"dailyOnline"`
	BornTime      int64  `json:"bornTime"`
	LastLoginTime int64  `json:"lastLoginTime"`
	Fighting      int64  `json:"fighting"`
	Recharge      int64  `json:"recharge"`
}

// PlayerTable is the /api/playerReport request body.
type PlayerTable struct {
	ServerID int32        `json:"serverId"`
	Datas    []PlayerData `json:"datas"`
}

// POST /api/playerReport  (reported by game servers)
func (s *Server) handlePlayerReport(w http.ResponseWriter, r *http.Request) *Error {
	var table PlayerTable
	if err := json.NewDecoder(r.Body).Decode(&table); err != nil {
		return newError(tipsErrorParam, "参数错误")
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	for _, d := range table.Datas {
		p := Player{
			ID:            d.PlayerID,
			PlatformID:    d.PlatformID,
			ChannelID:     d.ChannelID,
			OpenID:        d.OpenID,
			ServerID:      d.ServerID,
			Nick:          d.Nick,
			Head:          d.Head,
			Sex:           d.Sex,
			Level:         d.Level,
			Gold:          d.Gold,
			Diamond:       d.Diamond,
			Fighting:      d.Fighting,
			Recharge:      d.Recharge,
			Online:        d.Online,
			DailyOnline:   d.DailyOnline,
			BornTime:      epochMillis(d.BornTime),
			LastLoginTime: epochMillis(d.LastLoginTime),
		}
		if err := s.store.UpsertPlayer(ctx, p); err != nil {
			return internalError("playerReport.upsert", err)
		}
	}
	slog.Info("playerReport handled", "serverID", table.ServerID, "count", len(table.Datas))
	writeOK(w, nil)
	return nil
}

func epochMillis(ms int64) time.Time {
	if ms <= 0 {
		return time.Time{}
	}
	return time.UnixMilli(ms).In(time.Local)
}
