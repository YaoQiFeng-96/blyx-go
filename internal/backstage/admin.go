package backstage

import (
	"context"
	"crypto/md5"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

func adminInternal(where string, err error) *adminError {
	slog.Error("backstage internal error", "where", where, "err", err)
	return &adminError{Code: 10002, Message: "处理请求失败"}
}

// adminError mirrors gaming-backstage BusinessException: code from WebCode /
// TipsCode and a message formatted with String.format.
type adminError struct {
	Code    int32
	Message string
}

func (e *adminError) Error() string { return e.Message }

func adminErr(code int32, format string, args ...any) *adminError {
	// Java String.format("%s", arg) accepts any type; substitute %s with
	// fmt.Sprint so long/int params format like Java.
	msg := format
	for _, a := range args {
		i := strings.Index(msg, "%s")
		if i < 0 {
			break
		}
		msg = msg[:i] + fmt.Sprint(a) + msg[i+2:]
	}
	return &adminError{Code: code, Message: msg}
}

// WebCode ported from gaming-backstage WebCode.java.
const (
	WebUserNotFound       int32 = 1001
	WebUserPwdError       int32 = 1002
	WebUsernameEmpty      int32 = 1003
	WebUserLevelLack      int32 = 1004
	WebUserFunctionNotEx  int32 = 1005
	WebUserFunctionLack   int32 = 1006
	WebUserContextMiss    int32 = 1007
	WebUserUnUsable       int32 = 1008
	WebUserSuperDontGrant int32 = 1009
	WebUserOldPwdWrong    int32 = 1010
	WebUserNewPwdEmpty    int32 = 1011
	WebUserConfirmNotMix  int32 = 1012
	WebMenuSystemMiss     int32 = 2001
	WebMenuModuleMiss     int32 = 2002
	WebMenuFunctionMiss   int32 = 2003
)

type adminSession struct {
	UserID int64
	Name   string
	Token  string
}

type adminHandler func(w http.ResponseWriter, r *http.Request, form url.Values, sess *adminSession) *adminError

func md5Hex(s string) string {
	sum := md5.Sum([]byte(s))
	return hex.EncodeToString(sum[:])
}

func genToken() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func (s *Server) addSession(sess *adminSession) {
	s.adminMu.Lock()
	defer s.adminMu.Unlock()
	if old, ok := s.adminUserTokens[sess.UserID]; ok {
		delete(s.adminTokens, old)
	}
	s.adminUserTokens[sess.UserID] = sess.Token
	s.adminTokens[sess.Token] = sess
}

func (s *Server) getSession(token string) *adminSession {
	if token == "" {
		return nil
	}
	s.adminMu.RLock()
	defer s.adminMu.RUnlock()
	return s.adminTokens[token]
}

func writeAdminOK(w http.ResponseWriter, data any) {
	writeJSON(w, result{Code: 0, Message: "SUCCESS", Data: data})
}

func writeAdminError(w http.ResponseWriter, err *adminError) {
	writeJSON(w, result{Code: err.Code, Message: err.Message, Data: ""})
}

// parseAdminForm merges URL query + urlencoded/multipart form fields
// (Spring MVC form binding; the admin Vue sends FormData).
func parseAdminForm(r *http.Request) url.Values {
	vals := make(url.Values)
	for k, vs := range r.URL.Query() {
		vals[k] = append(vals[k], vs...)
	}
	ct := r.Header.Get("Content-Type")
	if strings.HasPrefix(ct, "multipart/form-data") {
		_ = r.ParseMultipartForm(32 << 20)
		if r.MultipartForm != nil {
			for k, vs := range r.MultipartForm.Value {
				vals[k] = append(vals[k], vs...)
			}
		}
	} else {
		_ = r.ParseForm()
		for k, vs := range r.PostForm {
			vals[k] = append(vals[k], vs...)
		}
	}
	return vals
}

func formString(v url.Values, key string) string {
	if vs := v[key]; len(vs) > 0 {
		return vs[0]
	}
	return ""
}

func formInt64(v url.Values, key string) int64 {
	n, _ := strconv.ParseInt(strings.TrimSpace(formString(v, key)), 10, 64)
	return n
}

func formInt(v url.Values, key string) int {
	return int(formInt64(v, key))
}

func formBool(v url.Values, key string) bool {
	s := strings.ToLower(strings.TrimSpace(formString(v, key)))
	switch s {
	case "true", "on", "yes", "1":
		return true
	}
	return false
}

// formList mirrors Spring's String->Collection converter (comma separated)
// over multipart/form fields and repeated parameters.
func formList(v url.Values, key string) []string {
	var raw []string
	raw = append(raw, v[key]...)
	raw = append(raw, v[key+"[]"]...)
	out := make([]string, 0, len(raw))
	for _, item := range raw {
		for _, part := range strings.Split(item, ",") {
			if part == "" {
				continue
			}
			out = append(out, part)
		}
	}
	return out
}

func formatFormParam(form url.Values) string {
	b, err := json.Marshal(map[string][]string(form))
	if err != nil {
		return "{}"
	}
	return string(b)
}

// pageN reproduces PageUtil.pageN (page/limit as ints, page starts at 1).
func pageN[T any](list []T, page, pageSize int) []T {
	start := (page - 1) * pageSize
	end := page * pageSize
	out := make([]T, 0)
	for i := start; i < end && i < len(list); i++ {
		if i >= 0 {
			out = append(out, list[i])
		}
	}
	return out
}

// pageNQuery mirrors QuerySet.limit + PageUtil.pageN (page<=0 -> 1,
// pageSize<=0 -> 50) used by controllers that build a QuerySet.
func pageNQuery[T any](list []T, page, pageSize int) []T {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 50
	}
	return pageN(list, page, pageSize)
}

