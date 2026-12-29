package backstage

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"math/rand"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

func registerAdminConfig(s *Server) {
	s.registerAdminRoute("/giftCodeCfg/data.auth", "GiftCodeCfgController", s.handleGiftCodeCfgData)
	s.registerAdminRoute("/giftCodeCfg/refresh.auth", "GiftCodeCfgController", s.handleGiftCodeCfgRefresh)
	s.registerAdminRoute("/giftCodeCfg/options.do", "GiftCodeCfgController", s.handleGiftCodeCfgOptions)

	s.registerAdminRoute("/giftCode/data.auth", "GiftCodeController", s.handleGiftCodeData)
	s.registerAdminRoute("/giftCode/save.authw", "GiftCodeController", s.handleGiftCodeSave)

	s.registerAdminRoute("/giftCodeShareLog/data.auth", "GiftCodeShareLogController", s.handleGiftCodeShareLogData)

	s.registerAdminRoute("/gameCause/data.auth", "GameCauseController", s.handleGameCauseData)
	s.registerAdminRoute("/gameCause/refresh.auth", "GameCauseController", s.handleGameCauseRefresh)
	s.registerAdminRoute("/gameCause/options.do", "GameCauseController", s.handleGameCauseOptions)

	s.registerAdminRoute("/itemCfg/data.auth", "ItemCfgController", s.handleItemCfgData)
	s.registerAdminRoute("/itemCfg/refresh.auth", "ItemCfgController", s.handleItemCfgRefresh)
	s.registerAdminRoute("/itemCfg/options.do", "ItemCfgController", s.handleItemCfgOptions)

	s.registerAdminRoute("/rechargeProductCfg/data.auth", "RechargeProductCfgController", s.handleRechargeProductCfgData)
	s.registerAdminRoute("/rechargeProductCfg/refresh.auth", "RechargeProductCfgController", s.handleRechargeProductCfgRefresh)

	s.registerAdminRoute("/clientLog/data.auth", "ClientLogController", s.handleClientLogData)
}

