package backstage

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"math/rand"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	tipsWhatDoYouWantToDo int32 = 100004
	tipsFixDesignMiss     int32 = 600001
	tipsFixDesignSrvWrong int32 = 600002
)

func registerAdminHotfix(s *Server) {
	// FixCodeController
	s.registerAdminRoute("/fixCode/data.auth", "FixCodeController", s.handleFixCodeData)
	s.registerAdminRoute("/fixCode/upload.auth", "FixCodeController", s.handleFixCodeUpload)
	s.registerAdminRoute("/fixCode/resend.auth", "FixCodeController", s.handleFixCodeResend)
	s.registerAdminRoute("/fixCodeResult/data.auth", "FixCodeController", s.handleFixCodeResultData)
	s.registerAdminRoute("/fixCodeResult/patch.auth", "FixCodeController", s.handleFixCodeResultPatch)
	// FixDesignController
	s.registerAdminRoute("/fixDesign/data.auth", "FixDesignController", s.handleFixDesignData)
	s.registerAdminRoute("/fixDesign/upload.auth", "FixDesignController", s.handleFixDesignUpload)
	s.registerAdminRoute("/fixDesign/resend.auth", "FixDesignController", s.handleFixDesignResend)
	s.registerAdminRoute("/fixDesignResult/data.auth", "FixDesignController", s.handleFixDesignResultData)
	// ServerCommandController
	s.registerAdminRoute("/serverCommand/send.authw", "ServerCommandController", s.handleServerCommandSend)
	// GameDbController (public, sign protected)
	s.mux.HandleFunc("/api/dbs", s.handleApiDbs)
}

// SetHotfixConfig sets the backstage.key and hotfix upload folders. Relative
// folders are resolved against the process working directory like Java
// projectDir + setting.
func (s *Server) SetHotfixConfig(key, codeFolder, designFolder string) {
	if key != "" {
		s.backstageKey = key
	}
	s.hotfixCodeFolder = resolveFolderCwd(codeFolder)
	s.hotfixDesignFolder = resolveFolderCwd(designFolder)
}

func resolveFolderCwd(folder string) string {
	if folder == "" {
		return folder
	}
	wd, err := os.Getwd()
	if err != nil {
		return folder
	}
	p := filepath.Join(wd, folder)
	if !strings.HasSuffix(p, string(os.PathSeparator)) {
		p += string(os.PathSeparator)
	}
	return p
}

// ---- GameDbController /api/dbs ----

type gameDbVoJSON struct {
	ID            int32  `json:"id"`
	Alias         string `json:"alias"`
	IPPort        string `json:"ipPort"`
	DBName        string `json:"dbName"`
	User          string `json:"user"`
	Password      string `json:"password"`
	MinIdle       int32  `json:"minIdle"`
	MaxActive     int32  `json:"maxActive"`
	MaxWaitMillis int64  `json:"maxWaitMillis"`
}

