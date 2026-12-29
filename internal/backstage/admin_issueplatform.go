package backstage

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

const tipsRechargeFail int32 = 400006

func registerAdminIssueplatform(s *Server) {
	s.mux.HandleFunc("/api/fushun/login", s.handleFuShunLogin)
	s.mux.HandleFunc("/api/fushun/recharge", s.handleFuShunRecharge)
	s.mux.HandleFunc("/api/yile/recharge", s.handleYiLeRecharge)
	s.mux.HandleFunc("/api/yile/checkLogin", s.handleYiLeCheckLogin)
	s.mux.HandleFunc("/api/wabo/recharge", s.handleWaboRecharge)
	s.mux.HandleFunc("/api/wabo/checkLogin", s.handleWaboCheckLogin)
}

// ---- settings tables (fushun_setting / yile_setting / wabo_setting id=1) ----

type dbFuShunSetting struct {
	GameID   string
	GameKey  string
	LoginURL string
}

type dbYiLeSetting struct {
	PlatformID int64
	GameID     string
	ProductKey string
	ChargeKey  string
	LoginURL   string
}

type dbWaboSetting struct {
	GameID   string
	GameKey  string
	LoginURL string
}

func ensureIssueSettings(ctx context.Context, db *sql.DB) error {
	now := time.Now().Truncate(time.Second)
	var n int
	if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM fushun_setting WHERE id = 1").Scan(&n); err != nil {
		return err
	}
	if n == 0 {
		if _, err := db.ExecContext(ctx, "INSERT INTO fushun_setting (insert_time, update_time, id, game_id, game_key, login_url) VALUES (?,?,?,?,?,?)",
			now, now, 1, "30128", "da371d609efdf1bf9c7e9d8fff364af9", "https://api.hnmaiji.com/server/code/"); err != nil {
			return err
		}
	}
	if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM yile_setting WHERE id = 1").Scan(&n); err != nil {
		return err
	}
	if n == 0 {
		if _, err := db.ExecContext(ctx, "INSERT INTO yile_setting (insert_time, update_time, id, platform_id, game_id, product_key, charge_key, login_url) VALUES (?,?,?,?,?,?,?,?)",
			now, now, 1, 0, "10910", "0f504f9466fb085b10be8fafe7debf65", "e581eea614f472e294cea85d75a2eb62", "https://oursdk.bingchenghuyu.com/cp/loginVerify"); err != nil {
			return err
		}
	}
	if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM wabo_setting WHERE id = 1").Scan(&n); err != nil {
		return err
	}
	if n == 0 {
		if _, err := db.ExecContext(ctx, "INSERT INTO wabo_setting (insert_time, update_time, id, game_id, game_key, login_url) VALUES (?,?,?,?,?,?)",
			now, now, 1, "15345", "sdasd", "https://game-gateway.bepicgames.com/api/server/token"); err != nil {
			return err
		}
	}
	return nil
}

func getFuShunSetting(ctx context.Context, db *sql.DB) (*dbFuShunSetting, error) {
	s := &dbFuShunSetting{}
	err := db.QueryRowContext(ctx, "SELECT COALESCE(game_id,''), COALESCE(game_key,''), COALESCE(login_url,'') FROM fushun_setting WHERE id = 1").Scan(&s.GameID, &s.GameKey, &s.LoginURL)
	if errors.Is(err, sql.ErrNoRows) {
		return &dbFuShunSetting{GameID: "30128", GameKey: "da371d609efdf1bf9c7e9d8fff364af9", LoginURL: "https://api.hnmaiji.com/server/code/"}, nil
	}
	return s, err
}

func getYiLeSetting(ctx context.Context, db *sql.DB) (*dbYiLeSetting, error) {
	s := &dbYiLeSetting{}
	err := db.QueryRowContext(ctx, "SELECT platform_id, COALESCE(game_id,''), COALESCE(product_key,''), COALESCE(charge_key,''), COALESCE(login_url,'') FROM yile_setting WHERE id = 1").Scan(&s.PlatformID, &s.GameID, &s.ProductKey, &s.ChargeKey, &s.LoginURL)
	if errors.Is(err, sql.ErrNoRows) {
		return &dbYiLeSetting{GameID: "10910", ProductKey: "0f504f9466fb085b10be8fafe7debf65", ChargeKey: "e581eea614f472e294cea85d75a2eb62", LoginURL: "https://oursdk.bingchenghuyu.com/cp/loginVerify"}, nil
	}
	return s, err
}