func (s *Server) registerAdminRoute(path, controller string, h adminHandler) {
	s.adminAuth[path] = controller
	s.mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		s.dispatchAdmin(w, r, path, h)
	})
}

func (s *Server) dispatchAdmin(w http.ResponseWriter, r *http.Request, path string, h adminHandler) {
	form := parseAdminForm(r)
	if strings.HasSuffix(path, ".gate") {
		if err := h(w, r, form, nil); err != nil {
			writeAdminError(w, err)
		}
		return
	}
	sess := s.getSession(r.Header.Get("token"))
	if sess == nil {
		// AuthorityInterceptor.preHandle returns false -> empty 200 response.
		w.WriteHeader(http.StatusOK)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	param := formatFormParam(form)
	uri := r.URL.Path

	if strings.HasSuffix(path, ".do") {
		s.insertUserLog(ctx, sess, uri, param)
		if err := h(w, r, form, sess); err != nil {
			writeAdminError(w, err)
		}
		return
	}
	if strings.HasSuffix(path, ".auth") || strings.HasSuffix(path, ".authw") {
		s.insertUserLog(ctx, sess, uri, param)
		u, err := s.store.getUserByID(ctx, sess.UserID)
		if err != nil {
			writeAdminError(w, adminInternal("admin.user", err))
			return
		}
		if u == nil {
			w.WriteHeader(http.StatusOK)
			return
		}
		if !u.SuperUser {
			authClazz := s.adminAuth[path]
			funcs, err := listFunctionMenus(ctx, s.store.db)
			if err != nil {
				writeAdminError(w, adminInternal("admin.functionMenus", err))
				return
			}
			var fm *dbFunctionMenu
			for _, f := range funcs {
				if f.AuthClazz == authClazz {
					fm = f
					break
				}
			}
			if fm == nil {
				w.WriteHeader(http.StatusOK)
				return
			}
			ufs, err := s.store.listUserFunctions(ctx, sess.UserID)
			if err != nil {
				writeAdminError(w, adminInternal("admin.userFunctions", err))
				return
			}
			var uf *dbUserFunction
			for _, x := range ufs {
				if x.FunctionID == fm.ID {
					uf = x
					break
				}
			}
			if uf == nil || (strings.HasSuffix(path, ".authw") && !uf.Writee) {
				w.WriteHeader(http.StatusOK)
				return
			}
		}
		if err := h(w, r, form, sess); err != nil {
			writeAdminError(w, err)
		}
		return
	}
	if err := h(w, r, form, sess); err != nil {
		writeAdminError(w, err)
	}
}

// ---- framework endpoints (LoginController / UserController / ...) ----

func registerAdminFramework(s *Server) {
	s.registerAdminRoute("/login.gate", "LoginController", s.handleLogin)
	s.registerAdminRoute("/menu.do", "LoginController", s.handleMenu)
	s.registerAdminRoute("/changePasssword.do", "LoginController", s.handleChangePassword)

	s.registerAdminRoute("/user/data.auth", "UserController", s.handleUserData)
	s.registerAdminRoute("/user/save.authw", "UserController", s.handleUserSave)
	s.registerAdminRoute("/user/delete.authw", "UserController", s.handleUserDelete)

	s.registerAdminRoute("/userfunction/data.auth", "UserFunctionController", s.handleUserFunctionData)
	s.registerAdminRoute("/userfunction/save.authw", "UserFunctionController", s.handleUserFunctionSave)
	s.registerAdminRoute("/userfunction/options.auth", "UserFunctionController", s.handleUserFunctionOptions)

	s.registerAdminRoute("/userlog/data.auth", "UserLogController", s.handleUserLogData)

	s.registerAdminRoute("/systemmenu/data.auth", "SystemMenuController", s.handleSystemMenuData)
	s.registerAdminRoute("/systemmenu/update.authw", "SystemMenuController", s.handleSystemMenuUpdate)
	s.registerAdminRoute("/modulemenu/data.auth", "ModuleMenuController", s.handleModuleMenuData)
	s.registerAdminRoute("/modulemenu/update.authw", "ModuleMenuController", s.handleModuleMenuUpdate)
	s.registerAdminRoute("/functionmenu/data.auth", "FunctionMenuController", s.handleFunctionMenuData)
	s.registerAdminRoute("/functionmenu/update.authw", "FunctionMenuController", s.handleFunctionMenuUpdate)

	s.registerAdminRoute("/apidoc/data.auth", "ApiDocController", s.handleApiDocData)
}

// POST /login.gate
func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	username, hasUser := form["username"]
	password, hasPwd := form["password"]
	if !hasUser || !hasPwd || len(username) == 0 || len(password) == 0 {
		return adminErr(WebUsernameEmpty, "用户名不能为空")
	}
	uname, pwdPlain := username[0], password[0]
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	u, err := s.store.getUserByName(ctx, uname)
	if err != nil {
		return adminInternal("login.getUser", err)
	}
	if u == nil {
		return adminErr(WebUsernameEmpty, "用户名不能为空")
	}
	if u.Password != md5Hex(pwdPlain) {
		return adminErr(WebUserPwdError, "密码不正确")
	}
	if !u.Usable {
		return adminErr(WebUserUnUsable, "该用户已被停用")
	}
	sess := &adminSession{UserID: u.ID, Name: u.Name, Token: genToken()}
	s.addSession(sess)
	if err := s.initCurrChannel(ctx, u); err != nil {
		slog.Warn("init curr channel failed", "err", err)
	}
	s.insertUserLog(ctx, sess, r.URL.Path, formatFormParam(form))
	writeAdminOK(w, map[string]string{"token": sess.Token})
	return nil
}