// GET/POST /api/dbs?platformId=&serverId=&type=&time=&sign=
func (s *Server) handleApiDbs(w http.ResponseWriter, r *http.Request) {
	form := parseAdminForm(r)
	platformID, _ := strconv.Atoi(strings.TrimSpace(formString(form, "platformId")))
	serverID, _ := strconv.Atoi(strings.TrimSpace(formString(form, "serverId")))
	typ := formString(form, "type")
	tm, _ := strconv.ParseInt(strings.TrimSpace(formString(form, "time")), 10, 64)
	sign := formString(form, "sign")

	key := s.backstageKey
	if key == "" {
		key = "xiugouyouxi2023"
	}
	// ApiUtil.jointKeyValueToSource: keys sorted asc, key=value&..., then key.
	source := "platformId=" + strconv.Itoa(platformID) +
		"&serverId=" + strconv.Itoa(serverID) +
		"&time=" + strconv.FormatInt(tm, 10) +
		"&type=" + typ + "&" + key
	if md5Hex(source) != sign {
		writeJSON(w, result{Code: tipsWhatDoYouWantToDo, Message: "(╯‵□′)╯︵┻━┻", Data: ""})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	rows, err := s.store.db.QueryContext(ctx, "SELECT zone_id, COALESCE(alias,''), COALESCE(ip_port,''), db_name, COALESCE(`user`,''), COALESCE(password,''), min_idle, max_active, max_wait_millis FROM game_db WHERE platform_id = ? AND server_id = ? AND type = ? ORDER BY db_name", platformID, serverID, typ)
	if err != nil {
		slog.Error("api dbs query failed", "err", err)
		writeJSON(w, result{Code: 10002, Message: "处理请求失败", Data: ""})
		return
	}
	defer rows.Close()
	list := make([]gameDbVoJSON, 0)
	for rows.Next() {
		var v gameDbVoJSON
		var minIdle, maxActive, maxWait int64
		if err := rows.Scan(&v.ID, &v.Alias, &v.IPPort, &v.DBName, &v.User, &v.Password, &minIdle, &maxActive, &maxWait); err != nil {
			slog.Error("api dbs scan failed", "err", err)
			writeJSON(w, result{Code: 10002, Message: "处理请求失败", Data: ""})
			return
		}
		v.MinIdle = int32(minIdle)
		v.MaxActive = int32(maxActive)
		v.MaxWaitMillis = maxWait
		list = append(list, v)
	}
	writeJSON(w, result{Code: 0, Message: "SUCCESS", Data: list})
}

// ---- ServerCommandController ----

func (s *Server) handleServerCommandSend(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	serverUID := formInt64(form, "serverUid")
	command := formString(form, "command")
	sv, err := getServerByID(ctx, s.store.db, int32(serverUID))
	if err != nil {
		return adminInternal("serverCommand.send.server", err)
	}
	if sv == nil {
		return adminInternal("serverCommand.send.server", fmt.Errorf("game server %d not found", serverUID))
	}
	x1FormPost(sv, "/serverApi/runCommand", map[string]string{"command": command})
	writeAdminOK(w, nil)
	return nil
}

// ---- hotfix helpers ----

type fixCodeTask struct {
	record  *dbFixRecord
	results []*dbFixResult
}

type fixDesignTask struct {
	record  *dbFixRecord
	results []*dbFixResult
}

type hotfixUploadFile struct {
	name string
	data []byte
}

func (s *Server) currChannelServerSet(ctx context.Context, userID int64) (map[int32]bool, *adminError) {
	channelID, aerr := s.currChannel(userID)
	if aerr != nil {
		return nil, aerr
	}
	relations, err := listChannelServersByChannel(ctx, s.store.db, channelID)
	if err != nil {
		return nil, adminInternal("hotfix.channelServers", err)
	}
	set := make(map[int32]bool, len(relations))
	for _, rel := range relations {
		set[rel.ServerUID] = true
	}
	return set, nil
}

func uniqueSortedUIDs(uids []int32) []int32 {
	seen := make(map[int32]bool, len(uids))
	out := make([]int32, 0, len(uids))
	for _, uid := range uids {
		if !seen[uid] {
			seen[uid] = true
			out = append(out, uid)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

func saveMultipartFiles(r *http.Request, dir string) ([]hotfixUploadFile, []string) {
	if r.MultipartForm == nil {
		return nil, nil
	}
	headers := r.MultipartForm.File["files"]
	saved := make([]hotfixUploadFile, 0, len(headers))
	names := make([]string, 0, len(headers))
	for _, fh := range headers {
		f, err := fh.Open()
		if err != nil {
			slog.Warn("hotfix open upload failed", "file", fh.Filename, "err", err)
			continue
		}
		data, rerr := io.ReadAll(f)
		_ = f.Close()
		if rerr != nil {
			slog.Warn("hotfix read upload failed", "file", fh.Filename, "err", rerr)
			continue
		}
		target := filepath.Join(dir, fh.Filename)
		if err := os.WriteFile(target, data, 0o644); err != nil {
			slog.Warn("hotfix save upload failed", "file", target, "err", err)
			continue
		}
		saved = append(saved, hotfixUploadFile{name: fh.Filename, data: data})
		names = append(names, fh.Filename)
	}
	return saved, names
}

func (s *Server) buildFixResults(ctx context.Context, table string, fixID int64, uids []int32) ([]*dbFixResult, *adminError) {
	results := make([]*dbFixResult, 0, len(uids))
	for _, uid := range uids {
		result := &dbFixResult{FixID: fixID}
		sv, err := getServerByID(ctx, s.store.db, uid)
		if err != nil {
			return nil, adminInternal("hotfix.buildResults.server", err)
		}
		if sv == nil {
			result.Status = 2
			result.Message = "根据唯一ID" + strconv.Itoa(int(uid)) + "未找到服务器"
		} else {
			result.ServerUID = sv.ID
			result.ServerID = sv.ServerID
			result.Name = sv.Name
		}
		if err := insertFixResult(ctx, s.store.db, table, result); err != nil {
			return nil, adminInternal("hotfix.buildResults.insert", err)
		}
		results = append(results, result)
	}
	return results, nil
}

// ---- FixCodeController ----

func (s *Server) handleFixCodeData(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	count, rows, err := queryFixRecordsPage(ctx, s.store.db, "fix_code", formInt(form, "page"), formInt(form, "limit"))
	if err != nil {
		return adminInternal("fixCode.data", err)
	}
	list := make([]*fixRecordJSON, 0, len(rows))
	for _, row := range rows {
		list = append(list, row.toJSON())
	}
	writeAdminOK(w, pageDataJSON{Count: count, Data: list})
	return nil
}

func (s *Server) handleFixCodeUpload(w http.ResponseWriter, r *http.Request, form url.Values, sess *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	curr, aerr := s.adminCurrUser(ctx, sess)
	if aerr != nil {
		return aerr
	}
	uidSet, aerr := s.currChannelServerSet(ctx, sess.UserID)
	if aerr != nil {
		return aerr
	}
	uids := uniqueSortedUIDs(parseFormInt32List(form, "serverUids"))
	for _, uid := range uids {
		if !uidSet[uid] {
			return adminErr(tipsFixDesignSrvWrong, "选中的服务器不在当前渠道下")
		}
	}
	now := time.Now()
	timeStr := now.Format("20060102150405")
	fixCode := &dbFixRecord{
		ServerUIDs: encodeJSONInt32List(uids),
		UserID:     curr.ID,
		UserName:   curr.Name,
		FixTime:    timeStr,
	}
	relativePath := "FC" + timeStr + "/"
	filePath := s.hotfixCodeFolder + relativePath
	if err := os.MkdirAll(filePath, 0o755); err != nil {
		return adminInternal("fixCode.upload.mkdir", err)
	}
	_, names := saveMultipartFiles(r, filePath)
	relFiles := make([]string, 0, len(names))
	for _, n := range names {
		relFiles = append(relFiles, relativePath+n)
	}
	fixCode.FileNames = encodeJSONStringList(relFiles)
	if err := insertFixRecord(ctx, s.store.db, "fix_code", fixCode); err != nil {
		return adminInternal("fixCode.upload.insert", err)
	}
	results, aerr := s.buildFixResults(ctx, "fix_code_result", fixCode.ID, uids)
	if aerr != nil {
		return aerr
	}
	slog.Info(fmt.Sprintf("热更代码已就绪，添加热更代码任务%d，热更批号%s", fixCode.ID, fixCode.FixTime))
	s.fixMu.Lock()
	s.fixCodeQueue = append(s.fixCodeQueue, &fixCodeTask{record: fixCode, results: results})
	s.fixMu.Unlock()
	writeAdminOK(w, fixCode.toJSON())
	return nil
}

func (s *Server) handleFixCodeResend(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	id := formInt64(form, "id")
	rec, err := getFixRecordByID(ctx, s.store.db, "fix_code", id)
	if err != nil {
		return adminInternal("fixCode.resend.get", err)
	}
	if rec == nil {
		return adminErr(tipsFixDesignMiss, "未找到ID为%s的热更配制记录", id)
	}
	results, err := queryFixResultsByFixID(ctx, s.store.db, "fix_code_result", rec.ID)
	if err != nil {
		return adminInternal("fixCode.resend.results", err)
	}
	s.fixMu.Lock()
	s.fixCodeQueue = append(s.fixCodeQueue, &fixCodeTask{record: rec, results: results})
	s.fixMu.Unlock()
	writeAdminOK(w, nil)
	return nil
}

func sortFixResults(results []*dbFixResult) {
	for i := 1; i < len(results); i++ {
		for j := i; j > 0 && results[j].ServerUID < results[j-1].ServerUID; j-- {
			results[j], results[j-1] = results[j-1], results[j]
		}
	}
}

func (s *Server) handleFixCodeResultData(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	id := formInt64(form, "id")
	results, err := queryFixResultsByFixID(ctx, s.store.db, "fix_code_result", id)
	if err != nil {
		return adminInternal("fixCodeResult.data", err)
	}
	sortFixResults(results)
	list := make([]*fixResultJSON, 0, len(results))
	for _, row := range results {
		list = append(list, row.toJSON())
	}
	writeAdminOK(w, pageDataJSON{Count: int64(len(list)), Data: list})
	return nil
}

func (s *Server) handleFixCodeResultPatch(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	uids := uniqueSortedUIDs(parseFormInt32List(form, "serverUids"))
	param := formString(form, "param")
	for _, uid := range uids {
		sv, err := getServerByID(ctx, s.store.db, uid)
		if err != nil {
			return adminInternal("fixCodePatch.server", err)
		}
		if sv == nil {
			slog.Error("执行补丁服务器不存在", "serverUid", uid)
			continue
		}
		resp := x1FormPost(sv, param, map[string]string{})
		if resp == nil {
			slog.Error("执行补丁无响应", "serverUid", uid, "param", param)
			continue
		}
		slog.Info(fmt.Sprintf("游戏服%d-%d-%s执行补丁%s，响应码：%d，响应消息：%s", sv.ID, sv.ServerID, sv.Name, param, resp.Code, resp.Message))
	}
	writeAdminOK(w, nil)
	return nil
}

// ---- FixDesignController ----

func (s *Server) handleFixDesignData(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	count, rows, err := queryFixRecordsPage(ctx, s.store.db, "fix_design", formInt(form, "page"), formInt(form, "limit"))
	if err != nil {
		return adminInternal("fixDesign.data", err)
	}
	list := make([]*fixRecordJSON, 0, len(rows))
	for _, row := range rows {
		list = append(list, row.toJSON())
	}
	writeAdminOK(w, pageDataJSON{Count: count, Data: list})
	return nil
}

func (s *Server) handleFixDesignUpload(w http.ResponseWriter, r *http.Request, form url.Values, sess *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	curr, aerr := s.adminCurrUser(ctx, sess)
	if aerr != nil {
		return aerr
	}
	uidSet, aerr := s.currChannelServerSet(ctx, sess.UserID)
	if aerr != nil {
		return aerr
	}
	uids := uniqueSortedUIDs(parseFormInt32List(form, "serverUids"))
	for _, uid := range uids {
		if !uidSet[uid] {
			return adminErr(tipsFixDesignSrvWrong, "选中的服务器不在当前渠道下")
		}
	}
	now := time.Now()
	timeStr := now.Format("20060102150405")
	fixDesign := &dbFixRecord{
		ServerUIDs: encodeJSONInt32List(uids),
		UserID:     curr.ID,
		UserName:   curr.Name,
		// RandomUtil.closeOpen(1, 9999): nextInt(9999-1)+1 -> 1..9998
		FixTime: timeStr + "_" + strconv.Itoa(rand.Intn(9998)+1),
	}
	relativePath := "FD" + timeStr + "/"
	filePath := s.hotfixDesignFolder + relativePath
	if err := os.MkdirAll(filePath, 0o755); err != nil {
		return adminInternal("fixDesign.upload.mkdir", err)
	}
	_, names := saveMultipartFiles(r, filePath)
	relFiles := make([]string, 0, len(names))
	for _, n := range names {
		// Java saves originalFilename + "." + time as target name.
		orig := filepath.Join(filePath, n)
		renamed := filePath + n + "." + timeStr
		if err := os.Rename(orig, renamed); err != nil {
			slog.Warn("fixDesign rename upload failed", "file", orig, "err", err)
		}
		relFiles = append(relFiles, relativePath+n+"."+timeStr)
	}
	fixDesign.FileNames = encodeJSONStringList(relFiles)
	if err := insertFixRecord(ctx, s.store.db, "fix_design", fixDesign); err != nil {
		return adminInternal("fixDesign.upload.insert", err)
	}
	results, aerr := s.buildFixResults(ctx, "fix_design_result", fixDesign.ID, uids)
	if aerr != nil {
		return aerr
	}
	slog.Info(fmt.Sprintf("热更配置已就绪，添加热更配置任务%d，热更批号%s", fixDesign.ID, fixDesign.FixTime))
	s.fixMu.Lock()
	s.fixDesignQueue = append(s.fixDesignQueue, &fixDesignTask{record: fixDesign, results: results})
	s.fixMu.Unlock()
	writeAdminOK(w, fixDesign.toJSON())
	return nil
}

func (s *Server) handleFixDesignResend(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	id := formInt64(form, "id")
	rec, err := getFixRecordByID(ctx, s.store.db, "fix_design", id)
	if err != nil {
		return adminInternal("fixDesign.resend.get", err)
	}
	if rec == nil {
		return adminErr(tipsFixDesignMiss, "未找到ID为%s的热更配制记录", id)
	}
	results, err := queryFixResultsByFixID(ctx, s.store.db, "fix_design_result", rec.ID)
	if err != nil {
		return adminInternal("fixDesign.resend.results", err)
	}
	s.fixMu.Lock()
	s.fixDesignQueue = append(s.fixDesignQueue, &fixDesignTask{record: rec, results: results})
	s.fixMu.Unlock()
	writeAdminOK(w, nil)
	return nil
}

func (s *Server) handleFixDesignResultData(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	id := formInt64(form, "id")
	results, err := queryFixResultsByFixID(ctx, s.store.db, "fix_design_result", id)
	if err != nil {
		return adminInternal("fixDesignResult.data", err)
	}
	sortFixResults(results)
	list := make([]*fixResultJSON, 0, len(results))
	for _, row := range results {
		list = append(list, row.toJSON())
	}
	writeAdminOK(w, pageDataJSON{Count: int64(len(list)), Data: list})
	return nil
}

// ---- FixTimer / FixCodeService / FixDesignService ----

func x1PostParamAndFile(sv *dbServer, path string, params map[string]string, files []hotfixUploadFile) *serverResponse {
	httpURL := "http://" + sv.InternalIP + ":" + strconv.FormatInt(int64(sv.HTTPPort), 10) + path
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	for k, v := range params {
		_ = mw.WriteField(k, v)
	}
	for _, f := range files {
		part, err := mw.CreateFormFile("files", filepath.Base(f.name))
		if err != nil {
			slog.Error("请求"+httpURL+"发生异常", "err", err)
			return nil
		}
		if _, err := part.Write(f.data); err != nil {
			slog.Error("请求"+httpURL+"发生异常", "err", err)
			return nil
		}
	}
	if err := mw.Close(); err != nil {
		slog.Error("请求"+httpURL+"发生异常", "err", err)
		return nil
	}
	req, err := http.NewRequest(http.MethodPost, httpURL, &buf)
	if err != nil {
		slog.Error("请求"+httpURL+"发生异常", "err", err)
		return nil
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		slog.Error("请求"+httpURL+"发生异常", "err", err)
		return nil
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		slog.Error("请求"+httpURL+"发生异常", "err", err)
		return nil
	}
	var out serverResponse
	if err := json.Unmarshal(body, &out); err != nil {
		slog.Error("请求"+httpURL+"发生异常", "err", err)
		return nil
	}
	return &out
}

func (s *Server) loadHotfixFiles(folder string, rec *dbFixRecord) []hotfixUploadFile {
	names := parseJSONStringList(rec.FileNames)
	files := make([]hotfixUploadFile, 0, len(names))
	for _, rel := range names {
		full := folder + rel
		data, err := os.ReadFile(full)
		if err != nil {
			slog.Error("读取热更文件失败", "file", full, "err", err)
			continue
		}
		files = append(files, hotfixUploadFile{name: filepath.Base(rel), data: data})
	}
	return files
}

// RunFixCodeScheduleOnce ports FixCodeService.runInSchedule: process at most
// one queued task.
func (s *Server) RunFixCodeScheduleOnce(ctx context.Context) {
	s.fixMu.Lock()
	if len(s.fixCodeQueue) == 0 {
		s.fixMu.Unlock()
		return
	}
	task := s.fixCodeQueue[0]
	s.fixCodeQueue = s.fixCodeQueue[1:]
	s.fixMu.Unlock()
	files := s.loadHotfixFiles(s.hotfixCodeFolder, task.record)
	params := map[string]string{"fixTime": task.record.FixTime}
	for _, result := range task.results {
		if result.Status == 1 {
			continue
		}
		sv, err := getServerByID(ctx, s.store.db, result.ServerUID)
		if err != nil {
			slog.Error("loop task cause exception", "err", err)
			return
		}
		if sv == nil {
			slog.Error("loop task cause exception", "err", fmt.Sprintf("game server %d not found", result.ServerUID))
			return
		}
		slog.Info(fmt.Sprintf("正在向服务器%d-%d-%s发送热更代码请求", sv.ID, sv.ServerID, sv.Name))
		resp := x1PostParamAndFile(sv, "/fixCodeApi/upload", params, files)
		if resp == nil {
			result.Status = -1 // Java sets 2 then -1
			result.Message = fmt.Sprintf("服务器%d-%d-%s没有响应", sv.ID, sv.ServerID, sv.Name)
		} else if resp.Code == 0 {
			result.Status = 1
			result.Code = resp.Code
			result.Message = resp.Message
		} else {
			result.Status = 2
			result.Code = resp.Code
			result.Message = resp.Message
		}
		if err := updateFixResult(ctx, s.store.db, "fix_code_result", result); err != nil {
			slog.Error("loop task cause exception", "err", err)
			return
		}
	}
}

// RunFixDesignScheduleOnce ports FixDesignService.runInSchedule.
func (s *Server) RunFixDesignScheduleOnce(ctx context.Context) {
	s.fixMu.Lock()
	if len(s.fixDesignQueue) == 0 {
		s.fixMu.Unlock()
		return
	}
	task := s.fixDesignQueue[0]
	s.fixDesignQueue = s.fixDesignQueue[1:]
	s.fixMu.Unlock()
	files := s.loadHotfixFiles(s.hotfixDesignFolder, task.record)
	params := map[string]string{"fixTime": task.record.FixTime}
	for _, result := range task.results {
		if result.Status == 1 {
			continue
		}
		sv, err := getServerByID(ctx, s.store.db, result.ServerUID)
		if err != nil {
			slog.Error("loop task cause exception", "err", err)
			return
		}
		if sv == nil {
			slog.Error("loop task cause exception", "err", fmt.Sprintf("game server %d not found", result.ServerUID))
			return
		}
		slog.Info(fmt.Sprintf("正在向服务器%d-%d-%s发送热更配置请求", sv.ID, sv.ServerID, sv.Name))
		resp := x1PostParamAndFile(sv, "/fixDesignApi/upload", params, files)
		if resp == nil {
			result.Status = -1 // Java sets 2 then -1
			result.Message = fmt.Sprintf("服务器%d-%d-%s没有响应", sv.ID, sv.ServerID, sv.Name)
		} else {
			if resp.Code == 0 {
				result.Status = 1
				result.Code = resp.Code
				result.Message = resp.Message
			} else {
				result.Status = 2
				result.Code = resp.Code
				result.Message = resp.Message
			}
			slog.Info(fmt.Sprintf("收到向服务器%d-%d-%s发送热更配置的响应，响应码：%d，响应信息：%s", sv.ID, sv.ServerID, sv.Name, resp.Code, resp.Message))
		}
		if err := updateFixResult(ctx, s.store.db, "fix_design_result", result); err != nil {
			slog.Error("loop task cause exception", "err", err)
			return
		}
	}
}

func (s *Server) fixTimerLoop(stop <-chan struct{}) {
	timer := time.NewTimer(time.Second)
	defer timer.Stop()
	select {
	case <-stop:
		return
	case <-timer.C:
	}
	run := func() {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()
		func() {
			defer func() {
				if rec := recover(); rec != nil {
					slog.Error("loop task cause exception", "panic", rec)
				}
			}()
			s.RunFixDesignScheduleOnce(ctx)
		}()
		func() {
			defer func() {
				if rec := recover(); rec != nil {
					slog.Error("loop task cause exception", "panic", rec)
				}
			}()
			s.RunFixCodeScheduleOnce(ctx)
		}()
	}
	run()
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-stop:
			return
		case <-ticker.C:
			run()
		}
	}
}
