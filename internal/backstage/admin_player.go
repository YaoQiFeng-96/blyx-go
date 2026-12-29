package backstage

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// TipsCode codes used by the player / whiteList / forbidList / godFinger
// backstage modules (x1-backstage TipsCode). 400001 (PLAYER_NOT_EXIST) is
// declared as tipsPlayerNotExist in admin_mail.go.
const (
	tipsPlayerNotInChannel   int32 = 400005
	tipsGodFingerPlayerWrong int32 = 500001
	tipsGodFingerBiggerZero  int32 = 500002
	tipsGodFingerNotExist    int32 = 500003
)

func registerAdminPlayer(s *Server) {
	// PlayerController
	s.registerAdminRoute("/player/data.auth", "PlayerController", s.handlePlayerData)
	s.registerAdminRoute("/player/detail.auth", "PlayerController", s.handlePlayerDetail)
	s.registerAdminRoute("/player/hero.auth", "PlayerController", s.handlePlayerHero)
	s.registerAdminRoute("/player/bag.auth", "PlayerController", s.handlePlayerBag)

	// WhiteListController
	s.registerAdminRoute("/whiteList/data.auth", "WhiteListController", s.handleWhiteListData)
	s.registerAdminRoute("/whiteList/add.authw", "WhiteListController", s.handleWhiteListAdd)
	s.registerAdminRoute("/whiteList/delete.authw", "WhiteListController", s.handleWhiteListDelete)

	// ForbidListController
	s.registerAdminRoute("/forbidList/data.auth", "ForbidListController", s.handleForbidListData)
	s.registerAdminRoute("/forbidList/add.authw", "ForbidListController", s.handleForbidListAdd)
	s.registerAdminRoute("/forbidList/delete.authw", "ForbidListController", s.handleForbidListDelete)
	s.registerAdminRoute("/forbidList/send.auth", "ForbidListController", s.handleForbidListSend)

	// GodFingerController
	s.registerAdminRoute("/godFinger/data.auth", "GodFingerController", s.handleGodFingerData)
	s.registerAdminRoute("/godFinger/save.authw", "GodFingerController", s.handleGodFingerSave)
	s.registerAdminRoute("/godFinger/delete.authw", "GodFingerController", s.handleGodFingerDelete)
}

// ---- PlayerController ----

type playerInfoVoJSON struct {
	ID            int64  `json:"id"`
	ChannelInfo   string `json:"channelInfo"`
	ServerInfo    string `json:"serverInfo"`
	PlayerID      int64  `json:"playerId"`
	OpenID        string `json:"openId"`
	Nick          string `json:"nick"`
	Head          string `json:"head"`
	Sex           int32  `json:"sex"`
	Level         int32  `json:"level"`
	Gold          int64  `json:"gold"`
	Diamond       int64  `json:"diamond"`
	Fighting      int64  `json:"fighting"`
	Recharge      int64  `json:"recharge"`
	Online        bool   `json:"online"`
	DailyOnline   int64  `json:"dailyOnline"`
	BornTime      *int64 `json:"bornTime"`
	LastLoginTime *int64 `json:"lastLoginTime"`
	QuickURL      string `json:"quickUrl"`
}

// javaFormatQuickURL mirrors String.format(quickUrl, openId, channelId,
// versionCode) with try/catch -> "". Supports %s/%S/%d with optional flags
// and width; any unsupported conversion or missing argument yields "".
func javaFormatQuickURL(format, openID string, channelID int64, versionCode int32) string {
	if format == "" {
		return ""
	}
	args := []string{openID, strconv.FormatInt(channelID, 10), strconv.FormatInt(int64(versionCode), 10)}
	var b strings.Builder
	argi := 0
	for i := 0; i < len(format); i++ {
		c := format[i]
		if c != '%' {
			b.WriteByte(c)
			continue
		}
		if i+1 < len(format) && format[i+1] == '%' {
			b.WriteByte('%')
			i++
			continue
		}
		j := i + 1
		for j < len(format) && strings.ContainsRune("-+ 0,#(", rune(format[j])) {
			j++
		}
		for j < len(format) && format[j] >= '0' && format[j] <= '9' {
			j++
		}
		if j < len(format) && format[j] == '.' {
			j++
			for j < len(format) && format[j] >= '0' && format[j] <= '9' {
				j++
			}
		}
		if j >= len(format) {
			return ""
		}
		conv := format[j]
		if argi >= len(args) {
			return ""
		}
		arg := args[argi]
		argi++
		switch conv {
		case 's', 'S':
			if conv == 'S' {
				arg = strings.ToUpper(arg)
			}
			b.WriteString(arg)
		case 'd':
			if _, err := strconv.ParseInt(arg, 10, 64); err != nil {
				return ""
			}
			b.WriteString(arg)
		default:
			return ""
		}
		i = j
	}
	return b.String()
}