type menuMetaJSON struct {
	Title string `json:"title"`
	Icon  string `json:"icon"`
}

type menuNodeJSON struct {
	Name       string          `json:"name"`
	Path       string          `json:"path"`
	Meta       menuMetaJSON    `json:"meta"`
	Component  string          `json:"component"`
	AlwaysShow *bool           `json:"alwaysShow,omitempty"`
	Children   []*menuNodeJSON `json:"children,omitempty"`
}

type userMenuJSON struct {
	Username    string          `json:"username"`
	SystemMenus []*menuNodeJSON `json:"systemMenus"`
}

func strOrEmpty(s string) string { return s }

func buildUserMenu(username string, systems []*dbSystemMenu, modules []*dbModuleMenu, functions []*dbFunctionMenu) userMenuJSON {
	// stable sort helpers (Java uses Collections.sort stable with pre-sorted by id input)
	sysList := append([]*dbSystemMenu{}, systems...)
	for i := 1; i < len(sysList); i++ {
		for j := i; j > 0 && sysList[j].Sort < sysList[j-1].Sort; j-- {
			sysList[j], sysList[j-1] = sysList[j-1], sysList[j]
		}
	}
	sysByID := make(map[int64]*dbSystemMenu, len(sysList))
	for _, m := range sysList {
		sysByID[m.ID] = m
	}
	modBySys := map[int64][]*dbModuleMenu{}
	for _, m := range modules {
		modBySys[m.SystemID] = append(modBySys[m.SystemID], m)
	}
	modByID := map[int64]*dbModuleMenu{}
	for _, m := range modules {
		modByID[m.ID] = m
	}
	funcByMod := map[int64][]*dbFunctionMenu{}
	for _, f := range functions {
		funcByMod[f.ModuleID] = append(funcByMod[f.ModuleID], f)
	}
	out := userMenuJSON{Username: username, SystemMenus: make([]*menuNodeJSON, 0)}
	for _, sm := range sysList {
		snode := &menuNodeJSON{
			Name:      strOrEmpty(sm.RouteName),
			Path:      strOrEmpty(sm.RoutePath),
			Meta:      menuMetaJSON{Title: sm.Title, Icon: strOrEmpty(sm.Icon)},
			Component: strOrEmpty(sm.Component),
			Children:  make([]*menuNodeJSON, 0),
		}
		mods := modBySys[sm.ID]
		if len(mods) > 0 {
			// stable sort by sort
			for i := 1; i < len(mods); i++ {
				for j := i; j > 0 && mods[j].Sort < mods[j-1].Sort; j-- {
					mods[j], mods[j-1] = mods[j-1], mods[j]
				}
			}
			for _, mm := range mods {
				always := true
				mnode := &menuNodeJSON{
					Name:       strOrEmpty(mm.RouteName),
					Path:       strOrEmpty(mm.RoutePath),
					Meta:       menuMetaJSON{Title: mm.Title, Icon: strOrEmpty(mm.Icon)},
					Component:  strOrEmpty(mm.Component),
					AlwaysShow: &always,
					Children:   make([]*menuNodeJSON, 0),
				}
				fns := funcByMod[mm.ID]
				for i := 1; i < len(fns); i++ {
					for j := i; j > 0 && fns[j].Sort < fns[j-1].Sort; j-- {
						fns[j], fns[j-1] = fns[j-1], fns[j]
					}
				}
				for _, fm := range fns {
					comp := sm.RouteName + "/" + mm.RouteName + "/" + fm.RouteName
					mnode.Children = append(mnode.Children, &menuNodeJSON{
						Name:      strOrEmpty(fm.RouteName),
						Path:      strOrEmpty(fm.RoutePath),
						Meta:      menuMetaJSON{Title: fm.Title, Icon: strOrEmpty(fm.Icon)},
						Component: comp,
					})
				}
				snode.Children = append(snode.Children, mnode)
			}
		}
		out.SystemMenus = append(out.SystemMenus, snode)
	}
	_ = sysByID
	_ = modByID
	return out
}