func getWaboSetting(ctx context.Context, db *sql.DB) (*dbWaboSetting, error) {
	s := &dbWaboSetting{}
	err := db.QueryRowContext(ctx, "SELECT COALESCE(game_id,''), COALESCE(game_key,''), COALESCE(login_url,'') FROM wabo_setting WHERE id = 1").Scan(&s.GameID, &s.GameKey, &s.LoginURL)
	if errors.Is(err, sql.ErrNoRows) {
		return &dbWaboSetting{GameID: "15345", GameKey: "sdasd", LoginURL: "https://game-gateway.bepicgames.com/api/server/token"}, nil
	}
	return s, err
}

// ---- ApiUtil helpers ----

// jointKeyValueToSource mirrors ApiUtil.jointKeyValueToSource: keys sorted
// ascending, "key=value<pairSep>" for each, then signKey appended.
func jointKeyValueToSource(params map[string]string, signKey, valueSep, pairSep string) string {
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	for _, k := range keys {
		b.WriteString(k)
		b.WriteString(valueSep)
		b.WriteString(params[k])
		b.WriteString(pairSep)
	}
	b.WriteString(signKey)
	return b.String()
}

// jointValueToSource mirrors ApiUtil.jointValueToSource: values in sorted key
// order concatenated, then signKey.
func jointValueToSource(params map[string]string, signKey string) string {
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	for _, k := range keys {
		b.WriteString(params[k])
	}
	b.WriteString(signKey)
	return b.String()
}

// javaURLEncode mirrors java.net.URLEncoder.encode(s, "UTF-8").
func javaURLEncode(s string) string {
	const hexDigits = "0123456789ABCDEF"
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '-' || c == '_' || c == '.' || c == '*' {
			b.WriteByte(c)
		} else if c == ' ' {
			b.WriteByte('+')
		} else {
			b.WriteByte('%')
			b.WriteByte(hexDigits[c>>4])
			b.WriteByte(hexDigits[c&0xf])
		}
	}
	return b.String()
}

func encodeMapJava(params map[string]string) string {
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, k+"="+javaURLEncode(params[k]))
	}
	return strings.Join(parts, "&")
}

// externalFormPost mirrors HttpUtil.formPost(url, map) -> response string
// (empty string on error; Java returns null).
func externalFormPost(urlStr string, params map[string]string) string {
	body := encodeMapJava(params)
	req, err := http.NewRequest(http.MethodPost, urlStr, strings.NewReader(body))
	if err != nil {
		return ""
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return ""
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return ""
	}
	return string(data)
}

// externalGet mirrors HttpUtil.get(url, map): GET url + "?" + form data.
func externalGet(urlStr string, params map[string]string) string {
	full := urlStr + "?" + encodeMapJava(params)
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get(full)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return ""
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return ""
	}
	return string(data)
}

func remoteIP(r *http.Request) string {
	for _, h := range []string{"X-Forwarded-For", "Proxy-Client-IP", "WL-Proxy-Client-IP", "HTTP_CLIENT_IP", "HTTP_X_FORWARDED_FOR"} {
		v := r.Header.Get(h)
		if v != "" && !strings.EqualFold(v, "unknown") {
			return v
		}
	}
	if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		return host
	}
	return r.RemoteAddr
}

// ---- RechargeExtra ----

type rechargeExtra struct {
	ProductID int32
	OrderID   string
	Money     int64
	OpenID    string
	PlayerID  int64
	Sign      string
	Level     int32
}