func (s *Server) handlePlayerData(w http.ResponseWriter, r *http.Request, form url.Values, sess *adminSession) *adminError {
	currChannel, aerr := s.currChannel(sess.UserID)
	if aerr != nil {
		return aerr
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	versions, err := listClientVersionsByChannel(ctx, s.store.db, currChannel)
	if err != nil {
		return adminInternal("player.data.versions", err)
	}
	var currVersion *dbClientVersion
	for _, v := range versions {
		if v.ServerType != serverTypeNormal {
			continue
		}
		if currVersion == nil || v.VersionCode > currVersion.VersionCode {
			currVersion = v
		}
	}
	count, rows, err := queryBackstagePlayersPage(ctx, s.store.db, currChannel, formInt64(form, "playerId"),
		formString(form, "name"), formString(form, "openId"), formInt(form, "page"), formInt(form, "limit"))
	if err != nil {
		return adminInternal("player.data.query", err)
	}
	channelNames := map[int64]string{}
	serverNames := map[string]string{}
	out := make([]playerInfoVoJSON, 0, len(rows))
	for i, p := range rows {
		channelName, ok := channelNames[p.ChannelID]
		if !ok {
			ch, err := getChannel(ctx, s.store.db, p.ChannelID)
			if err == nil && ch != nil {
				channelName = ch.Name
			}
			channelNames[p.ChannelID] = channelName
		}
		key := strconv.FormatInt(p.ChannelID, 10) + "_" + strconv.FormatInt(int64(p.ServerID), 10)
		serverName, ok := serverNames[key]
		if !ok {
			sv, err := getServerByPlatformAndServer(ctx, s.store.db, p.PlatformID, p.ServerID)
			if err == nil && sv != nil {
				serverName = sv.Name
			}
			serverNames[key] = serverName
		}
		quickURL := ""
		if currVersion != nil {
			quickURL = javaFormatQuickURL(currVersion.QuickURL, p.OpenID, p.ChannelID, currVersion.VersionCode)
		}
		out = append(out, playerInfoVoJSON{
			ID:            int64(i + 1),
			ChannelInfo:   channelName + "[" + strconv.FormatInt(p.ChannelID, 10) + "]",
			ServerInfo:    strconv.FormatInt(int64(p.ServerID), 10) + "-" + serverName,
			PlayerID:      p.ID,
			OpenID:        p.OpenID,
			Nick:          p.Nick,
			Head:          p.Head,
			Sex:           p.Sex,
			Level:         p.Level,
			Gold:          p.Gold,
			Diamond:       p.Diamond,
			Fighting:      p.Fighting,
			Recharge:      0,
			Online:        p.Online,
			DailyOnline:   p.DailyOnline,
			BornTime:      msPtr(p.BornTime),
			LastLoginTime: msPtr(p.LastLoginTime),
			QuickURL:      quickURL,
		})
	}
	writeAdminOK(w, pageDataJSON{Count: count, Data: out})
	return nil
}

// gamePlayerDetailJSON is the PlayerDetailForm JSON produced by the game
// server (Gson: LocalDateTime as "yyyy-MM-dd HH:mm:ss" or "").
type gamePlayerDetailJSON struct {
	ID               int64  `json:"id"`
	OpenID           string `json:"openId"`
	ServerID         int32  `json:"serverId"`
	Nick             string `json:"nick"`
	Head             string `json:"head"`
	Sex              int32  `json:"sex"`
	Level            int32  `json:"level"`
	Exp              int64  `json:"exp"`
	Gold             int64  `json:"gold"`
	Diamond          int64  `json:"diamond"`
	NowFighting      int64  `json:"nowFighting"`
	HisMaxFighting   int64  `json:"hisMaxFighting"`
	ChangeNameNum    int32  `json:"changeNameNum"`
	Online           bool   `json:"online"`
	LastLoginTime    string `json:"lastLoginTime"`
	LastLogoutTime   string `json:"lastLogoutTime"`
	ForbidEndTime    string `json:"forbidEndTime"`
	DailyOnline      int64  `json:"dailyOnline"`
	RealTotalPay     int64  `json:"realTotalPay"`
	LoginIP          string `json:"loginIp"`
	LoginDeviceType  string `json:"loginDeviceType"`
	LoginDeviceID    string `json:"loginDeviceId"`
	LoginVersion     string `json:"loginVersion"`
	CreateIP         string `json:"createIp"`
	CreateDeviceType string `json:"createDeviceType"`
	CreateDeviceID   string `json:"createDeviceId"`
	CreateChannel    int64  `json:"createChannel"`
}

// playerDetailJSON mirrors PlayerDetailForm serialized by the backstage
// Jackson (LocalDateTime -> epoch millis).
type playerDetailJSON struct {
	ID               int64  `json:"id"`
	OpenID           string `json:"openId"`
	ServerID         int32  `json:"serverId"`
	Nick             string `json:"nick"`
	Head             string `json:"head"`
	Sex              int32  `json:"sex"`
	Level            int32  `json:"level"`
	Exp              int64  `json:"exp"`
	Gold             int64  `json:"gold"`
	Diamond          int64  `json:"diamond"`
	NowFighting      int64  `json:"nowFighting"`
	HisMaxFighting   int64  `json:"hisMaxFighting"`
	ChangeNameNum    int32  `json:"changeNameNum"`
	Online           bool   `json:"online"`
	LastLoginTime    *int64 `json:"lastLoginTime"`
	LastLogoutTime   *int64 `json:"lastLogoutTime"`
	ForbidEndTime    *int64 `json:"forbidEndTime"`
	DailyOnline      int64  `json:"dailyOnline"`
	RealTotalPay     int64  `json:"realTotalPay"`
	LoginIP          string `json:"loginIp"`
	LoginDeviceType  string `json:"loginDeviceType"`
	LoginDeviceID    string `json:"loginDeviceId"`
	LoginVersion     string `json:"loginVersion"`
	CreateIP         string `json:"createIp"`
	CreateDeviceType string `json:"createDeviceType"`
	CreateDeviceID   string `json:"createDeviceId"`
	CreateChannel    int64  `json:"createChannel"`
	OldPlayer        bool   `json:"oldPlayer"`
}

// gsonParseTime mirrors GsonUtil.LocalDateTimeAdapter.read: "" -> now,
// otherwise yyyy-MM-dd HH:mm:ss.
func gsonParseTime(s string) (time.Time, error) {
	if strings.TrimSpace(s) == "" {
		return time.Now(), nil
	}
	t, err := time.ParseInLocation("2006-01-02 15:04:05", strings.TrimSpace(s), time.Local)
	if err != nil {
		return time.Time{}, err
	}
	return t, nil
}

func (s *Server) handlePlayerDetail(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	playerID := formInt64(form, "playerId")
	player, err := getBackstagePlayerByID(ctx, s.store.db, playerID)
	if err != nil {
		return adminInternal("player.detail.player", err)
	}
	if player == nil {
		return adminErr(tipsPlayerNotExist, "未找到玩家%s", playerID)
	}
	sv, err := getServerByPlatformAndServer(ctx, s.store.db, player.PlatformID, player.ServerID)
	if err != nil {
		return adminInternal("player.detail.server", err)
	}
	if sv == nil {
		return adminInternal("player.detail.server", fmt.Errorf("game server not found platform=%d server=%d", player.PlatformID, player.ServerID))
	}
	resp := x1FormPost(sv, "/playerApi/info", map[string]string{"playerId": strconv.FormatInt(playerID, 10)})
	if resp == nil {
		return adminErr(tipsPlayerNotExist, "未找到玩家%s", playerID)
	}
	if resp.Code != 0 || strings.TrimSpace(resp.Data) == "" || resp.Data == "null" {
		return adminInternal("player.detail.parse", fmt.Errorf("code=%d message=%s", resp.Code, resp.Message))
	}
	var in gamePlayerDetailJSON
	if err := json.Unmarshal([]byte(resp.Data), &in); err != nil {
		return adminInternal("player.detail.parse", err)
	}
	lastLogin, err := gsonParseTime(in.LastLoginTime)
	if err != nil {
		return adminInternal("player.detail.lastLoginTime", err)
	}
	lastLogout, err := gsonParseTime(in.LastLogoutTime)
	if err != nil {
		return adminInternal("player.detail.lastLogoutTime", err)
	}
	forbidEnd, err := gsonParseTime(in.ForbidEndTime)
	if err != nil {
		return adminInternal("player.detail.forbidEndTime", err)
	}
	oldPlayer, err := isOldPlayer(ctx, s.store.db, player.OpenID, player.ServerID)
	if err != nil {
		return adminInternal("player.detail.isOld", err)
	}
	out := playerDetailJSON{
		ID:               in.ID,
		OpenID:           in.OpenID,
		ServerID:         in.ServerID,
		Nick:             in.Nick,
		Head:             in.Head,
		Sex:              in.Sex,
		Level:            in.Level,
		Exp:              in.Exp,
		Gold:             in.Gold,
		Diamond:          in.Diamond,
		NowFighting:      in.NowFighting,
		HisMaxFighting:   in.HisMaxFighting,
		ChangeNameNum:    in.ChangeNameNum,
		Online:           in.Online,
		LastLoginTime:    msPtr(lastLogin),
		LastLogoutTime:   msPtr(lastLogout),
		ForbidEndTime:    msPtr(forbidEnd),
		DailyOnline:      in.DailyOnline,
		RealTotalPay:     in.RealTotalPay,
		LoginIP:          in.LoginIP,
		LoginDeviceType:  in.LoginDeviceType,
		LoginDeviceID:    in.LoginDeviceID,
		LoginVersion:     in.LoginVersion,
		CreateIP:         in.CreateIP,
		CreateDeviceType: in.CreateDeviceType,
		CreateDeviceID:   in.CreateDeviceID,
		CreateChannel:    in.CreateChannel,
		OldPlayer:        oldPlayer,
	}
	writeAdminOK(w, pageDataJSON{Count: 1, Data: []playerDetailJSON{out}})
	return nil
}

type playerHeroJSON struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Quality  int32  `json:"quality"`
	Level    int32  `json:"level"`
	Num      int64  `json:"num"`
	Fighting int64  `json:"fighting"`
}