// POST /menu.do
func (s *Server) handleMenu(w http.ResponseWriter, r *http.Request, _ url.Values, sess *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	u, err := s.store.getUserByID(ctx, sess.UserID)
	if err != nil {
		return adminInternal("menu.getUser", err)
	}
	if u == nil {
		return adminErr(WebUserContextMiss, "还没有完成登录验证")
	}
	systems, err := listSystemMenus(ctx, s.store.db)
	if err != nil {
		return adminInternal("menu.systems", err)
	}
	modules, err := listModuleMenus(ctx, s.store.db)
	if err != nil {
		return adminInternal("menu.modules", err)
	}
	functions, err := listFunctionMenus(ctx, s.store.db)
	if err != nil {
		return adminInternal("menu.functions", err)
	}
	if u.SuperUser {
		// getAllMenus sorts by id first, then constructor sorts by sort.
		writeAdminOK(w, buildUserMenu(u.Name, systems, modules, functions))
		return nil
	}
	ufs, err := s.store.listUserFunctions(ctx, u.ID)
	if err != nil {
		return adminInternal("menu.userFunctions", err)
	}
	funcByID := map[int64]*dbFunctionMenu{}
	for _, f := range functions {
		funcByID[f.ID] = f
	}
	modByID := map[int64]*dbModuleMenu{}
	for _, m := range modules {
		modByID[m.ID] = m
	}
	sysByID := map[int64]*dbSystemMenu{}
	for _, m := range systems {
		sysByID[m.ID] = m
	}
	var sysSel []*dbSystemMenu
	var modSel []*dbModuleMenu
	var funSel []*dbFunctionMenu
	seenSys := map[int64]bool{}
	seenMod := map[int64]bool{}
	seenFun := map[int64]bool{}
	for _, uf := range ufs {
		f := funcByID[uf.FunctionID]
		if f == nil {
			continue
		}
		m := modByID[f.ModuleID]
		if m == nil {
			continue
		}
		sys := sysByID[m.SystemID]
		if sys == nil {
			continue
		}
		if !seenSys[sys.ID] {
			seenSys[sys.ID] = true
			sysSel = append(sysSel, sys)
		}
		if !seenMod[m.ID] {
			seenMod[m.ID] = true
			modSel = append(modSel, m)
		}
		if !seenFun[f.ID] {
			seenFun[f.ID] = true
			funSel = append(funSel, f)
		}
	}
	writeAdminOK(w, buildUserMenu(u.Name, sysSel, modSel, funSel))
	return nil
}

// POST /changePasssword.do
func (s *Server) handleChangePassword(w http.ResponseWriter, r *http.Request, form url.Values, sess *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	u, err := s.store.getUserByID(ctx, sess.UserID)
	if err != nil {
		return adminInternal("changePassword.getUser", err)
	}
	if u == nil {
		return adminErr(WebUserNotFound, "未找到该用户")
	}
	oldPwd := formString(form, "oldPassword")
	newPwd := formString(form, "newPassword")
	confirm := formString(form, "confirmPassword")
	if u.Password != md5Hex(oldPwd) {
		return adminErr(WebUserOldPwdWrong, "原密码不正确")
	}
	trimmed := strings.TrimSpace(newPwd)
	if newPwd == "" || trimmed == "" {
		return adminErr(WebUserNewPwdEmpty, "新密码不能为空")
	}
	if trimmed != strings.TrimSpace(confirm) {
		return adminErr(WebUserConfirmNotMix, "确认密码跟新密码不一致")
	}
	u.Password = md5Hex(trimmed)
	if err := s.store.updateUser(ctx, u); err != nil {
		return adminInternal("changePassword.update", err)
	}
	writeAdminOK(w, nil)
	return nil
}