func decodeRechargeExtra(s string) (*rechargeExtra, error) {
	e := &rechargeExtra{}
	for _, part := range strings.Split(s, "#") {
		if part == "" {
			continue
		}
		sub := strings.Split(part, "=")
		if len(sub) < 2 {
			return nil, fmt.Errorf("bad extra part %q", part)
		}
		name, val := sub[0], sub[1]
		switch name {
		case "productId":
			v, err := strconv.Atoi(val)
			if err != nil {
				return nil, err
			}
			e.ProductID = int32(v)
		case "orderId":
			e.OrderID = val
		case "money":
			v, err := strconv.ParseInt(val, 10, 64)
			if err != nil {
				return nil, err
			}
			e.Money = v
		case "openId":
			e.OpenID = val
		case "playerId":
			v, err := strconv.ParseInt(val, 10, 64)
			if err != nil {
				return nil, err
			}
			e.PlayerID = v
		case "sign":
			e.Sign = val
		case "level":
			v, err := strconv.Atoi(val)
			if err != nil {
				return nil, err
			}
			e.Level = int32(v)
		}
	}
	return e, nil
}

func (e *rechargeExtra) buildSign(key string) string {
	params := map[string]string{
		"productId": strconv.Itoa(int(e.ProductID)),
		"orderId":   e.OrderID,
		"money":     strconv.FormatInt(e.Money, 10),
		"openId":    e.OpenID,
		"playerId":  strconv.FormatInt(e.PlayerID, 10),
	}
	return md5Hex(jointValueToSource(params, key))
}

// parseBigDecimalLongValue mirrors new BigDecimal(s).longValue(): truncates
// toward zero, accepts decimal point and exponent.
func parseBigDecimalLongValue(s string) (int64, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, fmt.Errorf("empty decimal")
	}
	// Parse as float64 then truncate (matches BigDecimal.longValue for typical inputs).
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, err
	}
	return int64(f), nil
}

// ---- recharge_callback insert ----

func insertRechargeCallback(ctx context.Context, db *sql.DB, c *dbRechargeCallback) error {
	now := time.Now().Truncate(time.Second)
	c.InsertTime, c.UpdateTime = now, now
	res, err := db.ExecContext(ctx,
		"INSERT INTO recharge_callback (insert_time, update_time, platform_id, channel_id, server_id, player_id, nick, open_id, level, sdk_order_id, game_order_id, money, product_id, product_name, give, remark, remark_idx, `test`, all_check, sign, local_sign, extra_sign, local_extra_sign, remote_ip, callback_data, game_response) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)",
		now, now, c.PlatformID, c.ChannelID, c.ServerID, c.PlayerID, c.Nick, c.OpenID, c.Level, c.SdkOrderID, c.GameOrderID, c.Money, c.ProductID, c.ProductName, c.Give, c.Remark, c.RemarkIdx, c.Test, boolStr(c.AllCheck), c.Sign, c.LocalSign, c.ExtraSign, c.LocalExtraSign, c.RemoteIP, c.CallbackData, c.GameResponse)
	if err != nil {
		return err
	}
	c.ID, _ = res.LastInsertId()
	return nil
}

func rechargeProductNameByID(ctx context.Context, db *sql.DB, id int32) (string, error) {
	var name string
	err := db.QueryRowContext(ctx, "SELECT COALESCE(name,'') FROM recharge_product_cfg WHERE id = ? LIMIT 1", id).Scan(&name)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return name, err
}

// fillCallbackCommon fills the shared RechargeCallback fields after the
// extra/sign checks (player, product, remote ip).
func (s *Server) fillCallbackCommon(ctx context.Context, r *http.Request, rc *dbRechargeCallback, extra *rechargeExtra, payMoney int64, sdkOrderID, gameOrderID string) error {
	rc.RemoteIP = remoteIP(r)
	rc.SdkOrderID = sdkOrderID
	rc.GameOrderID = gameOrderID
	rc.PlayerID = extra.PlayerID
	player, err := getBackstagePlayerByID(ctx, s.store.db, extra.PlayerID)
	if err != nil {
		return err
	}
	if player != nil {
		rc.Nick = player.Nick
		rc.PlatformID = player.PlatformID
		rc.ChannelID = player.ChannelID
		rc.ServerID = player.ServerID
	}
	rc.OpenID = extra.OpenID
	rc.Level = extra.Level
	rc.Money = payMoney
	rc.ProductID = extra.ProductID
	name, err := rechargeProductNameByID(ctx, s.store.db, extra.ProductID)
	if err != nil {
		return err
	}
	rc.ProductName = name
	return nil
}