// x1HTTPGet mirrors X1HttpUtil.get: GET url and parse ServerResponse; nil on
// any transport/parse error (logged as ERROR like Java).
func x1HTTPGet(sv *dbServer, path string) *serverResponse {
	httpURL := "http://" + sv.InternalIP + ":" + strconv.FormatInt(int64(sv.HTTPPort), 10) + path
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get(httpURL)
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

// randomRunningServer mirrors GameServerService.randomRunning: iterate all
// game servers, GET /serverApi/testRunning, return the first responding one.
func (s *Server) randomRunningServer(ctx context.Context) (*dbServer, error) {
	servers, err := listServers(ctx, s.store.db)
	if err != nil {
		return nil, err
	}
	for _, sv := range servers {
		if x1HTTPGet(sv, "/serverApi/testRunning") == nil {
			continue
		}
		slog.Info("当前可用的服务为" + strconv.Itoa(int(sv.ID)) + "-" + strconv.Itoa(int(sv.ServerID)) + "-" + sv.Name)
		return sv, nil
	}
	slog.Info("没有可用的服务器")
	return nil, nil
}

func parseJSONList(data string, out any) error {
	trimmed := strings.TrimSpace(data)
	if trimmed == "" || trimmed == "null" {
		return nil
	}
	return json.Unmarshal([]byte(trimmed), out)
}

// ---- GiftCodeCfgController ----

func (s *Server) handleGiftCodeCfgData(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	count, rows, err := queryGiftCodeCfgs(ctx, s.store.db, formInt(form, "page"), formInt(form, "limit"))
	if err != nil {
		return adminInternal("giftCodeCfg.data", err)
	}
	out := make([]giftCodeCfgJSON, 0, len(rows))
	for _, row := range rows {
		out = append(out, row.toJSON())
	}
	writeAdminOK(w, pageDataJSON{Count: count, Data: out})
	return nil
}

func (s *Server) handleGiftCodeCfgRefresh(w http.ResponseWriter, r *http.Request, _ url.Values, _ *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	sv, err := s.randomRunningServer(ctx)
	if err != nil {
		return adminInternal("giftCodeCfg.refresh.server", err)
	}
	if sv == nil {
		return adminInternal("giftCodeCfg.refresh.server", errors.New("没有可用的服务器"))
	}
	resp := x1FormPost(sv, "/giftCodeApi/update", map[string]string{})
	if resp == nil {
		return adminInternal("giftCodeCfg.refresh.post", errors.New("请求游戏服返回null"))
	}
	var forms []struct {
		ID   int32  `json:"id"`
		Name string `json:"name"`
	}
	if err := parseJSONList(resp.Data, &forms); err != nil {
		return adminInternal("giftCodeCfg.refresh.parse", err)
	}
	list := make([]*dbGiftCodeCfg, 0, len(forms))
	for _, f := range forms {
		list = append(list, &dbGiftCodeCfg{ID: f.ID, Name: f.Name})
	}
	if err := replaceGiftCodeCfgs(ctx, s.store.db, list); err != nil {
		return adminInternal("giftCodeCfg.refresh.replace", err)
	}
	writeAdminOK(w, nil)
	return nil
}

func (s *Server) handleGiftCodeCfgOptions(w http.ResponseWriter, r *http.Request, _ url.Values, _ *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	rows, err := listAllGiftCodeCfgs(ctx, s.store.db)
	if err != nil {
		return adminInternal("giftCodeCfg.options", err)
	}
	opts := newDropDownOptions()
	for _, row := range rows {
		opts.Options = append(opts.Options, dropDownOption{Value: int64(row.ID), Text: row.Name})
	}
	writeAdminOK(w, opts)
	return nil
}

// ---- GiftCodeController ----

func (s *Server) handleGiftCodeData(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	count, rows, err := queryGiftCodes(ctx, s.store.db, giftCodeFilter{
		ConfigID:   int32(formInt(form, "configId")),
		Code:       formString(form, "code"),
		PlayerID:   formInt64(form, "playerId"),
		PlayerName: formString(form, "playerName"),
		Page:       formInt(form, "page"),
		Limit:      formInt(form, "limit"),
	})
	if err != nil {
		return adminInternal("giftCode.data", err)
	}
	out := make([]giftCodeJSON, 0, len(rows))
	for _, row := range rows {
		out = append(out, row.toJSON())
	}
	writeAdminOK(w, pageDataJSON{Count: count, Data: out})
	return nil
}

var giftCodeLetters = []byte("23456789abcdefghjkmnpqrstuvwxyzABCDEFGHJKMNPQRSTUVWXYZ")

func randomGiftCode(bits int) string {
	b := make([]byte, 0, bits)
	for i := 0; i < bits; i++ {
		b = append(b, giftCodeLetters[rand.Intn(len(giftCodeLetters))])
	}
	return string(b)
}

func (s *Server) handleGiftCodeSave(w http.ResponseWriter, r *http.Request, form url.Values, sess *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	currChannel, aerr := s.currChannel(sess.UserID)
	if aerr != nil {
		return aerr
	}
	curr, aerr := s.adminCurrUser(ctx, sess)
	if aerr != nil {
		return aerr
	}
	typ := int32(formInt(form, "type"))
	configID := int32(formInt(form, "configId"))
	cfg, err := getGiftCodeCfgByID(ctx, s.store.db, configID)
	if err != nil {
		return adminInternal("giftCode.save.cfg", err)
	}
	configName := ""
	if cfg != nil {
		configName = cfg.Name
	}
	if typ == 1 {
		row := &dbGiftCode{
			Code:       formString(form, "code"),
			ChannelID:  currChannel,
			Type:       1,
			ConfigID:   configID,
			ConfigName: configName,
			UserID:     curr.ID,
			UserName:   curr.Name,
			PlayerID:   0,
			PlayerName: "",
		}
		if err := insertGiftCode(ctx, s.store.db, row); err != nil {
			return adminInternal("giftCode.save.insert", err)
		}
		writeAdminOK(w, nil)
		return nil
	}
	num := formInt(form, "num")
	batch := make([]*dbGiftCode, 0, 100)
	flush := func() {
		if len(batch) == 0 {
			return
		}
		if err := insertGiftCodesBatch(ctx, s.store.db, batch); err != nil {
			// Java tryInsertCodes: batch failed -> insert one by one, discarding duplicates.
			for _, row := range batch {
				_ = insertGiftCode(ctx, s.store.db, row)
			}
		}
		batch = batch[:0]
	}
	for i := 0; i < num; i++ {
		batch = append(batch, &dbGiftCode{
			Code:       randomGiftCode(8),
			ChannelID:  currChannel,
			Type:       2,
			ConfigID:   configID,
			ConfigName: configName,
			UserID:     curr.ID,
			UserName:   curr.Name,
			PlayerID:   0,
			PlayerName: "",
		})
		if len(batch) >= 100 {
			flush()
		}
	}
	flush()
	writeAdminOK(w, nil)
	return nil
}

// ---- GiftCodeShareLogController ----

func (s *Server) handleGiftCodeShareLogData(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	count, rows, err := queryGiftCodeShareLogs(ctx, s.store.db, giftCodeShareLogFilter{
		Code:       formString(form, "code"),
		PlayerID:   formInt64(form, "playerId"),
		PlayerName: formString(form, "playerName"),
		Page:       formInt(form, "page"),
		Limit:      formInt(form, "limit"),
	})
	if err != nil {
		return adminInternal("giftCodeShareLog.data", err)
	}
	out := make([]giftCodeShareLogJSON, 0, len(rows))
	for _, row := range rows {
		out = append(out, row.toJSON())
	}
	writeAdminOK(w, pageDataJSON{Count: count, Data: out})
	return nil
}

// ---- public /api/canUseCode ----

type giftCodeResponseJSON struct {
	GiftConfigID int32 `json:"giftConfigId"`
	TipsCode     int32 `json:"tipsCode"`
}

func writeCanUseCode(w http.ResponseWriter, resp giftCodeResponseJSON) {
	body, _ := json.Marshal(resp)
	w.Header().Set("Content-Type", "application/json;charset=UTF-8")
	_, _ = w.Write(body)
}

func (s *Server) handleCanUseCode(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseForm()
	channelID, err1 := strconv.ParseInt(r.FormValue("channelId"), 10, 64)
	playerID, err2 := strconv.ParseInt(r.FormValue("playerId"), 10, 64)
	code := r.FormValue("code")
	playerName := r.FormValue("playerName")
	if err1 != nil || err2 != nil || code == "" || !r.Form.Has("playerName") {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	row, err := getGiftCodeByChannelCode(ctx, s.store.db, channelID, code)
	if err != nil {
		slog.Error("canUseCode query gift_code failed", "err", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	resp := giftCodeResponseJSON{}
	if row == nil {
		resp.TipsCode = 1
		writeCanUseCode(w, resp)
		return
	}
	if row.Type == 1 {
		used, err := shareLogExists(ctx, s.store.db, playerID, code)
		if err != nil {
			slog.Error("canUseCode query share log failed", "err", err)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
		if used {
			resp.TipsCode = 3
			writeCanUseCode(w, resp)
			return
		}
		if err := insertGiftCodeShareLog(ctx, s.store.db, code, playerID, playerName); err != nil {
			slog.Error("canUseCode insert share log failed", "err", err)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
		resp.GiftConfigID = row.ConfigID
		writeCanUseCode(w, resp)
		return
	}
	if row.PlayerID != 0 {
		resp.TipsCode = 2
		writeCanUseCode(w, resp)
		return
	}
	used, err := giftCodeUsedByPlayer(ctx, s.store.db, channelID, row.ConfigID, playerID)
	if err != nil {
		slog.Error("canUseCode query used code failed", "err", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	if used {
		resp.TipsCode = 3
		writeCanUseCode(w, resp)
		return
	}
	if err := updateGiftCodeUnuse(ctx, s.store.db, row.ID, playerID, playerName); err != nil {
		slog.Error("canUseCode update code failed", "err", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	resp.GiftConfigID = row.ConfigID
	writeCanUseCode(w, resp)
}

// ---- GameCauseController ----

func (s *Server) handleGameCauseData(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	count, rows, err := queryGameCauses(ctx, s.store.db, formInt(form, "page"), formInt(form, "limit"))
	if err != nil {
		return adminInternal("gameCause.data", err)
	}
	out := make([]gameCauseCfgJSON, 0, len(rows))
	for _, row := range rows {
		out = append(out, row.toJSON())
	}
	writeAdminOK(w, pageDataJSON{Count: count, Data: out})
	return nil
}

func (s *Server) handleGameCauseRefresh(w http.ResponseWriter, r *http.Request, _ url.Values, _ *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	servers, err := listServers(ctx, s.store.db)
	if err != nil {
		return adminInternal("gameCause.refresh.servers", err)
	}
	if len(servers) == 0 {
		return adminInternal("gameCause.refresh.servers", errors.New("没有可用的服务器"))
	}
	resp := x1FormPost(servers[0], "/gameCauseApi/update", map[string]string{})
	if resp == nil {
		return adminInternal("gameCause.refresh.post", errors.New("请求游戏服返回null"))
	}
	var forms []struct {
		ID   int64  `json:"id"`
		Name string `json:"name"`
	}
	if err := parseJSONList(resp.Data, &forms); err != nil {
		return adminInternal("gameCause.refresh.parse", err)
	}
	list := make([]*dbGameCause, 0, len(forms))
	for _, f := range forms {
		list = append(list, &dbGameCause{ID: f.ID, Name: f.Name})
	}
	if err := upsertGameCauses(ctx, s.store.db, list); err != nil {
		return adminInternal("gameCause.refresh.upsert", err)
	}
	writeAdminOK(w, nil)
	return nil
}

func (s *Server) handleGameCauseOptions(w http.ResponseWriter, r *http.Request, _ url.Values, _ *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	rows, err := listGameCauseConfigs(ctx, s.store.db)
	if err != nil {
		return adminInternal("gameCause.options", err)
	}
	opts := newDropDownOptions()
	for _, row := range rows {
		opts.Options = append(opts.Options, dropDownOption{Value: row.ID, Text: row.Name})
	}
	writeAdminOK(w, opts)
	return nil
}

// ---- ItemCfgController ----

func (s *Server) handleItemCfgData(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	count, rows, err := queryItemCfgs(ctx, s.store.db, formInt(form, "page"), formInt(form, "limit"))
	if err != nil {
		return adminInternal("itemCfg.data", err)
	}
	out := make([]itemCfgJSON, 0, len(rows))
	for _, row := range rows {
		out = append(out, row.toJSON())
	}
	writeAdminOK(w, pageDataJSON{Count: count, Data: out})
	return nil
}

func (s *Server) handleItemCfgRefresh(w http.ResponseWriter, r *http.Request, _ url.Values, _ *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	sv, err := s.randomRunningServer(ctx)
	if err != nil {
		return adminInternal("itemCfg.refresh.server", err)
	}
	if sv == nil {
		return adminInternal("itemCfg.refresh.server", errors.New("没有可用的服务器"))
	}
	resp := x1FormPost(sv, "/itemCfgApi/update", map[string]string{})
	if resp == nil {
		return adminInternal("itemCfg.refresh.post", errors.New("请求游戏服返回null"))
	}
	var forms []struct {
		ID   int32  `json:"id"`
		Name string `json:"name"`
	}
	if err := parseJSONList(resp.Data, &forms); err != nil {
		return adminInternal("itemCfg.refresh.parse", err)
	}
	list := make([]*dbItemCfg, 0, len(forms))
	for _, f := range forms {
		list = append(list, &dbItemCfg{ID: f.ID, Name: f.Name})
	}
	if err := replaceItemCfgs(ctx, s.store.db, list); err != nil {
		return adminInternal("itemCfg.refresh.replace", err)
	}
	writeAdminOK(w, nil)
	return nil
}

func (s *Server) handleItemCfgOptions(w http.ResponseWriter, r *http.Request, _ url.Values, _ *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	rows, err := listAllItemCfgs(ctx, s.store.db)
	if err != nil {
		return adminInternal("itemCfg.options", err)
	}
	opts := newDropDownOptions()
	for _, row := range rows {
		opts.Options = append(opts.Options, dropDownOption{Value: int64(row.ID), Text: row.Name})
	}
	writeAdminOK(w, opts)
	return nil
}

// ---- RechargeProductCfgController ----

func (s *Server) handleRechargeProductCfgData(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	count, rows, err := queryRechargeProductCfgs(ctx, s.store.db, formInt(form, "page"), formInt(form, "limit"))
	if err != nil {
		return adminInternal("rechargeProductCfg.data", err)
	}
	out := make([]rechargeProductCfgJSON, 0, len(rows))
	for _, row := range rows {
		out = append(out, row.toJSON())
	}
	writeAdminOK(w, pageDataJSON{Count: count, Data: out})
	return nil
}

func (s *Server) handleRechargeProductCfgRefresh(w http.ResponseWriter, r *http.Request, _ url.Values, _ *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	sv, err := s.randomRunningServer(ctx)
	if err != nil {
		return adminInternal("rechargeProductCfg.refresh.server", err)
	}
	if sv == nil {
		return adminInternal("rechargeProductCfg.refresh.server", errors.New("没有可用的服务器"))
	}
	resp := x1FormPost(sv, "/rechargeProductCfgApi/update", map[string]string{})
	if resp == nil {
		return adminInternal("rechargeProductCfg.refresh.post", errors.New("请求游戏服返回null"))
	}
	var forms []struct {
		ID    int32  `json:"id"`
		Name  string `json:"name"`
		Desc  string `json:"desc"`
		Money int64  `json:"money"`
	}
	if err := parseJSONList(resp.Data, &forms); err != nil {
		return adminInternal("rechargeProductCfg.refresh.parse", err)
	}
	list := make([]*dbRechargeProductCfg, 0, len(forms))
	for _, f := range forms {
		list = append(list, &dbRechargeProductCfg{ID: f.ID, Name: f.Name, Describe: f.Desc, Money: f.Money})
	}
	if err := replaceRechargeProductCfgs(ctx, s.store.db, list); err != nil {
		return adminInternal("rechargeProductCfg.refresh.replace", err)
	}
	writeAdminOK(w, nil)
	return nil
}

// ---- ClientLogController ----

func (s *Server) handleClientLogData(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	count, rows, err := queryClientLogs(ctx, s.store.db, formInt(form, "page"), formInt(form, "limit"))
	if err != nil {
		return adminInternal("clientLog.data", err)
	}
	out := make([]clientLogJSON, 0, len(rows))
	for _, row := range rows {
		out = append(out, row.toJSON())
	}
	writeAdminOK(w, pageDataJSON{Count: count, Data: out})
	return nil
}