type pageDataJSON struct {
	Count int64 `json:"count"`
	Data  any   `json:"data"`
}

// POST /user/data.auth
func (s *Server) handleUserData(w http.ResponseWriter, r *http.Request, form url.Values, sess *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	curr, err := s.store.getUserByID(ctx, sess.UserID)
	if err != nil {
		return adminInternal("userData.curr", err)
	}
	count, users, err := s.store.queryUsers(ctx, curr.Level, formInt(form, "page"), formInt(form, "limit"))
	if err != nil {
		return adminInternal("userData.query", err)
	}
	list := make([]userJSON, 0, len(users))
	for _, u := range users {
		list = append(list, u.toVOMaskedJSON())
	}
	writeAdminOK(w, pageDataJSON{Count: count, Data: list})
	return nil
}

// POST /user/save.authw
func (s *Server) handleUserSave(w http.ResponseWriter, r *http.Request, form url.Values, sess *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	curr, err := s.store.getUserByID(ctx, sess.UserID)
	if err != nil {
		return adminInternal("userSave.curr", err)
	}
	id := formInt64(form, "id")
	var user *dbUser
	if id <= 0 {
		user = &dbUser{
			Name:             formString(form, "name"),
			Password:         md5Hex(formString(form, "password")),
			Level:            curr.Level + 1,
			UpUserID:         curr.ID,
			Phone:            formString(form, "phone"),
			MailAddress:      formString(form, "mailAddress"),
			Usable:           formBool(form, "usable"),
			CanReadSensitive: formBool(form, "canReadSensitive"),
		}
		if curr.SuperUser {
			user.SuperUser = formBool(form, "superUser")
		}
		if err := s.store.insertUser(ctx, user); err != nil {
			return adminInternal("userSave.insert", err)
		}
	} else {
		user, err = s.store.getUserByID(ctx, id)
		if err != nil {
			return adminInternal("userSave.get", err)
		}
		if user == nil {
			return adminErr(WebUserNotFound, "未找到该用户")
		}
		if curr.Level >= user.Level {
			return adminErr(WebUserLevelLack, "你的用户级别不能对该用户进行操作")
		}
		user.Name = formString(form, "name")
		user.Phone = formString(form, "phone")
		user.MailAddress = formString(form, "mailAddress")
		if curr.SuperUser {
			user.SuperUser = formBool(form, "superUser")
		} else {
			user.SuperUser = false
		}
		user.Usable = formBool(form, "usable")
		user.CanReadSensitive = formBool(form, "canReadSensitive")
		if err := s.store.updateUser(ctx, user); err != nil {
			return adminInternal("userSave.update", err)
		}
	}
	writeAdminOK(w, user.toJSON(false))
	return nil
}

// POST /user/delete.authw
func (s *Server) handleUserDelete(w http.ResponseWriter, r *http.Request, form url.Values, sess *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	id := formInt64(form, "id")
	target, err := s.store.getUserByID(ctx, id)
	if err != nil {
		return adminInternal("userDelete.get", err)
	}
	if target == nil {
		return adminErr(WebUserNotFound, "未找到该用户")
	}
	curr, err := s.store.getUserByID(ctx, sess.UserID)
	if err != nil {
		return adminInternal("userDelete.curr", err)
	}
	if curr.Level >= target.Level {
		return adminErr(WebUserLevelLack, "你的用户级别不能对该用户进行操作")
	}
	if err := s.store.deleteUser(ctx, target.ID); err != nil {
		return adminInternal("userDelete.delete", err)
	}
	if err := s.store.deleteUserFunctionsByUser(ctx, target.ID); err != nil {
		return adminInternal("userDelete.deleteFunctions", err)
	}
	writeAdminOK(w, nil)
	return nil
}

// POST /userfunction/data.auth
func (s *Server) handleUserFunctionData(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	page := formInt(form, "page")
	if page == 0 {
		page = 1
	}
	limit := formInt(form, "limit")
	if limit == 0 {
		limit = 200
	}
	count, rows, err := s.store.queryUserFunctions(ctx, formString(form, "userName"), page, limit)
	if err != nil {
		return adminInternal("userFunctionData", err)
	}
	list := make([]userFunctionJSON, 0, len(rows))
	for _, f := range rows {
		list = append(list, f.toJSON())
	}
	writeAdminOK(w, pageDataJSON{Count: count, Data: list})
	return nil
}