// finalizeIssueCallback inserts the callback row, runs handleCallback (if the
// build succeeded) and returns the RechargeStatus.
func (s *Server) finalizeIssueCallback(ctx context.Context, rc *dbRechargeCallback, buildErr error) (int32, *adminError) {
	if err := insertRechargeCallback(ctx, s.store.db, rc); err != nil {
		return 0, adminInternal("issueplatform.insertCallback", err)
	}
	if buildErr != nil {
		slog.Error("充值回调处理异常", "err", buildErr)
		return rechargeStatusNone, nil
	}
	status, err := s.processRechargeCallback(ctx, rc)
	if err != nil {
		return status, adminInternal("issueplatform.handleCallback", err)
	}
	return status, nil
}

// ---- FuShunApiController ----

type fuShunLoginResponse struct {
	State int    `json:"state"`
	UID   int    `json:"uid"`
	Token string `json:"token"`
	Msg   string `json:"msg"`
}

// GET/POST /api/fushun/login?code=
func (s *Server) handleFuShunLogin(w http.ResponseWriter, r *http.Request) {
	form := parseAdminForm(r)
	code := formString(form, "code")
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	setting, err := getFuShunSetting(ctx, s.store.db)
	if err != nil {
		slog.Error("fushun setting query failed", "err", err)
		writeJSON(w, result{Code: -1, Message: "FAIL", Data: nil})
		return
	}
	params := map[string]string{"game_id": setting.GameID, "code": code}
	signSource := jointValueToSource(params, setting.GameKey)
	sign := md5Hex(signSource)
	slog.Info(fmt.Sprintf("fushun签名原文：%s", signSource))
	slog.Info(fmt.Sprintf("fushun登录签名：%s", sign))
	params["sign"] = sign
	response := externalFormPost(setting.LoginURL, params)
	slog.Info(fmt.Sprintf("fushun登录验证响应：%s", response))
	loginResponse := fuShunLoginResponse{}
	if response != "" {
		_ = json.Unmarshal([]byte(response), &loginResponse)
	}
	if loginResponse.State != 1 {
		writeJSON(w, result{Code: -1, Message: "FAIL", Data: nil})
		return
	}
	writeJSON(w, result{Code: 0, Message: "SUCCESS", Data: loginResponse})
}

type fuShunRechargeData struct {
	GameID     string `json:"game_id"`
	ServerID   string `json:"server_id"`
	RoleID     string `json:"role_id"`
	CpOrderNum string `json:"cp_order_num"`
	PtOrderNum string `json:"pt_order_num"`
	TotalFee   string `json:"total_fee"`
	UID        string `json:"uid"`
	Time       string `json:"time"`
	Ext        string `json:"ext"`
	Sign       string `json:"sign"`
}

type issueRechargeResponse struct {
	State int    `json:"state"`
	Msg   string `json:"msg"`
}

func writeRawJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json;charset=UTF-8")
	_ = json.NewEncoder(w).Encode(v)
}