func (s *Server) handlePlayerHero(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	playerID := formInt64(form, "playerId")
	player, err := getBackstagePlayerByID(ctx, s.store.db, playerID)
	if err != nil {
		return adminInternal("player.hero.player", err)
	}
	if player == nil {
		return adminErr(tipsPlayerNotExist, "未找到玩家%s", playerID)
	}
	sv, err := getServerByPlatformAndServer(ctx, s.store.db, player.PlatformID, player.ServerID)
	if err != nil {
		return adminInternal("player.hero.server", err)
	}
	if sv == nil {
		return adminInternal("player.hero.server", fmt.Errorf("game server not found platform=%d server=%d", player.PlatformID, player.ServerID))
	}
	resp := x1FormPost(sv, "/playerApi/heroes", map[string]string{"playerId": strconv.FormatInt(playerID, 10)})
	if resp == nil {
		return adminInternal("player.hero.simplePost", fmt.Errorf("no response from %s", "/playerApi/heroes"))
	}
	if resp.Code != 0 {
		return adminInternal("player.hero.simplePost", fmt.Errorf("code=%d message=%s", resp.Code, resp.Message))
	}
	list := make([]playerHeroJSON, 0)
	if raw := strings.TrimSpace(resp.Data); raw != "" && raw != "null" {
		if err := json.Unmarshal([]byte(raw), &list); err != nil {
			return adminInternal("player.hero.parse", err)
		}
	}
	if list == nil {
		list = make([]playerHeroJSON, 0)
	}
	writeAdminOK(w, pageDataJSON{Count: int64(len(list)), Data: list})
	return nil
}