type functionGrantingJSON struct {
	ID     int64  `json:"id"`
	Name   string `json:"name"`
	Has    bool   `json:"has"`
	Writee bool   `json:"writee"`
	Module string `json:"module"`
}

func (s *Server) targetUserFunctionOption(ctx context.Context, currUserID, targetUserID int64) (*pageDataJSON, *adminError) {
	user, err := s.store.getUserByID(ctx, currUserID)
	if err != nil {
		return nil, adminInternal("options.user", err)
	}
	targetUser, err := s.store.getUserByID(ctx, targetUserID)
	if err != nil {
		return nil, adminInternal("options.targetUser", err)
	}
	if user == nil || targetUser == nil {
		return nil, adminErr(WebUserNotFound, "未找到该用户")
	}
	targetHaving, err := s.store.listUserFunctions(ctx, targetUser.ID)
	if err != nil {
		return nil, adminInternal("options.targetFunctions", err)
	}
	havingMap := map[int64]*dbUserFunction{}
	for _, f := range targetHaving {
		havingMap[f.FunctionID] = f
	}
	modules, err := listModuleMenus(ctx, s.store.db)
	if err != nil {
		return nil, adminInternal("options.modules", err)
	}
	moduleMap := map[int64]*dbModuleMenu{}
	for _, m := range modules {
		moduleMap[m.ID] = m
	}
	functions, err := listFunctionMenus(ctx, s.store.db)
	if err != nil {
		return nil, adminInternal("options.functions", err)
	}
	funcMap := map[int64]*dbFunctionMenu{}
	for _, f := range functions {
		funcMap[f.ID] = f
	}
	data := make([]functionGrantingJSON, 0)
	if user.SuperUser {
		for _, fm := range functions {
			mm := moduleMap[fm.ModuleID]
			modName := ""
			if mm != nil {
				modName = mm.Title
			}
			g := functionGrantingJSON{ID: fm.ID, Name: fm.Title, Module: modName}
			if hf := havingMap[fm.ID]; hf != nil {
				g.Has = true
				g.Writee = hf.Writee
			}
			data = append(data, g)
		}
	} else {
		ufs, err := s.store.listUserFunctions(ctx, user.ID)
		if err != nil {
			return nil, adminInternal("options.userFunctions", err)
		}
		for _, uf := range ufs {
			fm := funcMap[uf.FunctionID]
			if fm == nil {
				continue
			}
			mm := moduleMap[fm.ModuleID]
			modName := ""
			if mm != nil {
				modName = mm.Title
			}
			g := functionGrantingJSON{ID: fm.ID, Name: fm.Title, Module: modName}
			if hf := havingMap[fm.ID]; hf != nil {
				g.Has = true
				g.Writee = hf.Writee
			}
			data = append(data, g)
		}
	}
	// stable sort by id
	for i := 1; i < len(data); i++ {
		for j := i; j > 0 && data[j].ID < data[j-1].ID; j-- {
			data[j], data[j-1] = data[j-1], data[j]
		}
	}
	return &pageDataJSON{Count: int64(len(data)), Data: data}, nil
}

// POST /userfunction/options.auth
func (s *Server) handleUserFunctionOptions(w http.ResponseWriter, r *http.Request, form url.Values, sess *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	pageData, aerr := s.targetUserFunctionOption(ctx, sess.UserID, formInt64(form, "userId"))
	if aerr != nil {
		return aerr
	}
	writeAdminOK(w, pageData)
	return nil
}