// GET/POST /api/fushun/recharge
func (s *Server) handleFuShunRecharge(w http.ResponseWriter, r *http.Request) {
	form := parseAdminForm(r)
	data := fuShunRechargeData{
		GameID:     formString(form, "game_id"),
		ServerID:   formString(form, "server_id"),
		RoleID:     formString(form, "role_id"),
		CpOrderNum: formString(form, "cp_order_num"),
		PtOrderNum: formString(form, "pt_order_num"),
		TotalFee:   formString(form, "total_fee"),
		UID:        formString(form, "uid"),
		Time:       formString(form, "time"),
		Ext:        formString(form, "ext"),
		Sign:       formString(form, "sign"),
	}
	dataJSON, _ := json.Marshal(data)
	slog.Info(fmt.Sprintf("fushun充值回调请求: %s", string(dataJSON)))
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	setting, err := getFuShunSetting(ctx, s.store.db)
	if err != nil {
		slog.Error("fushun setting query failed", "err", err)
		writeRawJSON(w, issueRechargeResponse{State: int(tipsRechargeFail), Msg: "充值回调处理失败"})
		return
	}
	signParams := map[string]string{
		"game_id":      javaURLEncode(data.GameID),
		"server_id":    javaURLEncode(data.ServerID),
		"role_id":      javaURLEncode(data.RoleID),
		"cp_order_num": javaURLEncode(data.CpOrderNum),
		"pt_order_num": javaURLEncode(data.PtOrderNum),
		"total_fee":    javaURLEncode(data.TotalFee),
		"uid":          javaURLEncode(data.UID),
		"time":         javaURLEncode(data.Time),
		"ext":          javaURLEncode(data.Ext),
	}
	signSource := jointKeyValueToSource(signParams, "", "=", "&")
	signSource = signSource[:len(signSource)-1] + setting.GameKey
	localSign := md5Hex(signSource)
	slog.Info(fmt.Sprintf("fushun充值回调签名原文：%s", signSource))
	slog.Info(fmt.Sprintf("fushun充值回调签名：%s", data.Sign))
	slog.Info(fmt.Sprintf("fushun充值回调本地签名：%s", localSign))

	rc := &dbRechargeCallback{CallbackData: string(dataJSON)}
	var buildErr error
	func() {
		payMoney, err := parseBigDecimalLongValue(data.TotalFee)
		if err != nil {
			buildErr = err
			return
		}
		decodeExt, err := url.QueryUnescape(data.Ext)
		if err != nil {
			buildErr = err
			return
		}
		extra, err := decodeRechargeExtra(decodeExt)
		if err != nil {
			buildErr = err
			return
		}
		localExtraSign := extra.buildSign(s.bkKey())
		rc.Sign = data.Sign
		rc.LocalSign = localSign
		rc.ExtraSign = extra.Sign
		rc.LocalExtraSign = localExtraSign
		rc.AllCheck = true
		if localSign == data.Sign {
			appendRechargeRemark(rc, "验签通过")
		} else {
			appendRechargeRemark(rc, "验签不通过")
			rc.AllCheck = false
		}
		if localExtraSign == extra.Sign {
			appendRechargeRemark(rc, "扩展验签通过")
		} else {
			appendRechargeRemark(rc, "扩展验签不通过")
			rc.AllCheck = false
		}
		if payMoney == extra.Money {
			appendRechargeRemark(rc, "金额一致")
		} else {
			appendRechargeRemark(rc, "金额不一致")
			rc.AllCheck = false
		}
		if err := s.fillCallbackCommon(ctx, r, rc, extra, payMoney, data.PtOrderNum, data.CpOrderNum); err != nil {
			buildErr = err
			return
		}
	}()
	status, aerr := s.finalizeIssueCallback(ctx, rc, buildErr)
	if aerr != nil {
		writeJSON(w, result{Code: aerr.Code, Message: aerr.Message, Data: ""})
		return
	}
	if status == rechargeStatusSuccess || status == rechargeStatusRepeated {
		writeRawJSON(w, issueRechargeResponse{State: 1, Msg: "成功"})
	} else {
		writeRawJSON(w, issueRechargeResponse{State: int(tipsRechargeFail), Msg: "充值回调处理失败"})
	}
}

func (s *Server) bkKey() string {
	if s.backstageKey == "" {
		return "xiugouyouxi2023"
	}
	return s.backstageKey
}

// ---- YiLeApiController ----

