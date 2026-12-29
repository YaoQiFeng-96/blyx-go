package backstage

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"
)

type gmResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

func writeGMJSON(w http.ResponseWriter, res gmResponse) {
	w.Header().Set("Content-Type", "application/json;charset=UTF-8")
	_ = json.NewEncoder(w).Encode(res)
}

func writeGMOK(w http.ResponseWriter, data any) {
	writeGMJSON(w, gmResponse{Code: 0, Message: "SUCCESS", Data: data})
}

func writeGMErr(w http.ResponseWriter, code int, msg string) {
	writeGMJSON(w, gmResponse{Code: code, Message: msg})
}

type gmLoginReq struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type gmPlayer struct {
	ID       int64  `json:"id"`
	OpenID   string `json:"openId"`
	Nick     string `json:"nick"`
	Level    int32  `json:"level"`
	Online   bool   `json:"online"`
	ServerID int32  `json:"serverId"`
}

type gmItem struct {
	Item int32  `json:"item"`
	Name string `json:"name,omitempty"`
	Num  int64  `json:"num"`
}

type gmSendReq struct {
	PlayerID  int64    `json:"playerId"`
	ServerUID int32    `json:"serverUid"`
	Items     []gmItem `json:"items"`
	Mail      bool     `json:"mail"`
	Title     string   `json:"title"`
	Content   string   `json:"content"`
}

type gmItemCfg struct {
	ID      int32  `json:"id"`
	Name    string `json:"name"`
	Kind    int32  `json:"kind,omitempty"`
	Quality int32  `json:"quality,omitempty"`
}

func registerGM(s *Server) {
	s.mux.HandleFunc("/gm", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/gm/", http.StatusFound)
	})
	s.mux.HandleFunc("/gm/", s.handleGMPage)
	s.mux.HandleFunc("/gm/api/login", s.handleGMLogin)
	s.mux.HandleFunc("/gm/api/players", s.handleGMPlayers)
	s.mux.HandleFunc("/gm/api/items", s.handleGMItems)
	s.mux.HandleFunc("/gm/api/send", s.handleGMSend)
}

func (s *Server) handleGMPage(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/gm/" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(gmHTML))
}

func (s *Server) gmSession(r *http.Request) *adminSession {
	return s.getSession(r.Header.Get("token"))
}

func (s *Server) handleGMLogin(w http.ResponseWriter, r *http.Request) {
	var req gmLoginReq
	if strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
		_ = json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req)
	} else {
		_ = r.ParseForm()
		req.Username = r.FormValue("username")
		req.Password = r.FormValue("password")
	}
	if req.Username == "" || req.Password == "" {
		writeGMErr(w, 1, "用户名和密码不能为空")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	u, err := s.store.getUserByName(ctx, req.Username)
	if err != nil {
		writeGMErr(w, 1, err.Error())
		return
	}
	if u == nil || u.Password != md5Hex(req.Password) {
		writeGMErr(w, 1, "用户名或密码错误")
		return
	}
	if !u.Usable {
		writeGMErr(w, 1, "该用户已被停用")
		return
	}
	sess := &adminSession{UserID: u.ID, Name: u.Name, Token: genToken()}
	s.addSession(sess)
	if err := s.initCurrChannel(ctx, u); err != nil {
		slog.Warn("gm login init curr channel failed", "err", err)
	}
	writeGMOK(w, map[string]string{"token": sess.Token, "name": sess.Name})
}