type playerBagJSON struct {
	ItemID   int32  `json:"itemId"`
	ItemName string `json:"itemName"`
	HaveNum  int64  `json:"haveNum"`
}

func (s *Server) handlePlayerBag(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	playerID := formInt64(form, "playerId")
	player, err := getBackstagePlayerByID(ctx, s.store.db, playerID)
	if err != nil {
		return adminInternal("player.bag.player", err)
	}
	if player == nil {
		return adminErr(tipsPlayerNotExist, "未找到玩家%s", playerID)
	}
	sv, err := getServerByPlatformAndServer(ctx, s.store.db, player.PlatformID, player.ServerID)
	if err != nil {
		return adminInternal("player.bag.server", err)
	}
	if sv == nil {
		return adminInternal("player.bag.server", fmt.Errorf("game server not found platform=%d server=%d", player.PlatformID, player.ServerID))
	}
	resp := x1FormPost(sv, "/playerApi/bag", map[string]string{"playerId": strconv.FormatInt(playerID, 10)})
	if resp == nil {
		return adminInternal("player.bag.simplePost", fmt.Errorf("no response from %s", "/playerApi/bag"))
	}
	if resp.Code != 0 {
		return adminInternal("player.bag.simplePost", fmt.Errorf("code=%d message=%s", resp.Code, resp.Message))
	}
	list := make([]playerBagJSON, 0)
	if raw := strings.TrimSpace(resp.Data); raw != "" && raw != "null" {
		if err := json.Unmarshal([]byte(raw), &list); err != nil {
			return adminInternal("player.bag.parse", err)
		}
	}
	if list == nil {
		list = make([]playerBagJSON, 0)
	}
	writeAdminOK(w, pageDataJSON{Count: int64(len(list)), Data: list})
	return nil
}