// GET/POST /api/yile/recharge
func (s *Server) handleYiLeRecharge(w http.ResponseWriter, r *http.Request) {
	form := parseAdminForm(r)
	gameID := formString(form, "game_id")
	uid := formString(form, "uid")
	amount := formString(form, "amount")
	orderID := formString(form, "order_id")
	cpOrderID := formString(form, "cp_order_id")
	roleID := formString(form, "role_id")
	serverID := formString(form, "server_id")
	ext := formString(form, "ext")
	tm := formString(form, "time")
	sign := formString(form, "sign")
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	setting, err := getYiLeSetting(ctx, s.store.db)
	if err != nil {
		slog.Error("yile setting query failed", "err", err)
		w.Write([]byte("fail"))
		return
	}
	signParams := map[string]string{
		"game_id":     gameID,
		"uid":         uid,
		"amount":      amount,
		"order_id":    orderID,
		"cp_order_id": cpOrderID,
		"role_id":     roleID,
		"server_id":   serverID,
		"ext":         ext,
		"time":        tm,
	}
	signSource := jointKeyValueToSource(signParams, setting.ChargeKey, "=", "&")
	localSign := md5Hex(signSource)
	slog.Info(fmt.Sprintf("益乐充值回调签名原文：%s", signSource))
	slog.Info(fmt.Sprintf("益乐充值回调签名：%s", sign))
	slog.Info(fmt.Sprintf("益乐充值回调本地签名：%s", localSign))
	callbackData, _ := json.Marshal(signParams)
	rc := &dbRechargeCallback{CallbackData: string(callbackData)}
	var buildErr error
	func() {
		amountVal, err := parseBigDecimalLongValue(amount)
		if err != nil {
			buildErr = err
			return
		}
		payMoney := amountVal * 100
		decodeExt, err := url.QueryUnescape(ext)
		if err != nil {
			buildErr = err
			return
		}
		extra, err := decodeRechargeExtra(decodeExt)
		if err != nil {
			buildErr = err
			return
		}
		localExtraSign := extra.buildSign(s.bkKey())
		rc.Sign = sign
		rc.LocalSign = localSign
		rc.ExtraSign = extra.Sign
		rc.LocalExtraSign = localExtraSign
		rc.AllCheck = true
		if localSign == sign {
			appendRechargeRemark(rc, "验签通过")
		} else {
			appendRechargeRemark(rc, "验签不通过")
			rc.AllCheck = false
		}
		// 益乐的扩展参数只支持128个字符，所以扩展参数的验签，只匹配开头就好
		if strings.HasPrefix(localExtraSign, extra.Sign) {
			appendRechargeRemark(rc, "扩展验签通过")
		} else {
			appendRechargeRemark(rc, "扩展验签不通过")
			rc.AllCheck = false
		}
		if payMoney == extra.Money {
			appendRechargeRemark(rc, "金额一致")
		} else {
			appendRechargeRemark(rc, "金额不一致")
			rc.AllCheck = false
		}
		if err := s.fillCallbackCommon(ctx, r, rc, extra, payMoney, orderID, cpOrderID); err != nil {
			buildErr = err
			return
		}
	}()
	status, aerr := s.finalizeIssueCallback(ctx, rc, buildErr)
	if aerr != nil {
		writeJSON(w, result{Code: aerr.Code, Message: aerr.Message, Data: ""})
		return
	}
	w.Header().Set("Content-Type", "text/plain;charset=UTF-8")
	if status == rechargeStatusSuccess || status == rechargeStatusRepeated {
		_, _ = w.Write([]byte("success"))
	} else {
		_, _ = w.Write([]byte("fail"))
	}
}

type yiLeLoginResponse struct {
	Code int `json:"code"`
}

// GET/POST /api/yile/checkLogin?uid=&token=&loginTime=
func (s *Server) handleYiLeCheckLogin(w http.ResponseWriter, r *http.Request) {
	form := parseAdminForm(r)
	uid := formString(form, "uid")
	token := formString(form, "token")
	loginTime := formString(form, "loginTime")
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	setting, err := getYiLeSetting(ctx, s.store.db)
	if err != nil {
		slog.Error("yile setting query failed", "err", err)
		writeJSON(w, result{Code: -1, Message: "FAIL", Data: nil})
		return
	}
	params := map[string]string{
		"game_id":    setting.GameID,
		"uid":        uid,
		"token":      token,
		"login_time": loginTime,
		"check_time": strconv.FormatInt(time.Now().Unix(), 10),
	}
	signSource := jointKeyValueToSource(params, setting.ProductKey, "=", "&")
	sign := md5Hex(signSource)
	params["sign"] = sign
	slog.Info(fmt.Sprintf("益乐签名原文：%s", signSource))
	slog.Info(fmt.Sprintf("益乐登录签名：%s", sign))
	response := externalFormPost(setting.LoginURL, params)
	slog.Info(fmt.Sprintf("益乐登录验证相应：%s", response))
	loginResponse := yiLeLoginResponse{}
	if response != "" {
		_ = json.Unmarshal([]byte(response), &loginResponse)
	}
	if loginResponse.Code == 20000 {
		writeJSON(w, result{Code: 0, Message: "SUCCESS", Data: nil})
	} else {
		writeJSON(w, result{Code: -1, Message: "FAIL", Data: nil})
	}
}