// POST /userfunction/save.authw
func (s *Server) handleUserFunctionSave(w http.ResponseWriter, r *http.Request, form url.Values, sess *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	curr, err := s.store.getUserByID(ctx, sess.UserID)
	if err != nil {
		return adminInternal("ufSave.curr", err)
	}
	targetID := formInt64(form, "userId")
	target, err := s.store.getUserByID(ctx, targetID)
	if err != nil {
		return adminInternal("ufSave.target", err)
	}
	if target == nil {
		return adminErr(WebUserNotFound, "未找到该用户")
	}
	if curr.Level >= target.Level {
		return adminErr(WebUserLevelLack, "你的用户级别不能对该用户进行操作")
	}
	if target.SuperUser {
		return adminErr(WebUserSuperDontGrant, "超级用户不需要进行功能授权")
	}
	targetFunctions, err := s.store.listUserFunctions(ctx, target.ID)
	if err != nil {
		return adminInternal("ufSave.targetFunctions", err)
	}
	targetMap := map[int64]*dbUserFunction{}
	for _, f := range targetFunctions {
		targetMap[f.FunctionID] = f
	}
	entries := formList(form, "functionAndWrite")
	var currFuncMap map[int64]*dbUserFunction
	if !curr.SuperUser {
		currFuncs, err := s.store.listUserFunctions(ctx, curr.ID)
		if err != nil {
			return adminInternal("ufSave.currFunctions", err)
		}
		currFuncMap = map[int64]*dbUserFunction{}
		for _, f := range currFuncs {
			currFuncMap[f.FunctionID] = f
		}
	}
	functions, err := listFunctionMenus(ctx, s.store.db)
	if err != nil {
		return adminInternal("ufSave.functions", err)
	}
	funcMap := map[int64]*dbFunctionMenu{}
	for _, f := range functions {
		funcMap[f.ID] = f
	}
	insertList := make([]*dbUserFunction, 0)
	updateList := make([]*dbUserFunction, 0)
	functionIDs := map[int64]bool{}
	for _, entry := range entries {
		parts := strings.Split(entry, "#")
		if len(parts) < 2 {
			continue
		}
		functionID, err := strconv.ParseInt(parts[0], 10, 64)
		if err != nil {
			continue
		}
		writee, _ := strconv.ParseBool(parts[1])
		if !curr.SuperUser {
			cf := currFuncMap[functionID]
			if cf == nil {
				continue
			}
			if writee && !cf.Writee {
				writee = false
			}
		}
		if functionIDs[functionID] {
			continue
		}
		menu := funcMap[functionID]
		if menu == nil {
			continue
		}
		functionIDs[functionID] = true
		tf := targetMap[functionID]
		if tf == nil {
			insertList = append(insertList, &dbUserFunction{
				UserID:        target.ID,
				UserName:      target.Name,
				FunctionID:    menu.ID,
				FunctionName:  menu.Title,
				GrantUserID:   curr.ID,
				GrantUserName: curr.Name,
				Writee:        writee,
			})
		} else if tf.Writee != writee {
			tf.Writee = writee
			updateList = append(updateList, tf)
		}
	}
	deleteIDs := make([]int64, 0)
	for _, tf := range targetFunctions {
		if !functionIDs[tf.FunctionID] {
			deleteIDs = append(deleteIDs, tf.ID)
		}
	}
	if len(deleteIDs) > 0 {
		if err := s.store.deleteUserFunctionsByIDs(ctx, deleteIDs); err != nil {
			return adminInternal("ufSave.delete", err)
		}
	}
	for _, f := range insertList {
		if err := s.store.insertUserFunction(ctx, f); err != nil {
			return adminInternal("ufSave.insert", err)
		}
	}
	for _, f := range updateList {
		if err := s.store.updateUserFunctionWritee(ctx, f); err != nil {
			return adminInternal("ufSave.update", err)
		}
	}
	pageData, aerr := s.targetUserFunctionOption(ctx, curr.ID, target.ID)
	if aerr != nil {
		return aerr
	}
	writeAdminOK(w, pageData)
	return nil
}

// POST /userlog/data.auth
func (s *Server) handleUserLogData(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	queryStart := formInt64(form, "startTime")
	tableTs := queryStart
	if tableTs <= 0 {
		tableTs = time.Now().Unix()
	}
	table := time.Unix(tableTs, 0).Format("200601")
	table = "user_log_" + table
	userName := formString(form, "userName")
	page, limit := formInt(form, "page"), formInt(form, "limit")
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 50
	}
	endTime := formInt64(form, "endTime")
	// Java: yearMonthTime defaults to now for the table name, but the time
	// condition checks query.getStartTime() > 0, so no filter when omitted.
	count, rows, err := s.queryUserLogs(ctx, table, userName, queryStart, endTime, page, limit)
	if err != nil {
		return adminInternal("userLogData", err)
	}
	writeAdminOK(w, pageDataJSON{Count: count, Data: rows})
	return nil
}

// menu data endpoints

func (s *Server) handleSystemMenuData(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	list, err := listSystemMenus(ctx, s.store.db)
	if err != nil {
		return adminInternal("systemMenuData", err)
	}
	out := make([]systemMenuJSON, 0, len(list))
	for _, m := range list {
		out = append(out, m.toJSON())
	}
	writeAdminOK(w, pageDataJSON{Count: int64(len(out)), Data: pageN(out, formInt(form, "page"), formInt(form, "limit"))})
	return nil
}