// ---- WhiteListController ----

func (s *Server) handleWhiteListData(w http.ResponseWriter, r *http.Request, form url.Values, sess *adminSession) *adminError {
	currChannel, aerr := s.currChannel(sess.UserID)
	if aerr != nil {
		return aerr
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	count, rows, err := queryWhiteListsPage(ctx, s.store.db, currChannel, formString(form, "openId"), formInt(form, "page"), formInt(form, "limit"))
	if err != nil {
		return adminInternal("whiteList.data", err)
	}
	out := make([]whiteListJSON, 0, len(rows))
	for _, row := range rows {
		out = append(out, row.toJSON())
	}
	writeAdminOK(w, pageDataJSON{Count: count, Data: out})
	return nil
}

func (s *Server) handleWhiteListAdd(w http.ResponseWriter, r *http.Request, form url.Values, sess *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	curr, aerr := s.adminCurrUser(ctx, sess)
	if aerr != nil {
		return aerr
	}
	currChannel, aerr := s.currChannel(sess.UserID)
	if aerr != nil {
		return aerr
	}
	ch, err := getChannel(ctx, s.store.db, currChannel)
	if err != nil {
		return adminInternal("whiteList.add.channel", err)
	}
	if ch == nil {
		return adminErr(tipsChannelMiss, "未找到ID为%s的渠道信息", currChannel)
	}
	row := &dbWhiteList{
		ChannelID:   currChannel,
		ChannelName: ch.Name,
		OpenID:      formString(form, "openId"),
		UserID:      curr.ID,
		UserName:    curr.Name,
		Remark:      formString(form, "remark"),
	}
	if err := insertWhiteList(ctx, s.store.db, row); err != nil {
		return adminInternal("whiteList.add.insert", err)
	}
	writeAdminOK(w, row.toJSON())
	return nil
}

func (s *Server) handleWhiteListDelete(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	id := formInt64(form, "id")
	row, err := getWhiteListByID(ctx, s.store.db, id)
	if err != nil {
		return adminInternal("whiteList.delete.get", err)
	}
	if row == nil {
		return adminInternal("whiteList.delete.get", fmt.Errorf("white list %d not found", id))
	}
	if err := deleteWhiteListByID(ctx, s.store.db, row.ID); err != nil {
		return adminInternal("whiteList.delete.delete", err)
	}
	writeAdminOK(w, nil)
	return nil
}

// GET/POST /api/isWhiteList?channelId=&openId=  (plain "true"/"false")
func (s *Server) handleIsWhiteList(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseForm()
	channelID, err := strconv.ParseInt(r.FormValue("channelId"), 10, 64)
	openID := r.FormValue("openId")
	if err != nil {
		_, _ = w.Write([]byte("false"))
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	exists, err := isWhiteListExists(ctx, s.store.db, channelID, openID)
	if err != nil {
		slog.Warn("isWhiteList query failed", "err", err)
		exists = false
	}
	if exists {
		_, _ = w.Write([]byte("true"))
	} else {
		_, _ = w.Write([]byte("false"))
	}
}

// ---- ForbidListController ----

func (s *Server) handleForbidListData(w http.ResponseWriter, r *http.Request, form url.Values, sess *adminSession) *adminError {
	currChannel, aerr := s.currChannel(sess.UserID)
	if aerr != nil {
		return aerr
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	count, rows, err := queryForbidListsPage(ctx, s.store.db, currChannel, formString(form, "openId"), formInt(form, "page"), formInt(form, "limit"))
	if err != nil {
		return adminInternal("forbidList.data", err)
	}
	out := make([]forbidListJSON, 0, len(rows))
	for _, row := range rows {
		out = append(out, row.toJSON())
	}
	writeAdminOK(w, pageDataJSON{Count: count, Data: out})
	return nil
}

func (s *Server) handleForbidListAdd(w http.ResponseWriter, r *http.Request, form url.Values, sess *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	curr, aerr := s.adminCurrUser(ctx, sess)
	if aerr != nil {
		return aerr
	}
	currChannel, aerr := s.currChannel(sess.UserID)
	if aerr != nil {
		return aerr
	}
	row := &dbForbidList{
		ChannelID: currChannel,
		OpenID:    formString(form, "openId"),
		UserID:    curr.ID,
		UserName:  curr.Name,
	}
	if err := insertForbidList(ctx, s.store.db, row); err != nil {
		return adminInternal("forbidList.add.insert", err)
	}
	writeAdminOK(w, row.toJSON())
	return nil
}

func (s *Server) handleForbidListDelete(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	id := formInt64(form, "id")
	row, err := getForbidListByID(ctx, s.store.db, id)
	if err != nil {
		return adminInternal("forbidList.delete.get", err)
	}
	if row == nil {
		return adminInternal("forbidList.delete.get", fmt.Errorf("forbid list %d not found", id))
	}
	if err := deleteForbidListByID(ctx, s.store.db, row.ID); err != nil {
		return adminInternal("forbidList.delete.delete", err)
	}
	writeAdminOK(w, nil)
	return nil
}

type forbidTableJSON struct {
	OpenIDs []string `json:"openIds"`
}

func (s *Server) handleForbidListSend(w http.ResponseWriter, r *http.Request, _ url.Values, sess *adminSession) *adminError {
	currChannel, aerr := s.currChannel(sess.UserID)
	if aerr != nil {
		return aerr
	}
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()
	rows, err := listForbidListsByChannel(ctx, s.store.db, currChannel)
	if err != nil {
		return adminInternal("forbidList.send.rows", err)
	}
	table := forbidTableJSON{OpenIDs: make([]string, 0, len(rows))}
	for _, row := range rows {
		table.OpenIDs = append(table.OpenIDs, row.OpenID)
	}
	relations, err := listChannelServersByChannel(ctx, s.store.db, currChannel)
	if err != nil {
		return adminInternal("forbidList.send.relations", err)
	}
	for _, rel := range relations {
		sv, err := getServerByID(ctx, s.store.db, rel.ServerUID)
		if err != nil {
			return adminInternal("forbidList.send.server", err)
		}
		if sv == nil {
			slog.Error(fmt.Sprintf("同步封禁账号列表到游戏服%d失败：未找到服务器", rel.ServerUID))
			continue
		}
		resp := x1JsonPost(sv, "/playerApi/forbidList", table)
		if resp == nil || resp.Code != 0 {
			slog.Error(fmt.Sprintf("同步封禁账号列表到游戏服%d-%d-%s失败", sv.ID, sv.ServerID, sv.Name))
		} else {
			slog.Info(fmt.Sprintf("同步封禁账号列表到游戏服%d-%d-%s成功", sv.ID, sv.ServerID, sv.Name))
		}
	}
	writeAdminOK(w, nil)
	return nil
}

// ---- GodFingerController ----

func (s *Server) handleGodFingerData(w http.ResponseWriter, r *http.Request, form url.Values, sess *adminSession) *adminError {
	currChannel, aerr := s.currChannel(sess.UserID)
	if aerr != nil {
		return aerr
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	count, rows, err := queryGodFingersPage(ctx, s.store.db, currChannel, formString(form, "openId"), formString(form, "name"), formInt(form, "page"), formInt(form, "limit"))
	if err != nil {
		return adminInternal("godFinger.data", err)
	}
	out := make([]godFingerJSON, 0, len(rows))
	for _, row := range rows {
		out = append(out, row.toJSON())
	}
	writeAdminOK(w, pageDataJSON{Count: count, Data: out})
	return nil
}

func (s *Server) handleGodFingerSave(w http.ResponseWriter, r *http.Request, form url.Values, sess *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	curr, aerr := s.adminCurrUser(ctx, sess)
	if aerr != nil {
		return aerr
	}
	currChannel, aerr := s.currChannel(sess.UserID)
	if aerr != nil {
		return aerr
	}
	ch, err := getChannel(ctx, s.store.db, currChannel)
	if err != nil {
		return adminInternal("godFinger.save.channel", err)
	}
	if ch == nil {
		return adminErr(tipsChannelMiss, "未找到ID为%s的渠道信息", currChannel)
	}
	id := formInt64(form, "id")
	playerID := formInt64(form, "playerId")
	player, err := getBackstagePlayerByID(ctx, s.store.db, playerID)
	if err != nil {
		return adminInternal("godFinger.save.player", err)
	}
	if player == nil {
		return adminErr(tipsPlayerNotExist, "未找到玩家%s", playerID)
	}
	if player.ChannelID != currChannel {
		return adminErr(tipsPlayerNotInChannel, "该玩家不在你的授权渠道中")
	}
	money := formInt64(form, "money")
	if money <= 0 {
		return adminErr(tipsGodFingerBiggerZero, "金手指金额必须大于0")
	}
	sv, err := getServerByPlatformAndServer(ctx, s.store.db, player.PlatformID, player.ServerID)
	if err != nil {
		return adminInternal("godFinger.save.server", err)
	}
	if sv == nil {
		return adminInternal("godFinger.save.server", fmt.Errorf("game server not found platform=%d server=%d", player.PlatformID, player.ServerID))
	}
	remark := formString(form, "remark")
	var gf *dbGodFinger
	if id <= 0 {
		gf = &dbGodFinger{
			ChannelID:   ch.ID,
			ChannelName: ch.Name,
			ServerUid:   sv.ID,
			ServerID:    sv.ServerID,
			ServerName:  sv.Name,
			PlayerID:    player.ID,
			OpenID:      player.OpenID,
			Nick:        player.Nick,
			Remark:      remark,
			Money:       money,
			UserID:      curr.ID,
			UserName:    curr.Name,
		}
		if err := insertGodFinger(ctx, s.store.db, gf); err != nil {
			return adminInternal("godFinger.save.insert", err)
		}
	} else {
		gf, err = getGodFingerByID(ctx, s.store.db, id)
		if err != nil {
			return adminInternal("godFinger.save.get", err)
		}
		if gf == nil {
			return adminErr(tipsGodFingerNotExist, "未找到ID为%s的金手指", id)
		}
		if player.ID != playerID {
			return adminErr(tipsGodFingerPlayerWrong, "修改金手指玩家数据未匹配")
		}
		gf.Remark = remark
		gf.Money = money
		if err := updateGodFinger(ctx, s.store.db, gf); err != nil {
			return adminInternal("godFinger.save.update", err)
		}
	}
	writeAdminOK(w, gf.toJSON())
	return nil
}

func (s *Server) handleGodFingerDelete(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	id := formInt64(form, "id")
	gf, err := getGodFingerByID(ctx, s.store.db, id)
	if err != nil {
		return adminInternal("godFinger.delete.get", err)
	}
	if gf == nil {
		return adminErr(tipsGodFingerNotExist, "未找到ID为%s的金手指", id)
	}
	if err := deleteGodFingerByID(ctx, s.store.db, gf.ID); err != nil {
		return adminInternal("godFinger.delete.delete", err)
	}
	writeAdminOK(w, nil)
	return nil
}

// ---- GodFingerTimer ----

type godFingerDataJSON struct {
	PlayerID int64 `json:"playerId"`
	Money    int64 `json:"money"`
}

type godFingerTableJSON struct {
	Datas []godFingerDataJSON `json:"datas"`
}

// RunGodFingerScheduleOnce ports GodFingerService.runInSchedule: when now >=
// system_counter.god_finger_time, advance it to tomorrow 00:00 and send each
// player's daily money to their game server.
func (s *Server) RunGodFingerScheduleOnce(ctx context.Context) {
	sc, err := getOrCreateSystemCounter(ctx, s.store.db)
	if err != nil {
		slog.Error("godFinger: load system_counter failed", "err", err)
		return
	}
	now := time.Now()
	if now.UnixMilli() < sc.GodFingerTime {
		return
	}
	tomorrow := time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, now.Location())
	sc.GodFingerTime = tomorrow.UnixMilli()
	if err := updateSystemCounter(ctx, s.store.db, sc); err != nil {
		slog.Error("godFinger: update system_counter failed", "err", err)
		return
	}
	rows, err := listAllGodFingers(ctx, s.store.db)
	if err != nil {
		slog.Error("godFinger: list god_finger failed", "err", err)
		return
	}
	order := make([]int32, 0)
	groups := make(map[int32][]*dbGodFinger)
	for _, row := range rows {
		if _, ok := groups[row.ServerUid]; !ok {
			order = append(order, row.ServerUid)
		}
		groups[row.ServerUid] = append(groups[row.ServerUid], row)
	}
	for _, serverUid := range order {
		sv, err := getServerByID(ctx, s.store.db, serverUid)
		if err != nil {
			slog.Error("godFinger: get game server failed", "serverUid", serverUid, "err", err)
			continue
		}
		if sv == nil {
			slog.Error(fmt.Sprintf("发放服务器%d的金手指奖励失败：未找到服务器", serverUid))
			continue
		}
		table := godFingerTableJSON{Datas: make([]godFingerDataJSON, 0, len(groups[serverUid]))}
		for _, gf := range groups[serverUid] {
			table.Datas = append(table.Datas, godFingerDataJSON{PlayerID: gf.PlayerID, Money: gf.Money})
		}
		slog.Info(fmt.Sprintf("发放服务器%d-%d-%s的金手指奖励", sv.ID, sv.ServerID, sv.Name))
		x1JsonPost(sv, "/godFingerApi/sendGift", table)
	}
}

func (s *Server) godFingerTimerLoop(stop <-chan struct{}) {
	timer := time.NewTimer(5 * time.Second)
	defer timer.Stop()
	select {
	case <-stop:
		return
	case <-timer.C:
	}
	run := func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		s.RunGodFingerScheduleOnce(ctx)
	}
	run()
	ticker := time.NewTicker(time.Minute)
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