// ---- WaboApiController ----

type waboRechargeData struct {
	Ev              string `json:"ev"`
	GameID          string `json:"gameId"`
	Pn              string `json:"pn"`
	System          string `json:"system"`
	GameAccountID   string `json:"gameAccountId"`
	GameOrderID     string `json:"gameOrderId"`
	CpOrderID       string `json:"cpOrderId"`
	ExtraInfo       string `json:"extraInfo"`
	ItemID          string `json:"itemId"`
	ItemDoublePrice string `json:"itemDoublePrice"`
	ItemCurrency    string `json:"itemCurrency"`
	TransactionID   string `json:"transactionId"`
	PayTime         string `json:"payTime"`
	PayTimeStr      string `json:"payTimeStr"`
	Timestamp       string `json:"timestamp"`
}

type waboLoginState struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
}

type waboLoginData struct {
	GameID        string `json:"gameId"`
	GameAccountID string `json:"gameAccountId"`
	System        string `json:"system"`
	Pn            string `json:"pn"`
	DeviceID      string `json:"deviceId"`
	LoginType     string `json:"loginType"`
	Uniqe         string `json:"uniqe"`
	LoginTime     string `json:"loginTime"`
	ExpiredTime   string `json:"expiredTime"`
}

type waboLoginResponse struct {
	State waboLoginState `json:"state"`
	Data  waboLoginData  `json:"data"`
}

// writePlainStatus writes a text/plain response with an arbitrary HTTP status
// code. Go's ResponseWriter panics for codes above 999 (Wabo uses 400006), so
// non-standard codes are written directly on the hijacked connection.
func writePlainStatus(w http.ResponseWriter, status int, body string) {
	if status >= 100 && status <= 999 {
		w.Header().Set("Content-Type", "text/plain;charset=UTF-8")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
		return
	}
	h, ok := w.(http.Hijacker)
	if !ok {
		w.Header().Set("Content-Type", "text/plain;charset=UTF-8")
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(body))
		return
	}
	conn, buf, err := h.Hijack()
	if err != nil {
		return
	}
	defer conn.Close()
	_, _ = fmt.Fprintf(buf, "HTTP/1.1 %d\r\nContent-Type: text/plain;charset=UTF-8\r\nContent-Length: %d\r\nConnection: close\r\n\r\n%s", status, len(body), body)
	_ = buf.Flush()
}