func (s *Server) handleSystemMenuUpdate(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	id := formInt64(form, "id")
	if id == 0 {
		return adminErr(WebMenuSystemMiss, "未找到ID为%s的系统菜单", strconv.FormatInt(id, 10))
	}
	m, err := getSystemMenu(ctx, s.store.db, id)
	if err != nil {
		return adminInternal("systemMenuUpdate.get", err)
	}
	if m == nil {
		return adminErr(WebMenuSystemMiss, "未找到ID为%s的系统菜单", strconv.FormatInt(id, 10))
	}
	m.Icon = formString(form, "icon")
	m.Sort = formInt64(form, "sort")
	m.UpdateTime = time.Now().Truncate(time.Second)
	if _, err := s.store.db.ExecContext(ctx, "UPDATE menu1_system SET icon=?, sort=?, update_time=? WHERE id=?", m.Icon, m.Sort, m.UpdateTime, m.ID); err != nil {
		return adminInternal("systemMenuUpdate.update", err)
	}
	writeAdminOK(w, m.toJSON())
	return nil
}

func (s *Server) handleModuleMenuData(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	list, err := listModuleMenus(ctx, s.store.db)
	if err != nil {
		return adminInternal("moduleMenuData", err)
	}
	out := make([]moduleMenuJSON, 0, len(list))
	for _, m := range list {
		out = append(out, m.toJSON())
	}
	writeAdminOK(w, pageDataJSON{Count: int64(len(out)), Data: pageN(out, formInt(form, "page"), formInt(form, "limit"))})
	return nil
}

func (s *Server) handleModuleMenuUpdate(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	id := formInt64(form, "id")
	if id == 0 {
		return adminErr(WebMenuModuleMiss, "未找到ID为%s的模块菜单", strconv.FormatInt(id, 10))
	}
	m, err := getModuleMenu(ctx, s.store.db, id)
	if err != nil {
		return adminInternal("moduleMenuUpdate.get", err)
	}
	if m == nil {
		return adminErr(WebMenuModuleMiss, "未找到ID为%s的模块菜单", strconv.FormatInt(id, 10))
	}
	m.Icon = formString(form, "icon")
	m.Sort = formInt64(form, "sort")
	m.UpdateTime = time.Now().Truncate(time.Second)
	if _, err := s.store.db.ExecContext(ctx, "UPDATE menu2_module SET icon=?, sort=?, update_time=? WHERE id=?", m.Icon, m.Sort, m.UpdateTime, m.ID); err != nil {
		return adminInternal("moduleMenuUpdate.update", err)
	}
	writeAdminOK(w, m.toJSON())
	return nil
}

func (s *Server) handleFunctionMenuData(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	list, err := listFunctionMenus(ctx, s.store.db)
	if err != nil {
		return adminInternal("functionMenuData", err)
	}
	out := make([]functionMenuJSON, 0, len(list))
	for _, m := range list {
		out = append(out, m.toJSON())
	}
	writeAdminOK(w, pageDataJSON{Count: int64(len(out)), Data: pageN(out, formInt(form, "page"), formInt(form, "limit"))})
	return nil
}

func (s *Server) handleFunctionMenuUpdate(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	id := formInt64(form, "id")
	if id == 0 {
		return adminErr(WebMenuFunctionMiss, "未找到ID为%s的功能菜单", strconv.FormatInt(id, 10))
	}
	m, err := getFunctionMenu(ctx, s.store.db, id)
	if err != nil {
		return adminInternal("functionMenuUpdate.get", err)
	}
	if m == nil {
		return adminErr(WebMenuFunctionMiss, "未找到ID为%s的功能菜单", strconv.FormatInt(id, 10))
	}
	m.Icon = formString(form, "icon")
	m.Sort = formInt64(form, "sort")
	m.UpdateTime = time.Now().Truncate(time.Second)
	if _, err := s.store.db.ExecContext(ctx, "UPDATE menu3_function SET icon=?, sort=?, update_time=? WHERE id=?", m.Icon, m.Sort, m.UpdateTime, m.ID); err != nil {
		return adminInternal("functionMenuUpdate.update", err)
	}
	writeAdminOK(w, m.toJSON())
	return nil
}

// POST /apidoc/data.auth
func (s *Server) handleApiDocData(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	list, err := listApiDocs(ctx, s.store.db)
	if err != nil {
		return adminInternal("apiDocData", err)
	}
	out := make([]apiDocJSON, 0, len(list))
	for _, d := range list {
		out = append(out, d.toJSON())
	}
	writeAdminOK(w, pageDataJSON{Count: int64(len(out)), Data: pageN(out, formInt(form, "page"), formInt(form, "limit"))})
	return nil
}

var _ = slog.Warn