func (s *Server) handleGMPlayers(w http.ResponseWriter, r *http.Request) {
	if s.gmSession(r) == nil {
		writeGMErr(w, 401, "未登录或登录已过期")
		return
	}
	if s.gameDB == nil {
		writeGMErr(w, 1, "游戏数据库未配置")
		return
	}
	keyword := strings.TrimSpace(r.URL.Query().Get("keyword"))
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	query := "SELECT id, COALESCE(open_id,''), COALESCE(nick,''), COALESCE(`level`,0), COALESCE(online,'false'), COALESCE(server_id,0) FROM `player`"
	args := make([]any, 0, 3)
	if keyword != "" {
		like := "%" + keyword + "%"
		openIDs := make([]string, 0)
		if rows, aerr := s.store.db.QueryContext(ctx, "SELECT open_id FROM account WHERE username LIKE ? OR open_id LIKE ?", like, like); aerr == nil {
			for rows.Next() {
				var oid string
				if rows.Scan(&oid) == nil {
					openIDs = append(openIDs, oid)
				}
			}
			rows.Close()
		}
		if len(openIDs) > 0 {
			ph := make([]string, len(openIDs))
			for i, oid := range openIDs {
				ph[i] = "?"
				args = append(args, oid)
			}
			query += " WHERE open_id IN (" + strings.Join(ph, ",") + ") OR open_id LIKE ? OR nick LIKE ? OR CAST(id AS CHAR) LIKE ?"
			args = append(args, like, like, like)
		} else {
			query += " WHERE open_id LIKE ? OR nick LIKE ? OR CAST(id AS CHAR) LIKE ?"
			args = append(args, like, like, like)
		}
	}
	query += " ORDER BY id DESC LIMIT 50"
	rows, err := s.gameDB.QueryContext(ctx, query, args...)
	if err != nil {
		writeGMErr(w, 1, err.Error())
		return
	}
	defer rows.Close()
	out := make([]gmPlayer, 0)
	for rows.Next() {
		var p gmPlayer
		var online string
		if err := rows.Scan(&p.ID, &p.OpenID, &p.Nick, &p.Level, &online, &p.ServerID); err != nil {
			writeGMErr(w, 1, err.Error())
			return
		}
		p.Online = parseBoolStr(online)
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		writeGMErr(w, 1, err.Error())
		return
	}
	writeGMOK(w, map[string]any{"players": out})
}

func (s *Server) gmPickServer(ctx context.Context, serverUID int32, serverID int32) (*dbServer, error) {
	if serverUID > 0 {
		sv, err := getServerByID(ctx, s.store.db, serverUID)
		if err != nil {
			return nil, err
		}
		if sv == nil {
			return nil, fmt.Errorf("未找到服务器ID %d", serverUID)
		}
		return sv, nil
	}
	servers, err := listServers(ctx, s.store.db)
	if err != nil {
		return nil, err
	}
	var fallback *dbServer
	for _, sv := range servers {
		if sv.HTTPPort <= 0 || sv.InternalIP == "" {
			continue
		}
		if fallback == nil {
			fallback = sv
		}
		if serverID > 0 && sv.ServerID == serverID {
			return sv, nil
		}
	}
	if fallback == nil {
		return nil, errors.New("未找到可用的游戏服务器配置")
	}
	return fallback, nil
}