// POST/GET /api/wabo/recharge?gameId=&timestamp=&sign= (JSON body)
func (s *Server) handleWaboRecharge(w http.ResponseWriter, r *http.Request) {
	query := parseAdminForm(r)
	gameID := formString(query, "gameId")
	timestamp := formString(query, "timestamp")
	sign := formString(query, "sign")
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	var data waboRechargeData
	if err := json.Unmarshal(body, &data); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	slog.Info(fmt.Sprintf("recharge.gameId: %s", gameID))
	slog.Info(fmt.Sprintf("recharge.timestamp: %s", timestamp))
	slog.Info(fmt.Sprintf("recharge.sign: %s", sign))
	dataJSON, _ := json.Marshal(data)
	slog.Info(fmt.Sprintf("recharge.rechargeData: %s", string(dataJSON)))
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	setting, err := getWaboSetting(ctx, s.store.db)
	if err != nil {
		slog.Error("wabo setting query failed", "err", err)
		writePlainStatus(w, int(tipsRechargeFail), "fail")
		return
	}
	signSource := jointKeyValueToSource(map[string]string{"gameId": gameID, "timestamp": timestamp}, setting.GameKey, "=", "&")
	localSign := md5Hex(signSource)
	slog.Info(fmt.Sprintf("wabo充值回调签名原文：%s", signSource))
	slog.Info(fmt.Sprintf("wabo充值回调签名：%s", sign))
	slog.Info(fmt.Sprintf("wabo充值回调本地签名：%s", localSign))
	rc := &dbRechargeCallback{}
	var buildErr error
	func() {
		data.Timestamp = timestamp
		cb, _ := json.Marshal(data)
		rc.CallbackData = string(cb)
		price, err := parseBigDecimalLongValue(data.ItemDoublePrice)
		if err != nil {
			buildErr = err
			return
		}
		payMoney := price * 100
		decodeExt, err := url.QueryUnescape(data.ExtraInfo)
		if err != nil {
			buildErr = err
			return
		}
		extra, err := decodeRechargeExtra(decodeExt)
		if err != nil {
			buildErr = err
			return
		}
		localExtraSign := extra.buildSign(s.bkKey())
		rc.Sign = sign
		rc.LocalSign = localSign
		rc.ExtraSign = extra.Sign
		rc.LocalExtraSign = localExtraSign
		rc.AllCheck = true
		if localSign == sign {
			appendRechargeRemark(rc, "验签通过")
		} else {
			appendRechargeRemark(rc, "验签不通过")
			rc.AllCheck = false
		}
		if localExtraSign == extra.Sign {
			appendRechargeRemark(rc, "扩展验签通过")
		} else {
			appendRechargeRemark(rc, "扩展验签不通过")
			rc.AllCheck = false
		}
		if payMoney == extra.Money {
			appendRechargeRemark(rc, "金额一致")
		} else {
			appendRechargeRemark(rc, "金额不一致")
			rc.AllCheck = false
		}
		if err := s.fillCallbackCommon(ctx, r, rc, extra, payMoney, data.GameOrderID, data.CpOrderID); err != nil {
			buildErr = err
			return
		}
	}()
	status, aerr := s.finalizeIssueCallback(ctx, rc, buildErr)
	if aerr != nil {
		writeJSON(w, result{Code: aerr.Code, Message: aerr.Message, Data: ""})
		return
	}
	if status == rechargeStatusSuccess || status == rechargeStatusRepeated {
		writePlainStatus(w, http.StatusOK, "success")
	} else {
		writePlainStatus(w, int(tipsRechargeFail), "fail")
	}
}

// GET/POST /api/wabo/checkLogin?token=
func (s *Server) handleWaboCheckLogin(w http.ResponseWriter, r *http.Request) {
	form := parseAdminForm(r)
	token := formString(form, "token")
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	setting, err := getWaboSetting(ctx, s.store.db)
	if err != nil {
		slog.Error("wabo setting query failed", "err", err)
		writeJSON(w, result{Code: -1, Message: "FAIL", Data: nil})
		return
	}
	params := map[string]string{
		"gameId":    setting.GameID,
		"token":     token,
		"timestamp": strconv.FormatInt(time.Now().UnixMilli(), 10),
	}
	signSource := jointKeyValueToSource(params, setting.GameKey, "=", "&")
	sign := md5Hex(signSource)
	params["sign"] = sign
	slog.Info(fmt.Sprintf("wabo签名原文：%s", signSource))
	slog.Info(fmt.Sprintf("wabo登录签名：%s", sign))
	response := externalGet(setting.LoginURL, params)
	slog.Info(fmt.Sprintf("wabo登录验证相应：%s", response))
	loginResponse := waboLoginResponse{}
	if response != "" {
		_ = json.Unmarshal([]byte(response), &loginResponse)
	}
	if loginResponse.State.Code == 0 {
		writeJSON(w, result{Code: 0, Message: "SUCCESS", Data: nil})
	} else {
		writeJSON(w, result{Code: -1, Message: "FAIL", Data: nil})
	}
}
