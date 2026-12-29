package backstage

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"regexp"
	"strings"
	"time"
)

var accountUsernameRe = regexp.MustCompile(`^[A-Za-z0-9_]{3,32}$`)

type accountReq struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type accountResp struct {
	Username string `json:"username"`
	OpenID   string `json:"openId"`
}

func registerAccount(s *Server) {
	s.mux.HandleFunc("/account", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/account/", http.StatusFound)
	})
	s.mux.HandleFunc("/account/", s.handleAccountPage)
	s.mux.HandleFunc("/account/api/register", s.handleAccountRegister)
	s.mux.HandleFunc("/account/api/login", s.handleAccountLogin)
}

func (s *Server) ensureAccountTable(ctx context.Context) error {
	_, err := s.store.db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS account (
		id BIGINT NOT NULL AUTO_INCREMENT,
		username VARCHAR(64) NOT NULL,
		password_hash VARCHAR(128) NOT NULL,
		open_id VARCHAR(128) NOT NULL,
		created_at DATETIME NULL,
		last_login_at DATETIME NULL,
		PRIMARY KEY (id),
		UNIQUE KEY uk_account_username (username),
		UNIQUE KEY uk_account_open_id (open_id)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`)
	return err
}

func accountHash(password string) string {
	sum := sha256.Sum256([]byte("blyx-go:" + password))
	return hex.EncodeToString(sum[:])
}

func newAccountOpenID() (string, error) {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return "acc_" + hex.EncodeToString(b), nil
}

func (s *Server) handleAccountPage(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/account/" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(accountHTML))
}

func parseAccountReq(w http.ResponseWriter, r *http.Request) accountReq {
	var req accountReq
	if strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
		_ = json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req)
	} else {
		_ = r.ParseForm()
		req.Username = r.FormValue("username")
		req.Password = r.FormValue("password")
	}
	req.Username = strings.TrimSpace(req.Username)
	return req
}

func (s *Server) handleAccountRegister(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeGMErr(w, 1, "仅支持 POST")
		return
	}
	req := parseAccountReq(w, r)
	if !accountUsernameRe.MatchString(req.Username) {
		writeGMErr(w, 1, "用户名需为 3-32 位字母、数字或下划线")
		return
	}
	if len(req.Password) < 6 || len(req.Password) > 64 {
		writeGMErr(w, 1, "密码长度需为 6-64 位")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	var exists int
	err := s.store.db.QueryRowContext(ctx, "SELECT COUNT(1) FROM account WHERE username = ?", req.Username).Scan(&exists)
	if err != nil {
		writeGMErr(w, 1, err.Error())
		return
	}
	if exists > 0 {
		writeGMErr(w, 1, "用户名已存在")
		return
	}
	var openID string
	for i := 0; i < 5; i++ {
		openID, err = newAccountOpenID()
		if err != nil {
			writeGMErr(w, 1, err.Error())
			return
		}
		err = s.store.db.QueryRowContext(ctx, "SELECT COUNT(1) FROM account WHERE open_id = ?", openID).Scan(&exists)
		if err != nil {
			writeGMErr(w, 1, err.Error())
			return
		}
		if exists == 0 {
			break
		}
		openID = ""
	}
	if openID == "" {
		writeGMErr(w, 1, "生成账号标识失败，请重试")
		return
	}
	now := time.Now().Truncate(time.Second)
	_, err = s.store.db.ExecContext(ctx,
		"INSERT INTO account (username, password_hash, open_id, created_at, last_login_at) VALUES (?,?,?,?,?)",
		req.Username, accountHash(req.Password), openID, now, now)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "duplicate") {
			writeGMErr(w, 1, "用户名已存在")
			return
		}
		writeGMErr(w, 1, err.Error())
		return
	}
	slog.Info("account registered", "username", req.Username, "openId", openID)
	writeGMOK(w, accountResp{Username: req.Username, OpenID: openID})
}

func (s *Server) handleAccountLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeGMErr(w, 1, "仅支持 POST")
		return
	}
	req := parseAccountReq(w, r)
	if req.Username == "" || req.Password == "" {
		writeGMErr(w, 1, "请输入用户名和密码")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	var username, hash, openID string
	err := s.store.db.QueryRowContext(ctx,
		"SELECT username, password_hash, open_id FROM account WHERE username = ? LIMIT 1", req.Username).
		Scan(&username, &hash, &openID)
	if errors.Is(err, sql.ErrNoRows) {
		writeGMErr(w, 1, "用户名或密码错误")
		return
	}
	if err != nil {
		writeGMErr(w, 1, err.Error())
		return
	}
	if hash != accountHash(req.Password) {
		writeGMErr(w, 1, "用户名或密码错误")
		return
	}
	_, _ = s.store.db.ExecContext(ctx, "UPDATE account SET last_login_at = ? WHERE username = ?",
		time.Now().Truncate(time.Second), username)
	writeGMOK(w, accountResp{Username: username, OpenID: openID})
}

const accountHTML = `<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>百练英雄 - 账号登录</title>
<style>
  * { box-sizing: border-box; }
  body { margin: 0; min-height: 100vh; display: flex; align-items: center; justify-content: center; font-family: -apple-system, "Microsoft YaHei", Arial, sans-serif; background: radial-gradient(ellipse at center, #2a2f3a 0%, #12141a 100%); color: #e5e7eb; }
  .card { width: 360px; max-width: calc(100vw - 32px); background: #fff; color: #222; border-radius: 14px; padding: 28px 24px; box-shadow: 0 14px 50px rgba(0,0,0,.55); }
  h1 { margin: 0 0 6px; font-size: 22px; text-align: center; }
  .sub { text-align: center; color: #6b7280; font-size: 13px; margin-bottom: 18px; }
  .tabs { display: flex; background: #f3f4f6; border-radius: 8px; padding: 4px; margin-bottom: 18px; }
  .tabs button { flex: 1; border: none; background: transparent; color: #4b5563; padding: 8px; border-radius: 6px; cursor: pointer; font-size: 14px; }
  .tabs button.active { background: #fff; color: #111827; font-weight: 600; box-shadow: 0 1px 3px rgba(0,0,0,.12); }
  input { width: 100%; padding: 10px 12px; margin-bottom: 12px; border: 1px solid #d1d5db; border-radius: 7px; font-size: 14px; outline: none; }
  input:focus { border-color: #3b82f6; }
  .submit { width: 100%; padding: 11px; border: none; border-radius: 7px; background: #3b82f6; color: #fff; font-size: 15px; cursor: pointer; }
  .submit:hover { background: #2563eb; }
  .submit:disabled { background: #93c5fd; cursor: default; }
  .msg { min-height: 20px; margin-top: 10px; font-size: 13px; color: #dc2626; text-align: center; }
  .msg.ok { color: #059669; }
  .hidden { display: none !important; }
  .foot { margin-top: 14px; text-align: center; font-size: 12px; color: #9ca3af; }
</style>
</head>
<body>
<div class="card">
  <h1>百练英雄</h1>
  <div class="sub" id="subTitle">注册或登录账号后进入游戏</div>

  <div id="formArea">
    <div class="tabs">
      <button id="tabLogin" class="active" onclick="switchTab('login')">登录</button>
      <button id="tabRegister" onclick="switchTab('register')">注册</button>
    </div>
    <div id="loginForm">
      <input id="loginUser" placeholder="用户名" autocomplete="username">
      <input id="loginPass" type="password" placeholder="密码" autocomplete="current-password" onkeydown="if(event.key==='Enter')doLogin()">
      <button class="submit" id="loginBtn" onclick="doLogin()">登录</button>
    </div>
    <div id="registerForm" class="hidden">
      <input id="regUser" placeholder="用户名（3-32 位字母/数字/下划线）" autocomplete="username">
      <input id="regPass" type="password" placeholder="密码（至少 6 位）" autocomplete="new-password">
      <input id="regPass2" type="password" placeholder="确认密码" autocomplete="new-password" onkeydown="if(event.key==='Enter')doRegister()">
      <button class="submit" id="regBtn" onclick="doRegister()">注册并进入游戏</button>
    </div>
    <div class="msg" id="msg"></div>
  </div>

  <div id="loggedArea" class="hidden">
    <div class="sub" id="loggedInfo"></div>
    <button class="submit" onclick="enterGame()">进入游戏</button>
    <div class="foot"><a href="javascript:logoutAccount()">切换账号</a></div>
  </div>
</div>
<script>
var currentTab = 'login';
function $(id) { return document.getElementById(id); }
function setMsg(text, ok) { var m = $('msg'); m.textContent = text || ''; m.className = 'msg' + (ok ? ' ok' : ''); }
function switchTab(tab) {
  currentTab = tab;
  $('loginForm').classList.toggle('hidden', tab !== 'login');
  $('registerForm').classList.toggle('hidden', tab !== 'register');
  $('tabLogin').classList.toggle('active', tab === 'login');
  $('tabRegister').classList.toggle('active', tab === 'register');
  setMsg('');
}
function post(path, body) {
  return fetch(path, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) }).then(function (r) { return r.json(); });
}
function saveAndEnter(res) {
  if (res.code !== 0) { setMsg(res.message || '操作失败'); return; }
  localStorage.setItem('blyx_account', JSON.stringify({ username: res.data.username, openId: res.data.openId }));
  var openId = res.data.openId;
  window.location.href = '/?openId=' + encodeURIComponent(openId);
}
function doLogin() {
  var u = $('loginUser').value.trim(), p = $('loginPass').value;
  if (!u || !p) { setMsg('请输入用户名和密码'); return; }
  setMsg('');
  $('loginBtn').disabled = true;
  post('/account/api/login', { username: u, password: p }).then(function (res) {
    $('loginBtn').disabled = false;
    saveAndEnter(res);
  }).catch(function (e) { $('loginBtn').disabled = false; setMsg('请求失败：' + e); });
}
function doRegister() {
  var u = $('regUser').value.trim(), p = $('regPass').value, p2 = $('regPass2').value;
  if (!u || !p) { setMsg('请输入用户名和密码'); return; }
  if (p.length < 6) { setMsg('密码至少 6 位'); return; }
  if (p !== p2) { setMsg('两次输入的密码不一致'); return; }
  setMsg('');
  $('regBtn').disabled = true;
  post('/account/api/register', { username: u, password: p }).then(function (res) {
    $('regBtn').disabled = false;
    saveAndEnter(res);
  }).catch(function (e) { $('regBtn').disabled = false; setMsg('请求失败：' + e); });
}
function enterGame() {
  try {
    var a = JSON.parse(localStorage.getItem('blyx_account') || 'null');
    if (a && a.openId) { window.location.href = '/?openId=' + encodeURIComponent(a.openId); return; }
  } catch (e) {}
  showLoginForm();
}
function logoutAccount() {
  localStorage.removeItem('blyx_account');
  showLoginForm();
}
function showLoginForm() {
  $('loggedArea').classList.add('hidden');
  $('formArea').classList.remove('hidden');
  $('subTitle').textContent = '注册或登录账号后进入游戏';
  setMsg('');
}
(function () {
  try {
    var a = JSON.parse(localStorage.getItem('blyx_account') || 'null');
    if (a && a.openId && a.username) {
      $('formArea').classList.add('hidden');
      $('loggedArea').classList.remove('hidden');
      $('subTitle').textContent = '欢迎回来';
      $('loggedInfo').textContent = '已登录账号：' + a.username;
    }
  } catch (e) {}
})();
</script>
</body>
</html>
`