func (s *Server) handleGMItems(w http.ResponseWriter, r *http.Request) {
	if s.gmSession(r) == nil {
		writeGMErr(w, 401, "未登录或登录已过期")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	sv, err := s.gmPickServer(ctx, 0, 0)
	if err != nil {
		writeGMErr(w, 1, err.Error())
		return
	}
	resp := x1JsonPost(sv, "/itemCfgApi/update", map[string]any{})
	if resp == nil {
		writeGMErr(w, 1, "游戏服无响应，请确认游戏服已启动")
		return
	}
	if resp.Code != 0 {
		writeGMErr(w, 1, resp.Message)
		return
	}
	items := make([]gmItemCfg, 0)
	if err := json.Unmarshal([]byte(resp.Data), &items); err != nil {
		writeGMErr(w, 1, "解析物品配置失败: "+err.Error())
		return
	}
	writeGMOK(w, map[string]any{"items": items})
}

func (s *Server) handleGMSend(w http.ResponseWriter, r *http.Request) {
	if s.gmSession(r) == nil {
		writeGMErr(w, 401, "未登录或登录已过期")
		return
	}
	if r.Method != http.MethodPost {
		writeGMErr(w, 1, "仅支持 POST")
		return
	}
	var req gmSendReq
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err != nil {
		writeGMErr(w, 1, "请求参数错误: "+err.Error())
		return
	}
	if req.PlayerID <= 0 {
		writeGMErr(w, 1, "请选择要发放的角色")
		return
	}
	if len(req.Items) == 0 {
		writeGMErr(w, 1, "请至少添加一个物品")
		return
	}
	for _, it := range req.Items {
		if it.Item <= 0 || it.Num <= 0 {
			writeGMErr(w, 1, "物品ID和数量必须大于0")
			return
		}
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	var serverID int32
	if s.gameDB != nil {
		err := s.gameDB.QueryRowContext(ctx, "SELECT COALESCE(server_id,0) FROM `player` WHERE id = ? LIMIT 1", req.PlayerID).Scan(&serverID)
		if errors.Is(err, sql.ErrNoRows) {
			writeGMErr(w, 1, fmt.Sprintf("角色 %d 不存在", req.PlayerID))
			return
		}
		if err != nil {
			writeGMErr(w, 1, err.Error())
			return
		}
	}
	sv, err := s.gmPickServer(ctx, req.ServerUID, serverID)
	if err != nil {
		writeGMErr(w, 1, err.Error())
		return
	}
	payload := map[string]any{
		"playerId": req.PlayerID,
		"items":    req.Items,
		"mail":     req.Mail,
		"title":    req.Title,
		"content":  req.Content,
	}
	resp := x1JsonPost(sv, "/gmApi/sendItem", payload)
	if resp == nil {
		writeGMErr(w, 1, "游戏服无响应，请确认游戏服已启动")
		return
	}
	if resp.Code != 0 {
		writeGMErr(w, 1, resp.Message)
		return
	}
	slog.Info("GM 后台发放物品成功", "playerId", req.PlayerID, "items", len(req.Items), "mail", req.Mail)
	writeGMOK(w, nil)
}

const gmHTML = `<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>GM 管理后台</title>
<style>
  * { box-sizing: border-box; }
  body { margin: 0; font-family: -apple-system, "Microsoft YaHei", Arial, sans-serif; background: #f3f5f8; color: #222; }
  header { background: #1f2937; color: #fff; padding: 14px 24px; display: flex; justify-content: space-between; align-items: center; }
  header h1 { margin: 0; font-size: 18px; font-weight: 600; }
  header .user { font-size: 13px; opacity: .85; }
  main { max-width: 1200px; margin: 20px auto; padding: 0 16px; display: grid; grid-template-columns: 1fr 1fr; gap: 16px; }
  .card { background: #fff; border-radius: 8px; padding: 16px; box-shadow: 0 1px 4px rgba(0,0,0,.08); }
  .card h2 { margin: 0 0 12px; font-size: 15px; }
  .full { grid-column: 1 / -1; }
  input, select, textarea, button { font-size: 14px; padding: 7px 10px; border: 1px solid #cfd6e0; border-radius: 5px; outline: none; }
  input:focus, select:focus, textarea:focus { border-color: #3b82f6; }
  button { cursor: pointer; background: #3b82f6; color: #fff; border: none; }
  button:hover { background: #2563eb; }
  button.secondary { background: #e5e7eb; color: #333; }
  button.danger { background: #ef4444; }
  .row { display: flex; gap: 8px; align-items: center; margin-bottom: 10px; flex-wrap: wrap; }
  .grow { flex: 1; min-width: 120px; }
  table { width: 100%; border-collapse: collapse; font-size: 13px; }
  th, td { padding: 7px 8px; border-bottom: 1px solid #eef1f5; text-align: left; }
  th { background: #f8fafc; color: #555; font-weight: 500; }
  tr.selected { background: #e8f0fe; }
  tbody tr { cursor: pointer; }
  .muted { color: #888; font-size: 12px; }
  .scroll { max-height: 260px; overflow: auto; border: 1px solid #eef1f5; border-radius: 5px; }
  .selected-player { background: #eff6ff; border: 1px solid #bfdbfe; border-radius: 6px; padding: 10px 12px; margin-bottom: 12px; font-size: 14px; }
  .login { max-width: 360px; margin: 100px auto; }
  .login input { width: 100%; margin-bottom: 10px; }
  .login button { width: 100%; padding: 9px; }
  .msg { margin-top: 10px; font-size: 13px; white-space: pre-wrap; }
  .msg.ok { color: #059669; }
  .msg.err { color: #dc2626; }
  .hidden { display: none !important; }
  .item-rows td input { width: 80px; }
  .tag { display: inline-block; padding: 1px 6px; border-radius: 3px; font-size: 12px; background: #e5e7eb; }
  .tag.on { background: #d1fae5; color: #065f46; }
  .item-icon { display: inline-flex; width: 28px; height: 28px; border-radius: 7px; align-items: center; justify-content: center; font-size: 16px; line-height: 1; background: #f3f4f6; border: 1px solid #cbd5e1; vertical-align: middle; }
  .item-icon.q1 { border-color: #9ca3af; background: #f3f4f6; }
  .item-icon.q2 { border-color: #34d399; background: #ecfdf5; }
  .item-icon.q3 { border-color: #60a5fa; background: #eff6ff; }
  .item-icon.q4 { border-color: #a78bfa; background: #f5f3ff; }
  .item-icon.q5 { border-color: #fb923c; background: #fff7ed; }
  @media (max-width: 900px) { main { grid-template-columns: 1fr; } }
</style>
</head>
<body>
<header>
  <h1>GM 管理后台</h1>
  <div class="user hidden" id="userBar"><span id="userName"></span> <button class="secondary" style="margin-left:10px" onclick="logout()">退出</button></div>
</header>

<div class="card login" id="loginBox">
  <h2>管理员登录</h2>
  <input id="username" placeholder="用户名" value="admin">
  <input id="password" type="password" placeholder="密码" onkeydown="if(event.key==='Enter')login()">
  <button onclick="login()">登录</button>
  <div class="msg err" id="loginMsg"></div>
</div>

<main id="app" class="hidden">
  <section class="card">
    <h2>1. 查找角色</h2>
    <div class="row">
      <input class="grow" id="playerKeyword" placeholder="输入 openId / 角色名 / 角色ID" onkeydown="if(event.key==='Enter')searchPlayers()">
      <button onclick="searchPlayers()">搜索</button>
    </div>
    <div class="scroll">
      <table>
        <thead><tr><th>角色ID</th><th>openId</th><th>角色名</th><th>等级</th><th>区服</th><th>状态</th></tr></thead>
        <tbody id="playerList"><tr><td colspan="6" class="muted">请输入条件搜索</td></tr></tbody>
      </table>
    </div>
  </section>

  <section class="card">
    <h2>2. 选择物品</h2>
    <div class="row">
      <input class="grow" id="itemKeyword" placeholder="按物品ID或名称搜索" oninput="renderItems()">
    </div>
    <div class="scroll">
      <table>
        <thead><tr><th style="width:48px">图标</th><th>物品ID</th><th>物品名称</th><th>操作</th></tr></thead>
        <tbody id="itemList"><tr><td colspan="4" class="muted">正在加载物品配置...</td></tr></tbody>
      </table>
    </div>
  </section>

  <section class="card full">
    <h2>3. 发放物品</h2>
    <div class="selected-player" id="selectedPlayer">尚未选择角色，请先在上方搜索并点击一个角色</div>
    <table class="item-rows">
      <thead><tr><th style="width:48px">图标</th><th>物品ID</th><th>物品名称</th><th>数量</th><th>操作</th></tr></thead>
      <tbody id="sendItems"><tr><td colspan="5" class="muted">尚未添加物品，请点击上方物品列表的“添加”</td></tr></tbody>
    </table>
    <div class="row" style="margin-top:12px">
      <label><input type="radio" name="sendMode" value="bag" checked onchange="toggleMailFields()"> 直接发放到背包</label>
      <label><input type="radio" name="sendMode" value="mail" onchange="toggleMailFields()"> 邮件发放</label>
    </div>
    <div id="mailFields" class="hidden">
      <div class="row">
        <input class="grow" id="mailTitle" placeholder="邮件标题（默认：GM 物品发放）">
      </div>
      <div class="row">
        <textarea class="grow" id="mailContent" rows="2" placeholder="邮件内容（默认：GM 发放物品，请查收附件）"></textarea>
      </div>
    </div>
    <div class="row">
      <button onclick="sendItems()">确认发放</button>
      <button class="secondary" onclick="clearItems()">清空物品</button>
    </div>
    <div class="msg" id="sendMsg"></div>
  </section>
</main>

<script>
var token = localStorage.getItem('gm_token') || '';
var allItems = [];
var selectedPlayer = null;
var sendList = [];

function api(path, opts) {
  opts = opts || {};
  opts.headers = opts.headers || {};
  if (token) opts.headers['token'] = token;
  if (opts.body && typeof opts.body !== 'string') {
    opts.headers['Content-Type'] = 'application/json';
    opts.body = JSON.stringify(opts.body);
  }
  return fetch(path, opts).then(function (r) { return r.json(); });
}

function showLogin() {
  document.getElementById('loginBox').classList.remove('hidden');
  document.getElementById('app').classList.add('hidden');
  document.getElementById('userBar').classList.add('hidden');
}

function showApp() {
  document.getElementById('loginBox').classList.add('hidden');
  document.getElementById('app').classList.remove('hidden');
  document.getElementById('userBar').classList.remove('hidden');
  document.getElementById('userName').textContent = localStorage.getItem('gm_user') || 'admin';
}

function login() {
  var u = document.getElementById('username').value.trim();
  var p = document.getElementById('password').value;
  var msg = document.getElementById('loginMsg');
  msg.textContent = '';
  api('api/login', { method: 'POST', body: { username: u, password: p }, headers: {} }).then(function (res) {
    if (res.code !== 0) { msg.textContent = res.message || '登录失败'; return; }
    token = res.data.token;
    localStorage.setItem('gm_token', token);
    localStorage.setItem('gm_user', res.data.name || u);
    showApp();
    searchPlayers();
    loadItems();
  }).catch(function (e) { msg.textContent = '请求失败：' + e; });
}

function logout() {
  token = '';
  localStorage.removeItem('gm_token');
  localStorage.removeItem('gm_user');
  showLogin();
}

function esc(s) {
  return String(s == null ? '' : s).replace(/[&<>"']/g, function (c) {
    return { '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c];
  });
}

function searchPlayers() {
  var kw = document.getElementById('playerKeyword').value.trim();
  api('api/players?keyword=' + encodeURIComponent(kw)).then(function (res) {
    if (res.code === 401) { showLogin(); return; }
    var tb = document.getElementById('playerList');
    if (res.code !== 0) { tb.innerHTML = '<tr><td colspan="6" class="muted">' + esc(res.message) + '</td></tr>'; return; }
    var list = (res.data && res.data.players) || [];
    if (!list.length) { tb.innerHTML = '<tr><td colspan="6" class="muted">没有找到角色</td></tr>'; return; }
    tb.innerHTML = list.map(function (p) {
      var cls = selectedPlayer && selectedPlayer.id === p.id ? ' class="selected"' : '';
      return '<tr' + cls + ' onclick="selectPlayer(' + p.id + ')"><td>' + p.id + '</td><td>' + esc(p.openId) + '</td><td>' + esc(p.nick) + '</td><td>' + p.level + '</td><td>S' + p.serverId + '</td><td><span class="tag ' + (p.online ? 'on' : '') + '">' + (p.online ? '在线' : '离线') + '</span></td></tr>';
    }).join('');
  });
}

function selectPlayer(id) {
  api('api/players?keyword=' + id).then(function (res) {
    if (res.code !== 0 || !res.data || !res.data.players) return;
    var list = res.data.players;
    for (var i = 0; i < list.length; i++) {
      if (list[i].id === id) { selectedPlayer = list[i]; break; }
    }
    if (!selectedPlayer) return;
    document.getElementById('selectedPlayer').innerHTML =
      '已选择：<b>' + esc(selectedPlayer.nick) + '</b>（角色ID ' + selectedPlayer.id + '，openId：' + esc(selectedPlayer.openId) + '，等级 ' + selectedPlayer.level + '，区服 S' + selectedPlayer.serverId + '，' + (selectedPlayer.online ? '在线' : '离线') + '）';
    searchPlayers();
  });
}

function kindIcon(kind) {
  var icons = { 1: '🪙', 2: '💎', 3: '⭐', 4: '🪵', 5: '🔮', 6: '🪨', 7: '👑', 8: '🏅', 9: '🏅', 10: '🏅', 11: '🏅', 12: '🏅', 100: '🧙', 200: '🎁', 300: '⚔️', 400: '🐾', 500: '📦' };
  return icons[kind] || '📦';
}

function itemIconHtml(it) {
  var q = it.quality || 1;
  if (q < 1) q = 1;
  if (q > 5) q = 5;
  return '<span class="item-icon q' + q + '">' + kindIcon(it.kind) + '</span>';
}

function loadItems() {
  api('api/items').then(function (res) {
    var tb = document.getElementById('itemList');
    if (res.code === 401) { showLogin(); return; }
    if (res.code !== 0) { tb.innerHTML = '<tr><td colspan="4" class="muted">' + esc(res.message) + '</td></tr>'; return; }
    allItems = (res.data && res.data.items) || [];
    renderItems();
  }).catch(function (e) {
    document.getElementById('itemList').innerHTML = '<tr><td colspan="4" class="muted">加载失败：' + esc(e) + '</td></tr>';
  });
}

function renderItems() {
  var kw = document.getElementById('itemKeyword').value.trim().toLowerCase();
  var tb = document.getElementById('itemList');
  var list = allItems;
  if (kw) {
    list = allItems.filter(function (it) {
      return String(it.id).indexOf(kw) >= 0 || String(it.name || '').toLowerCase().indexOf(kw) >= 0;
    });
  }
  if (!list.length) { tb.innerHTML = '<tr><td colspan="4" class="muted">没有匹配的物品</td></tr>'; return; }
  tb.innerHTML = list.slice(0, 100).map(function (it) {
    return '<tr><td>' + itemIconHtml(it) + '</td><td>' + it.id + '</td><td>' + esc(it.name) + '</td><td><button class="secondary" onclick="addItem(' + it.id + ')">添加</button></td></tr>';
  }).join('');
}

function addItem(id) {
  for (var i = 0; i < sendList.length; i++) {
    if (sendList[i].item === id) { return; }
  }
  var cfg = null;
  for (var j = 0; j < allItems.length; j++) {
    if (allItems[j].id === id) { cfg = allItems[j]; break; }
  }
  if (!cfg) return;
  sendList.push({ item: cfg.id, name: cfg.name, kind: cfg.kind, quality: cfg.quality, num: 1 });
  renderSendList();
}

function changeNum(idx, val) {
  var n = parseInt(val, 10);
  sendList[idx].num = isNaN(n) || n < 1 ? 1 : n;
}

function removeItem(idx) {
  sendList.splice(idx, 1);
  renderSendList();
}

function clearItems() {
  sendList = [];
  renderSendList();
}

function renderSendList() {
  var tb = document.getElementById('sendItems');
  if (!sendList.length) { tb.innerHTML = '<tr><td colspan="5" class="muted">尚未添加物品，请点击上方物品列表的“添加”</td></tr>'; return; }
  tb.innerHTML = sendList.map(function (it, idx) {
    return '<tr><td>' + itemIconHtml(it) + '</td><td>' + it.item + '</td><td>' + esc(it.name) + '</td><td><input type="number" min="1" value="' + it.num + '" onchange="changeNum(' + idx + ', this.value)"></td><td><button class="danger" onclick="removeItem(' + idx + ')">移除</button></td></tr>';
  }).join('');
}

function toggleMailFields() {
  var mail = document.querySelector('input[name="sendMode"]:checked').value === 'mail';
  document.getElementById('mailFields').classList.toggle('hidden', !mail);
}

function sendItems() {
  var msg = document.getElementById('sendMsg');
  msg.className = 'msg';
  msg.textContent = '';
  if (!selectedPlayer) { msg.className = 'msg err'; msg.textContent = '请先搜索并选择一个角色'; return; }
  if (!sendList.length) { msg.className = 'msg err'; msg.textContent = '请先添加至少一个物品'; return; }
  var mail = document.querySelector('input[name="sendMode"]:checked').value === 'mail';
  var body = {
    playerId: selectedPlayer.id,
    items: sendList.map(function (it) { return { item: it.item, num: it.num }; }),
    mail: mail,
    title: document.getElementById('mailTitle').value,
    content: document.getElementById('mailContent').value
  };
  api('api/send', { method: 'POST', body: body }).then(function (res) {
    if (res.code === 401) { showLogin(); return; }
    if (res.code !== 0) { msg.className = 'msg err'; msg.textContent = '发放失败：' + (res.message || '未知错误'); return; }
    msg.className = 'msg ok';
    msg.textContent = '发放成功：已给角色 ' + selectedPlayer.nick + '（ID ' + selectedPlayer.id + '）发放 ' + sendList.length + ' 种物品' + (mail ? '（邮件）' : '（直接到背包）');
    sendList = [];
    renderSendList();
  }).catch(function (e) { msg.className = 'msg err'; msg.textContent = '请求失败：' + e; });
}

if (token) { showApp(); searchPlayers(); loadItems(); } else { showLogin(); }
</script>
</body>
</html>
`
