package backstage

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

// TipsCode codes used by the gameserver admin modules (x1-backstage TipsCode).
const (
	tipsGameServerMiss        int32 = 200001
	tipsServerIDNotZero       int32 = 200002
	tipsChannelServerMiss     int32 = 200005
	tipsChannelNotChoose      int32 = 200006
	tipsServerOpened          int32 = 200007
	tipsServerOpenTimeFuture  int32 = 200008
	tipsRegionExist           int32 = 200009
	tipsChannelGameServerMiss int32 = 200010
	tipsBulletinMiss          int32 = 200011
	tipsBulletinUsing         int32 = 200012
	tipsPlatformMiss          int32 = 200013
	tipsPlatformServerRepeat  int32 = 200014
	tipsClientVersionMiss     int32 = 200015
	tipsServerRegionUnmatch   int32 = 200019
)

func adminPageCount(listLen int) int64 { return int64(listLen) }

func registerAdminGameserver(s *Server) {
	// GamePlatformController
	s.registerAdminRoute("/gamePlatform/data.auth", "GamePlatformController", s.handleGamePlatformData)
	s.registerAdminRoute("/gamePlatform/save.authw", "GamePlatformController", s.handleGamePlatformSave)
	s.registerAdminRoute("/gamePlatform/options.do", "GamePlatformController", s.handleGamePlatformOptions)

	// GameChannelController
	s.registerAdminRoute("/gameChannel/data.auth", "GameChannelController", s.handleGameChannelData)
	s.registerAdminRoute("/gameChannel/save.authw", "GameChannelController", s.handleGameChannelSave)
	s.registerAdminRoute("/gameChannel/delete.authw", "GameChannelController", s.handleGameChannelDelete)
	s.registerAdminRoute("/gameChannel/options.do", "GameChannelController", s.handleGameChannelOptions)
	s.registerAdminRoute("/gameChannel/change.do", "GameChannelController", s.handleGameChannelChange)

	// GameRegionController
	s.registerAdminRoute("/gameRegion/data.auth", "GameRegionController", s.handleGameRegionData)
	s.registerAdminRoute("/gameRegion/save.authw", "GameRegionController", s.handleGameRegionSave)
	s.registerAdminRoute("/gameRegion/delete.authw", "GameRegionController", s.handleGameRegionDelete)
	s.registerAdminRoute("/gameRegion/options.do", "GameRegionController", s.handleGameRegionOptions)

	// GameChannelServerController
	s.registerAdminRoute("/gameChannelServer/data.auth", "GameChannelServerController", s.handleChannelServerData)
	s.registerAdminRoute("/gameChannelServer/saveToRegion.authw", "GameChannelServerController", s.handleChannelServerSaveToRegion)
	s.registerAdminRoute("/gameChannelServer/save.authw", "GameChannelServerController", s.handleChannelServerSave)
	s.registerAdminRoute("/gameChannelServer/currRelation.auth", "GameChannelServerController", s.handleChannelServerCurrRelation)

	// GameServerController
	s.registerAdminRoute("/gameServer/data.auth", "GameServerController", s.handleGameServerData)
	s.registerAdminRoute("/gameServer/save.authw", "GameServerController", s.handleGameServerSave)
	s.registerAdminRoute("/gameServer/options.do", "GameServerController", s.handleGameServerOptions)
	s.registerAdminRoute("/gameServer/optionsInCurrChannel.do", "GameServerController", s.handleGameServerOptionsInCurrChannel)

	// ServerOpenController
	s.registerAdminRoute("/serverOpen/data.auth", "ServerOpenController", s.handleServerOpenData)
	s.registerAdminRoute("/serverOpen/editOpenTime.authw", "ServerOpenController", s.handleServerOpenEditOpenTime)
	s.registerAdminRoute("/serverOpen/openNow.authw", "ServerOpenController", s.handleServerOpenOpenNow)

	// GameServerMaintainController
	s.registerAdminRoute("/gameServerMaintain/data.auth", "GameServerMaintainController", s.handleServerMaintainData)
	s.registerAdminRoute("/gameServerMaintain/maintain.authw", "GameServerMaintainController", s.handleServerMaintainMaintain)
	s.registerAdminRoute("/gameServerMaintain/resendMaintain.authw", "GameServerMaintainController", s.handleServerMaintainResendMaintain)
	s.registerAdminRoute("/gameServerMaintain/endMaintain.authw", "GameServerMaintainController", s.handleServerMaintainEndMaintain)
	s.registerAdminRoute("/gameServerMaintain/resendEndMaintain.authw", "GameServerMaintainController", s.handleServerMaintainResendEndMaintain)

	// BulletinController
	s.registerAdminRoute("/bulletin/data.auth", "BulletinController", s.handleBulletinData)
	s.registerAdminRoute("/bulletin/save.authw", "BulletinController", s.handleBulletinSave)
	s.registerAdminRoute("/bulletin/delete.authw", "BulletinController", s.handleBulletinDelete)
	s.registerAdminRoute("/bulletin/options.do", "BulletinController", s.handleBulletinOptions)

	// ClientVersionController
	s.registerAdminRoute("/clientVersion/data.auth", "ClientVersionController", s.handleClientVersionData)
	s.registerAdminRoute("/clientVersion/save.authw", "ClientVersionController", s.handleClientVersionSave)
	s.registerAdminRoute("/clientVersion/delete.authw", "ClientVersionController", s.handleClientVersionDelete)

	// UserChannelController
	s.registerAdminRoute("/userChannel/data.auth", "UserChannelController", s.handleUserChannelData)
	s.registerAdminRoute("/userChannel/save.authw", "UserChannelController", s.handleUserChannelSave)
	s.registerAdminRoute("/userChannel/options.auth", "UserChannelController", s.handleUserChannelOptions)
}

// ---- current channel (GameChannelService.userChannelMap) ----

func (s *Server) setCurrChannel(userID, channelID int64) {
	s.adminMu.Lock()
	defer s.adminMu.Unlock()
	if s.adminCurrChannels == nil {
		s.adminCurrChannels = make(map[int64]int64)
	}
	s.adminCurrChannels[userID] = channelID
}

func (s *Server) getCurrChannel(userID int64) (int64, bool) {
	s.adminMu.RLock()
	defer s.adminMu.RUnlock()
	id, ok := s.adminCurrChannels[userID]
	return id, ok
}

// initCurrChannel ports GameChannelService.listen(UserLoginEvent).
func (s *Server) initCurrChannel(ctx context.Context, u *dbUser) error {
	if u.SuperUser {
		channels, err := listChannels(ctx, s.store.db)
		if err != nil {
			return err
		}
		if len(channels) > 0 {
			sort.SliceStable(channels, func(i, j int) bool { return channels[i].ID < channels[j].ID })
			s.setCurrChannel(u.ID, channels[0].ID)
		}
		return nil
	}
	channels, err := listUserChannels(ctx, s.store.db, u.ID)
	if err != nil {
		return err
	}
	if len(channels) > 0 {
		sort.SliceStable(channels, func(i, j int) bool { return channels[i].ChannelID < channels[j].ChannelID })
		s.setCurrChannel(u.ID, channels[0].ChannelID)
	}
	return nil
}

// currChannel ports GameChannelService.currChannel().
func (s *Server) currChannel(userID int64) (int64, *adminError) {
	id, ok := s.getCurrChannel(userID)
	if !ok {
		return 0, adminErr(tipsChannelNotChoose, "还没有选择渠道")
	}
	return id, nil
}

func (s *Server) adminCurrUser(ctx context.Context, sess *adminSession) (*dbUser, *adminError) {
	u, err := s.store.getUserByID(ctx, sess.UserID)
	if err != nil {
		return nil, adminInternal("admin.currUser", err)
	}
	if u == nil {
		return nil, adminErr(WebUserNotFound, "未找到该用户")
	}
	return u, nil
}

// ---- VO JSON types ----

type dropDownOption struct {
	Value int64  `json:"value"`
	Text  string `json:"text"`
}

type dropDownOptions struct {
	Options []dropDownOption `json:"options"`
}

func newDropDownOptions() *dropDownOptions {
	return &dropDownOptions{Options: make([]dropDownOption, 0)}
}

func sortDropDownOptions(o *dropDownOptions) {
	sort.SliceStable(o.Options, func(i, j int) bool { return o.Options[i].Value < o.Options[j].Value })
}

type serverSelectedData struct {
	ID     int64  `json:"id"`
	Text   string `json:"text"`
	Select bool   `json:"select"`
}

type serverSelected struct {
	Datas []serverSelectedData `json:"datas"`
}

type channelGrantingJSON struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Has  bool   `json:"has"`
}

type userVoJSON struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Phone       string `json:"phone"`
	MailAddress string `json:"mailAddress"`
}

type gameServerMaintainJSON struct {
	ServerID         int32  `json:"serverId"`
	Name             string `json:"name"`
	Maintain         bool   `json:"maintain"`
	MaintainResponse bool   `json:"maintainResponse"`
}

type gameServerDetailJSON struct {
	ID             int32   `json:"id"`
	PlatformID     int64   `json:"platformId"`
	PlatformName   string  `json:"platformName"`
	ServerID       int32   `json:"serverId"`
	Name           string  `json:"name"`
	SocketType     string  `json:"socketType"`
	ExternalIP     string  `json:"externalIp"`
	InternalIP     string  `json:"internalIp"`
	TCPPort        int32   `json:"tcpPort"`
	HTTPPort       int32   `json:"httpPort"`
	DBIP           string  `json:"dbIp"`
	DBPort         string  `json:"dbPort"`
	DBUser         string  `json:"dbUser"`
	DBPwd          string  `json:"dbPwd"`
	DBGameName     string  `json:"dbGameName"`
	DBLogName      string  `json:"dbLogName"`
	Hide           bool    `json:"hide"`
	Status         int32   `json:"status"`
	Recommend      bool    `json:"recommend"`
	OpenTime       *int64  `json:"openTime"`
	RealOpenTime   *int64  `json:"realOpenTime"`
	SendOpenStatus int32   `json:"sendOpenStatus"`
	Opening        bool    `json:"opening"`
	ServerType     int32   `json:"serverType"`
	Running        bool    `json:"running"`
	HeartTime      *int64  `json:"heartTime"`
	RegisterNum    int32   `json:"registerNum"`
	CreateNum      int32   `json:"createNum"`
	OnlineNum      int32   `json:"onlineNum"`
	BattleNum      int32   `json:"battleNum"`
	CurrBattleNum  int32   `json:"currBattleNum"`
	MaxMemory      *string `json:"maxMemory"`
	FreeMemory     *string `json:"freeMemory"`
	TotalMemory    *string `json:"totalMemory"`
	LeftMemory     *string `json:"leftMemory"`
	UsedMemory     *string `json:"usedMemory"`
}

func strPtr(s string) *string { return &s }

func serverDetailVo(sv *dbServer, rt *dbServerRuntime) *gameServerDetailJSON {
	vo := &gameServerDetailJSON{
		ID:             sv.ID,
		PlatformID:     sv.PlatformID,
		PlatformName:   sv.PlatformName,
		ServerID:       sv.ServerID,
		Name:           sv.Name,
		SocketType:     sv.SocketType,
		ExternalIP:     sv.ExternalIP,
		InternalIP:     sv.InternalIP,
		TCPPort:        sv.TCPPort,
		HTTPPort:       sv.HTTPPort,
		DBGameName:     sv.DBGameName,
		DBLogName:      sv.DBLogName,
		Hide:           sv.Hide,
		Status:         sv.Status,
		Recommend:      sv.Recommend,
		OpenTime:       msPtr(sv.OpenTime),
		RealOpenTime:   msPtr(sv.RealOpenTime),
		SendOpenStatus: sv.SendOpenStatus,
		Opening:        time.Now().After(sv.RealOpenTime),
		ServerType:     sv.ServerType,
	}
	if rt != nil {
		vo.Running = rt.Running
		vo.HeartTime = msPtr(rt.HeartTime)
		vo.RegisterNum = rt.RegisterNum
		vo.CreateNum = rt.CreateNum
		vo.OnlineNum = rt.OnlineNum
		vo.BattleNum = rt.BattleNum
		vo.CurrBattleNum = rt.CurrBattleNum
		vo.MaxMemory = strPtr(rt.MaxMemory)
		vo.FreeMemory = strPtr(rt.FreeMemory)
		vo.TotalMemory = strPtr(rt.TotalMemory)
		vo.LeftMemory = strPtr(rt.LeftMemory)
		vo.UsedMemory = strPtr(rt.UsedMemory)
	}
	return vo
}

// ---- GamePlatformController ----

func (s *Server) handleGamePlatformData(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	list, err := listPlatforms(ctx, s.store.db)
	if err != nil {
		return adminInternal("gamePlatform.data", err)
	}
	sort.SliceStable(list, func(i, j int) bool { return list[i].ID < list[j].ID })
	page := pageNQuery(list, formInt(form, "page"), formInt(form, "limit"))
	out := make([]platformJSON, 0, len(page))
	for _, p := range page {
		out = append(out, p.toJSON())
	}
	writeAdminOK(w, pageDataJSON{Count: adminPageCount(len(list)), Data: out})
	return nil
}

func (s *Server) handleGamePlatformSave(w http.ResponseWriter, r *http.Request, form url.Values, sess *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	id := formInt64(form, "id")
	var p *dbPlatform
	var err error
	if id <= 0 {
		curr, aerr := s.adminCurrUser(ctx, sess)
		if aerr != nil {
			return aerr
		}
		p = &dbPlatform{Name: formString(form, "name"), UserID: curr.ID, UserName: curr.Name}
		if err = insertPlatform(ctx, s.store.db, p); err != nil {
			return adminInternal("gamePlatform.save.insert", err)
		}
	} else {
		p, err = getPlatform(ctx, s.store.db, id)
		if err != nil {
			return adminInternal("gamePlatform.save.get", err)
		}
		if p == nil {
			return adminErr(tipsPlatformMiss, "未找到ID为%s的平台信息", id)
		}
		oldName := p.Name
		newName := formString(form, "name")
		p.Name = newName
		if err = updatePlatform(ctx, s.store.db, p); err != nil {
			return adminInternal("gamePlatform.save.update", err)
		}
		if oldName != newName {
			if err = updateChannelPlatformName(ctx, s.store.db, p.ID, p.Name); err != nil {
				return adminInternal("gamePlatform.save.channels", err)
			}
			if err = updateServerPlatformName(ctx, s.store.db, p.ID, p.Name); err != nil {
				return adminInternal("gamePlatform.save.servers", err)
			}
		}
	}
	writeAdminOK(w, p.toJSON())
	return nil
}

func updateServerPlatformName(ctx context.Context, db *sql.DB, platformID int64, name string) error {
	_, err := db.ExecContext(ctx, "UPDATE game_server SET platform_name=?, update_time=? WHERE platform_id=?", name, time.Now().Truncate(time.Second), platformID)
	return err
}

func (s *Server) handleGamePlatformOptions(w http.ResponseWriter, r *http.Request, _ url.Values, _ *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	list, err := listPlatforms(ctx, s.store.db)
	if err != nil {
		return adminInternal("gamePlatform.options", err)
	}
	opts := newDropDownOptions()
	for _, p := range list {
		opts.Options = append(opts.Options, dropDownOption{Value: p.ID, Text: p.Name + "[" + strconv.FormatInt(p.ID, 10) + "]"})
	}
	sortDropDownOptions(opts)
	writeAdminOK(w, opts)
	return nil
}

// ---- GameChannelController ----

func (s *Server) handleGameChannelData(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	list, err := listChannels(ctx, s.store.db)
	if err != nil {
		return adminInternal("gameChannel.data", err)
	}
	sort.SliceStable(list, func(i, j int) bool { return list[i].ID < list[j].ID })
	page := pageNQuery(list, formInt(form, "page"), formInt(form, "limit"))
	out := make([]channelJSON, 0, len(page))
	for _, c := range page {
		out = append(out, c.toJSON())
	}
	writeAdminOK(w, pageDataJSON{Count: adminPageCount(len(list)), Data: out})
	return nil
}

func (s *Server) handleGameChannelSave(w http.ResponseWriter, r *http.Request, form url.Values, sess *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	var bulletin *dbBulletin
	bulletinID := formInt64(form, "bulletinId")
	if bulletinID > 0 {
		b, err := getBulletin(ctx, s.store.db, bulletinID)
		if err != nil {
			return adminInternal("gameChannel.save.bulletin", err)
		}
		bulletin = b
	}
	bid := int64(0)
	if bulletin != nil {
		bid = bulletin.ID
	}
	id := formInt64(form, "id")
	var ch *dbChannel
	var err error
	if id <= 0 {
		platformID := formInt64(form, "platformId")
		platform, err := getPlatform(ctx, s.store.db, platformID)
		if err != nil {
			return adminInternal("gameChannel.save.platform", err)
		}
		if platform == nil {
			return adminErr(tipsPlatformMiss, "未找到ID为%s的平台信息", platformID)
		}
		curr, aerr := s.adminCurrUser(ctx, sess)
		if aerr != nil {
			return aerr
		}
		ch = &dbChannel{
			Name:            formString(form, "name"),
			UserID:          curr.ID,
			UserName:        curr.Name,
			BulletinID:      bid,
			PlatformID:      platform.ID,
			PlatformName:    platform.Name,
			ProgramVersion:  formString(form, "programVersion"),
			ResourceVersion: formString(form, "resourceVersion"),
		}
		if err = insertChannel(ctx, s.store.db, ch); err != nil {
			return adminInternal("gameChannel.save.insert", err)
		}
	} else {
		ch, err = getChannel(ctx, s.store.db, id)
		if err != nil {
			return adminInternal("gameChannel.save.get", err)
		}
		if ch == nil {
			return adminErr(tipsChannelMiss, "未找到ID为%s的渠道信息", id)
		}
		oldName := ch.Name
		newName := formString(form, "name")
		ch.Name = newName
		ch.BulletinID = bid
		ch.ProgramVersion = formString(form, "programVersion")
		ch.ResourceVersion = formString(form, "resourceVersion")
		if err = updateChannel(ctx, s.store.db, ch); err != nil {
			return adminInternal("gameChannel.save.update", err)
		}
		if oldName != newName {
			if err = updateChannelServerChannelName(ctx, s.store.db, ch.ID, ch.Name); err != nil {
				return adminInternal("gameChannel.save.channelServers", err)
			}
			if err = updateRegionChannelName(ctx, s.store.db, ch.ID, ch.Name); err != nil {
				return adminInternal("gameChannel.save.regions", err)
			}
		}
	}
	writeAdminOK(w, ch.toJSON())
	return nil
}

func (s *Server) handleGameChannelDelete(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	channelID := formInt64(form, "channelId")
	ch, err := getChannel(ctx, s.store.db, channelID)
	if err != nil {
		return adminInternal("gameChannel.delete.get", err)
	}
	if ch == nil {
		return adminErr(tipsChannelMiss, "未找到ID为%s的渠道信息", channelID)
	}
	if err = deleteChannel(ctx, s.store.db, ch.ID); err != nil {
		return adminInternal("gameChannel.delete.delete", err)
	}
	if err = deleteChannelServersByChannel(ctx, s.store.db, ch.ID); err != nil {
		return adminInternal("gameChannel.delete.relations", err)
	}
	writeAdminOK(w, nil)
	return nil
}

func (s *Server) handleGameChannelOptions(w http.ResponseWriter, r *http.Request, _ url.Values, sess *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	u, aerr := s.adminCurrUser(ctx, sess)
	if aerr != nil {
		return aerr
	}
	opts := newDropDownOptions()
	if u.SuperUser {
		list, err := listChannels(ctx, s.store.db)
		if err != nil {
			return adminInternal("gameChannel.options", err)
		}
		for _, ch := range list {
			opts.Options = append(opts.Options, dropDownOption{Value: ch.ID, Text: ch.Name})
		}
	} else {
		list, err := listUserChannels(ctx, s.store.db, u.ID)
		if err != nil {
			return adminInternal("gameChannel.options.user", err)
		}
		for _, ch := range list {
			opts.Options = append(opts.Options, dropDownOption{Value: ch.ChannelID, Text: ch.ChannelName})
		}
	}
	sortDropDownOptions(opts)
	writeAdminOK(w, opts)
	return nil
}

func (s *Server) handleGameChannelChange(w http.ResponseWriter, r *http.Request, form url.Values, sess *adminSession) *adminError {
	channelID := formInt64(form, "channelId")
	if channelID <= 0 {
		writeAdminOK(w, nil)
		return nil
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	u, aerr := s.adminCurrUser(ctx, sess)
	if aerr != nil {
		return aerr
	}
	if u.SuperUser {
		ch, err := getChannel(ctx, s.store.db, channelID)
		if err != nil {
			return adminInternal("gameChannel.change.get", err)
		}
		if ch == nil {
			return adminErr(tipsChannelMiss, "未找到ID为%s的渠道信息", channelID)
		}
		s.setCurrChannel(sess.UserID, channelID)
		slog.Info(fmt.Sprintf("用户%d-%s切换渠道为%d-%s", sess.UserID, sess.Name, ch.ID, ch.Name))
	} else {
		channels, err := listUserChannels(ctx, s.store.db, u.ID)
		if err != nil {
			return adminInternal("gameChannel.change.userChannels", err)
		}
		for _, uc := range channels {
			if uc.ChannelID == channelID {
				s.setCurrChannel(sess.UserID, channelID)
				slog.Info(fmt.Sprintf("用户%d-%s切换渠道为%d-%s", sess.UserID, sess.Name, uc.ChannelID, uc.ChannelName))
				break
			}
		}
	}
	writeAdminOK(w, nil)
	return nil
}

// ---- GameRegionController ----

func (s *Server) handleGameRegionData(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	page, limit := formInt(form, "page"), formInt(form, "limit")
	channelID := formInt64(form, "channelId")
	if channelID > 0 {
		list, err := listRegionsByChannel(ctx, s.store.db, channelID)
		if err != nil {
			return adminInternal("gameRegion.data.list", err)
		}
		sort.SliceStable(list, func(i, j int) bool { return list[i].RegionID < list[j].RegionID })
		paged := pageNQuery(list, page, limit)
		out := make([]regionJSON, 0, len(paged))
		for _, rg := range paged {
			out = append(out, rg.toJSON())
		}
		writeAdminOK(w, pageDataJSON{Count: adminPageCount(len(list)), Data: out})
		return nil
	}
	count, rows, err := queryRegionsPage(ctx, s.store.db, page, limit)
	if err != nil {
		return adminInternal("gameRegion.data.page", err)
	}
	out := make([]regionJSON, 0, len(rows))
	for _, rg := range rows {
		out = append(out, rg.toJSON())
	}
	writeAdminOK(w, pageDataJSON{Count: count, Data: out})
	return nil
}

func (s *Server) handleGameRegionSave(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	channelID := formInt64(form, "channelId")
	ch, err := getChannel(ctx, s.store.db, channelID)
	if err != nil {
		return adminInternal("gameRegion.save.channel", err)
	}
	if ch == nil {
		return adminErr(tipsChannelMiss, "未找到ID为%s的渠道信息", channelID)
	}
	regionID := int32(formInt(form, "regionId"))
	rg, err := getRegionByChannelRegion(ctx, s.store.db, channelID, regionID)
	if err != nil {
		return adminInternal("gameRegion.save.get", err)
	}
	id := formInt64(form, "id")
	if id <= 0 {
		if rg != nil {
			return adminErr(tipsRegionExist, "渠道%s下的大区%s信息已经存在，不能重复添加", channelID, regionID)
		}
	} else {
		if rg == nil || rg.ID != id {
			return adminErr(tipsErrorParam, "参数错误")
		}
	}
	if rg == nil {
		rg = &dbRegion{
			RegionID:    regionID,
			Name:        formString(form, "name"),
			ChannelID:   ch.ID,
			ChannelName: ch.Name,
			ServerType:  int32(formInt(form, "serverType")),
		}
		if err = insertRegion(ctx, s.store.db, rg); err != nil {
			return adminInternal("gameRegion.save.insert", err)
		}
	} else {
		rg.Name = formString(form, "name")
		rg.ServerType = int32(formInt(form, "serverType"))
		if err = updateRegion(ctx, s.store.db, rg); err != nil {
			return adminInternal("gameRegion.save.update", err)
		}
	}
	writeAdminOK(w, rg.toJSON())
	return nil
}

func (s *Server) handleGameRegionDelete(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	channelID := formInt64(form, "channelId")
	regionID := int32(formInt(form, "regionId"))
	rg, err := getRegionByChannelRegion(ctx, s.store.db, channelID, regionID)
	if err != nil {
		return adminInternal("gameRegion.delete.get", err)
	}
	if rg == nil {
		return adminErr(tipsRegionMiss, "未找到渠道%s下的大区%s信息", channelID, regionID)
	}
	if err = deleteRegion(ctx, s.store.db, rg.ID); err != nil {
		return adminInternal("gameRegion.delete.delete", err)
	}
	// Java iterates the channel's relation list and clears matching regionId.
	relations, err := listChannelServersByChannel(ctx, s.store.db, rg.ChannelID)
	if err != nil {
		return adminInternal("gameRegion.delete.relations", err)
	}
	for _, rel := range relations {
		if rel.RegionID == rg.RegionID {
			rel.RegionID = 0
			rel.RegionName = ""
			if err := updateChannelServer(ctx, s.store.db, rel); err != nil {
				return adminInternal("gameRegion.delete.updateRelation", err)
			}
		}
	}
	writeAdminOK(w, nil)
	return nil
}

func serverTypeDesc(t int32) string {
	switch t {
	case serverTypeReview:
		return "审核"
	case serverTypeNormal:
		return "正式"
	default:
		return "测试"
	}
}

func (s *Server) handleGameRegionOptions(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	channelID := formInt64(form, "channelId")
	list, err := listRegionsByChannel(ctx, s.store.db, channelID)
	if err != nil {
		return adminInternal("gameRegion.options", err)
	}
	sort.SliceStable(list, func(i, j int) bool { return list[i].RegionID < list[j].RegionID })
	opts := newDropDownOptions()
	for _, rg := range list {
		opts.Options = append(opts.Options, dropDownOption{
			Value: int64(rg.RegionID),
			Text:  rg.Name + "（" + serverTypeDesc(rg.ServerType) + "）",
		})
	}
	writeAdminOK(w, opts)
	return nil
}

// ---- GameChannelServerController ----

func (s *Server) handleChannelServerData(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	page, limit := formInt(form, "page"), formInt(form, "limit")
	channelID := formInt64(form, "channelId")
	if channelID > 0 {
		list, err := listChannelServersByChannel(ctx, s.store.db, channelID)
		if err != nil {
			return adminInternal("gameChannelServer.data.list", err)
		}
		sort.SliceStable(list, func(i, j int) bool { return list[i].ServerID > list[j].ServerID })
		paged := pageNQuery(list, page, limit)
		out := make([]channelServerJSON, 0, len(paged))
		for _, rel := range paged {
			out = append(out, rel.toJSON())
		}
		writeAdminOK(w, pageDataJSON{Count: adminPageCount(len(list)), Data: out})
		return nil
	}
	count, rows, err := queryChannelServersPage(ctx, s.store.db, page, limit)
	if err != nil {
		return adminInternal("gameChannelServer.data.page", err)
	}
	out := make([]channelServerJSON, 0, len(rows))
	for _, rel := range rows {
		out = append(out, rel.toJSON())
	}
	writeAdminOK(w, pageDataJSON{Count: count, Data: out})
	return nil
}

func (s *Server) handleChannelServerSaveToRegion(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	channelID := formInt64(form, "channelId")
	ch, err := getChannel(ctx, s.store.db, channelID)
	if err != nil {
		return adminInternal("channelServer.saveToRegion.channel", err)
	}
	if ch == nil {
		return adminErr(tipsChannelMiss, "未找到ID为%s的渠道信息", channelID)
	}
	regionID := int32(formInt(form, "regionId"))
	rg, err := getRegionByChannelRegion(ctx, s.store.db, channelID, regionID)
	if err != nil {
		return adminInternal("channelServer.saveToRegion.region", err)
	}
	if rg == nil {
		return adminErr(tipsRegionMiss, "未找到渠道%s下的大区%s信息", channelID, regionID)
	}
	serverUID := int32(formInt(form, "serverUid"))
	sv, err := getServerByID(ctx, s.store.db, serverUID)
	if err != nil {
		return adminInternal("channelServer.saveToRegion.server", err)
	}
	if sv == nil {
		return adminErr(tipsGameServerMiss, "未找到UID为%s的服务器信息", serverUID)
	}
	rel, err := getChannelServer(ctx, s.store.db, channelID, sv.ServerID)
	if err != nil {
		return adminInternal("channelServer.saveToRegion.relation", err)
	}
	if rel == nil {
		return adminErr(tipsChannelServerMiss, "渠道%s服务器%s关系未找到", channelID, sv.ServerID)
	}
	if sv.ServerType != rg.ServerType {
		return adminErr(tipsServerRegionUnmatch, "服务器与大区的类型不一致")
	}
	rel.RegionID = rg.RegionID
	rel.RegionName = rg.Name
	if err = updateChannelServer(ctx, s.store.db, rel); err != nil {
		return adminInternal("channelServer.saveToRegion.update", err)
	}
	writeAdminOK(w, rel.toJSON())
	return nil
}

func parseFormInt32List(form url.Values, key string) []int32 {
	raw := formList(form, key)
	out := make([]int32, 0, len(raw))
	for _, s := range raw {
		n, err := strconv.ParseInt(strings.TrimSpace(s), 10, 32)
		if err == nil {
			out = append(out, int32(n))
		}
	}
	return out
}

func parseFormInt64List(form url.Values, key string) []int64 {
	raw := formList(form, key)
	out := make([]int64, 0, len(raw))
	for _, s := range raw {
		n, err := strconv.ParseInt(strings.TrimSpace(s), 10, 64)
		if err == nil {
			out = append(out, n)
		}
	}
	return out
}

func (s *Server) handleChannelServerSave(w http.ResponseWriter, r *http.Request, form url.Values, sess *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	curr, aerr := s.adminCurrUser(ctx, sess)
	if aerr != nil {
		return aerr
	}
	channelID := formInt64(form, "channelId")
	ch, err := getChannel(ctx, s.store.db, channelID)
	if err != nil {
		return adminInternal("channelServer.save.channel", err)
	}
	if ch == nil {
		return adminErr(tipsChannelMiss, "未找到ID为%s的渠道信息", channelID)
	}
	relations, err := listChannelServersByChannel(ctx, s.store.db, ch.ID)
	if err != nil {
		return adminInternal("channelServer.save.relations", err)
	}
	relationMap := make(map[int32]*dbChannelServer, len(relations))
	for _, rel := range relations {
		relationMap[rel.ServerUID] = rel
	}
	serverUids := parseFormInt32List(form, "serverUids")
	uidSet := make(map[int32]bool, len(serverUids))
	for _, uid := range serverUids {
		uidSet[uid] = true
	}
	for uid := range uidSet {
		sv, err := getServerByID(ctx, s.store.db, uid)
		if err != nil {
			return adminInternal("channelServer.save.server", err)
		}
		if sv == nil {
			return adminErr(tipsGameServerMiss, "未找到UID为%s的服务器信息", uid)
		}
		if _, ok := relationMap[sv.ID]; ok {
			continue
		}
		rel := &dbChannelServer{
			ChannelID:   ch.ID,
			ChannelName: ch.Name,
			ServerUID:   sv.ID,
			ServerID:    sv.ServerID,
			ServerName:  sv.Name,
			UserID:      curr.ID,
			UserName:    curr.Name,
			Recommend:   sv.Recommend,
		}
		if err = insertChannelServer(ctx, s.store.db, rel); err != nil {
			return adminInternal("channelServer.save.insert", err)
		}
	}
	for _, rel := range relations {
		if uidSet[rel.ServerUID] {
			continue
		}
		if err = deleteChannelServerByID(ctx, s.store.db, rel.ID); err != nil {
			return adminInternal("channelServer.save.delete", err)
		}
	}
	writeAdminOK(w, nil)
	return nil
}

func (s *Server) handleChannelServerCurrRelation(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	channelID := formInt64(form, "channelId")
	ch, err := getChannel(ctx, s.store.db, channelID)
	if err != nil {
		return adminInternal("channelServer.currRelation.channel", err)
	}
	if ch == nil {
		return adminErr(tipsChannelMiss, "未找到ID为%s的渠道信息", channelID)
	}
	relations, err := listChannelServersByChannel(ctx, s.store.db, ch.ID)
	if err != nil {
		return adminInternal("channelServer.currRelation.relations", err)
	}
	relMap := make(map[int32]*dbChannelServer, len(relations))
	for _, rel := range relations {
		relMap[rel.ServerUID] = rel
	}
	servers, err := listServers(ctx, s.store.db)
	if err != nil {
		return adminInternal("channelServer.currRelation.servers", err)
	}
	sort.SliceStable(servers, func(i, j int) bool { return servers[i].ID < servers[j].ID })
	sel := &serverSelected{Datas: make([]serverSelectedData, 0)}
	for _, sv := range servers {
		if sv.PlatformID != ch.PlatformID {
			continue
		}
		_, has := relMap[sv.ID]
		sel.Datas = append(sel.Datas, serverSelectedData{
			ID:     int64(sv.ID),
			Text:   strconv.FormatInt(int64(sv.ServerID), 10) + "-" + sv.Name + "(" + strconv.FormatInt(int64(sv.ID), 10) + ")",
			Select: has,
		})
	}
	writeAdminOK(w, sel)
	return nil
}

// ---- GameServerController ----

func (s *Server) handleGameServerData(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	servers, err := listServers(ctx, s.store.db)
	if err != nil {
		return adminInternal("gameServer.data.servers", err)
	}
	runtimes, err := listRuntimes(ctx, s.store.db)
	if err != nil {
		return adminInternal("gameServer.data.runtimes", err)
	}
	rtMap := make(map[int32]*dbServerRuntime, len(runtimes))
	for _, rt := range runtimes {
		rtMap[rt.ServerUID] = rt
	}
	platformID := formInt64(form, "platformId")
	serverID := int32(formInt(form, "serverId"))
	list := make([]*gameServerDetailJSON, 0, len(servers))
	for _, sv := range servers {
		if platformID != 0 && sv.PlatformID != platformID {
			continue
		}
		if serverID != 0 && sv.ServerID != serverID {
			continue
		}
		list = append(list, serverDetailVo(sv, rtMap[sv.ID]))
	}
	sort.SliceStable(list, func(i, j int) bool {
		if list[i].PlatformID != list[j].PlatformID {
			return list[i].PlatformID < list[j].PlatformID
		}
		return list[i].ServerID > list[j].ServerID
	})
	paged := pageNQuery(list, formInt(form, "page"), formInt(form, "limit"))
	writeAdminOK(w, pageDataJSON{Count: adminPageCount(len(list)), Data: paged})
	return nil
}

func (s *Server) handleGameServerSave(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	platformID := formInt64(form, "platformId")
	platform, err := getPlatform(ctx, s.store.db, platformID)
	if err != nil {
		return adminInternal("gameServer.save.platform", err)
	}
	if platform == nil {
		return adminErr(tipsPlatformMiss, "未找到ID为%s的平台信息", platformID)
	}
	servers, err := listServers(ctx, s.store.db)
	if err != nil {
		return adminInternal("gameServer.save.servers", err)
	}
	serverMap := make(map[int32]*dbServer)
	for _, sv := range servers {
		if sv.PlatformID == platform.ID {
			serverMap[sv.ServerID] = sv
		}
	}
	id := formInt64(form, "id")
	serverID := int32(formInt(form, "serverId"))
	if id <= 0 {
		if serverMap[serverID] != nil {
			return adminErr(tipsPlatformServerRepeat, "该平台下已经有ID为%s的服务器", serverID)
		}
	}
	sv := serverMap[serverID]
	insert := false
	if sv == nil {
		now := time.Now()
		loc := now.Location()
		sv = &dbServer{
			PlatformID:   platform.ID,
			PlatformName: platform.Name,
			OpenTime:     time.Date(2099, 12, 31, 23, 59, 0, 0, loc),
			RealOpenTime: time.Date(2099, 12, 31, 23, 59, 0, 0, loc),
			ServerID:     serverID,
		}
		insert = true
	}
	sv.Name = formString(form, "name")
	sv.SocketType = formString(form, "socketType")
	sv.ExternalIP = formString(form, "externalIp")
	sv.InternalIP = formString(form, "internalIp")
	sv.TCPPort = int32(formInt(form, "tcpPort"))
	sv.HTTPPort = int32(formInt(form, "httpPort"))
	sv.DBGameName = formString(form, "dbGameName")
	sv.DBLogName = formString(form, "dbLogName")
	sv.Status = int32(formInt(form, "status"))
	sv.Recommend = formBool(form, "recommend")
	sv.ServerType = int32(formInt(form, "serverType"))
	sv.Hide = formBool(form, "hide")
	if insert {
		if err = insertServer(ctx, s.store.db, sv); err != nil {
			return adminInternal("gameServer.save.insert", err)
		}
	} else {
		if err = updateServer(ctx, s.store.db, sv); err != nil {
			return adminInternal("gameServer.save.update", err)
		}
	}
	relations, err := listChannelServersByServerUID(ctx, s.store.db, sv.ID)
	if err != nil {
		return adminInternal("gameServer.save.relations", err)
	}
	for _, rel := range relations {
		rel.Recommend = sv.Recommend
		if err := updateChannelServer(ctx, s.store.db, rel); err != nil {
			return adminInternal("gameServer.save.updateRelation", err)
		}
	}
	rt, err := getRuntime(ctx, s.store.db, sv.ID)
	if err != nil {
		return adminInternal("gameServer.save.runtime", err)
	}
	writeAdminOK(w, serverDetailVo(sv, rt))
	return nil
}

func (s *Server) handleGameServerOptions(w http.ResponseWriter, r *http.Request, _ url.Values, _ *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	list, err := listServers(ctx, s.store.db)
	if err != nil {
		return adminInternal("gameServer.options", err)
	}
	opts := newDropDownOptions()
	for _, sv := range list {
		opts.Options = append(opts.Options, dropDownOption{
			Value: int64(sv.ID),
			Text:  sv.Name + "-" + strconv.FormatInt(int64(sv.ServerID), 10) + "(" + strconv.FormatInt(int64(sv.ID), 10) + ")",
		})
	}
	writeAdminOK(w, opts)
	return nil
}

func (s *Server) handleGameServerOptionsInCurrChannel(w http.ResponseWriter, r *http.Request, _ url.Values, sess *adminSession) *adminError {
	currID, aerr := s.currChannel(sess.UserID)
	if aerr != nil {
		return aerr
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	ch, err := getChannel(ctx, s.store.db, currID)
	if err != nil {
		return adminInternal("gameServer.optionsInCurrChannel.channel", err)
	}
	opts := newDropDownOptions()
	if ch == nil {
		writeAdminOK(w, opts)
		return nil
	}
	relations, err := listChannelServersByChannel(ctx, s.store.db, ch.ID)
	if err != nil {
		return adminInternal("gameServer.optionsInCurrChannel.relations", err)
	}
	for _, rel := range relations {
		opts.Options = append(opts.Options, dropDownOption{
			Value: int64(rel.ServerUID),
			Text:  rel.ServerName + "-" + strconv.FormatInt(int64(rel.ServerID), 10) + "(" + strconv.FormatInt(int64(rel.ServerUID), 10) + ")",
		})
	}
	writeAdminOK(w, opts)
	return nil
}

// ---- /api/heartBeat (public JSON POST from game servers) ----

type serverRuntimeForm struct {
	PlatformID    int64  `json:"platformId"`
	ServerID      int32  `json:"serverId"`
	PlayerNum     int32  `json:"playerNum"`
	OnlineNum     int32  `json:"onlineNum"`
	BattleNum     int32  `json:"battleNum"`
	CurrBattleNum int32  `json:"currBattleNum"`
	MaxMemory     string `json:"maxMemory"`
	FreeMemory    string `json:"freeMemory"`
	TotalMemory   string `json:"totalMemory"`
	LeftMemory    string `json:"leftMemory"`
	UsedMemory    string `json:"usedMemory"`
	Running       bool   `json:"running"`
}

func (s *Server) handleHeartBeat(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		writeJSON(w, result{Code: tipsErrorParam, Message: "参数错误", Data: ""})
		return
	}
	var form serverRuntimeForm
	if err := json.Unmarshal(body, &form); err != nil {
		writeJSON(w, result{Code: tipsErrorParam, Message: "参数错误", Data: ""})
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	sv, err := getServerByPlatformAndServer(ctx, s.store.db, form.PlatformID, form.ServerID)
	if err != nil {
		writeAdminError(w, adminInternal("heartBeat.server", err))
		return
	}
	if sv == nil {
		writeAdminOK(w, nil)
		return
	}
	rt, err := getRuntime(ctx, s.store.db, sv.ID)
	if err != nil {
		writeAdminError(w, adminInternal("heartBeat.runtime", err))
		return
	}
	if rt == nil {
		rt = &dbServerRuntime{ServerUID: sv.ID}
		if err := insertRuntime(ctx, s.store.db, rt); err != nil {
			writeAdminError(w, adminInternal("heartBeat.insertRuntime", err))
			return
		}
	}
	rt.Running = form.Running
	rt.HeartTime = time.Now().Truncate(time.Second)
	rt.CreateNum = form.PlayerNum
	rt.RegisterNum = form.PlayerNum
	rt.OnlineNum = form.OnlineNum
	rt.BattleNum = form.BattleNum
	rt.CurrBattleNum = form.CurrBattleNum
	if form.MaxMemory != "" {
		rt.MaxMemory = form.MaxMemory
		rt.FreeMemory = form.FreeMemory
		rt.TotalMemory = form.TotalMemory
		rt.LeftMemory = form.LeftMemory
		rt.UsedMemory = form.UsedMemory
	}
	if err := updateRuntime(ctx, s.store.db, rt); err != nil {
		writeAdminError(w, adminInternal("heartBeat.updateRuntime", err))
		return
	}
	writeAdminOK(w, nil)
}

// ---- server HTTP calls (X1HttpUtil) ----

type serverResponse struct {
	Code    int32  `json:"code"`
	Message string `json:"message"`
	Data    string `json:"data"`
}

// x1FormPost posts url-encoded form parameters to the game server and parses
// the ServerResponse; returns nil on any transport/parse error (Java logs it).
func x1FormPost(sv *dbServer, path string, params map[string]string) *serverResponse {
	httpURL := "http://" + sv.InternalIP + ":" + strconv.FormatInt(int64(sv.HTTPPort), 10) + path
	vals := url.Values{}
	for k, v := range params {
		vals.Set(k, v)
	}
	req, err := http.NewRequest(http.MethodPost, httpURL, strings.NewReader(vals.Encode()))
	if err != nil {
		slog.Error("请求"+httpURL+"发生异常", "err", err)
		return nil
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	client := &http.Client{Timeout: 5 * time.Second}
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

// ---- ServerOpenController ----

func (s *Server) handleServerOpenData(w http.ResponseWriter, r *http.Request, form url.Values, sess *adminSession) *adminError {
	currID, aerr := s.currChannel(sess.UserID)
	if aerr != nil {
		return aerr
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	ch, err := getChannel(ctx, s.store.db, currID)
	if err != nil {
		return adminInternal("serverOpen.data.channel", err)
	}
	if ch == nil {
		return adminErr(tipsChannelMiss, "未找到ID为%s的渠道信息", currID)
	}
	platform, err := getPlatform(ctx, s.store.db, ch.PlatformID)
	if err != nil {
		return adminInternal("serverOpen.data.platform", err)
	}
	if platform == nil {
		return adminErr(tipsPlatformMiss, "未找到ID为%s的平台信息", ch.PlatformID)
	}
	servers, err := listServers(ctx, s.store.db)
	if err != nil {
		return adminInternal("serverOpen.data.servers", err)
	}
	now := time.Now()
	list := make([]*dbServer, 0)
	for _, sv := range servers {
		if sv.PlatformID != platform.ID {
			continue
		}
		if sv.RealOpenTime.Before(now) {
			continue
		}
		list = append(list, sv)
	}
	sort.SliceStable(list, func(i, j int) bool { return list[i].ID < list[j].ID })
	paged := pageNDesc(list, formInt(form, "page"), formInt(form, "limit"))
	out := make([]*gameServerDetailJSON, 0, len(paged))
	for _, sv := range paged {
		out = append(out, serverDetailVo(sv, nil))
	}
	writeAdminOK(w, pageDataJSON{Count: adminPageCount(len(out)), Data: out})
	return nil
}

func pageNDesc[T any](list []T, page, pageSize int) []T {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 50
	}
	startIndex := (page - 1) * pageSize
	endIndex := page * pageSize
	out := make([]T, 0)
	for i := len(list) - 1 - startIndex; i >= 0 && i > len(list)-1-endIndex; i-- {
		if i < len(list) {
			out = append(out, list[i])
		}
	}
	return out
}

func (s *Server) handleServerOpenEditOpenTime(w http.ResponseWriter, r *http.Request, form url.Values, sess *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	serverUID := int32(formInt(form, "serverUid"))
	openTimeMillis := formInt64(form, "openTime")
	sv, err := getServerByID(ctx, s.store.db, serverUID)
	if err != nil {
		return adminInternal("serverOpen.editOpenTime.server", err)
	}
	if sv == nil {
		return adminErr(tipsGameServerMiss, "未找到UID为%s的服务器信息", serverUID)
	}
	now := time.Now()
	if !sv.OpenTime.After(now) || !sv.RealOpenTime.After(now) {
		return adminErr(tipsServerOpened, "该服务器已经开服，不能再修改预期开服时间")
	}
	openTime0 := time.UnixMilli(openTimeMillis)
	if !openTime0.After(now) {
		return adminErr(tipsServerOpenTimeFuture, "开服时间必须是未来的时间")
	}
	slog.Info(fmt.Sprintf("%d-%s操作修改服务器开服时间为%s，目标服务器是%d-%d-%s", sess.UserID, sess.Name, openTime0.Format("2006-01-02T15:04:05"), sv.ID, sv.ServerID, sv.Name))
	sv.OpenTime = openTime0
	sv.RealOpenTime = openTime0
	sv.SendOpenStatus = 0
	if err = updateServer(ctx, s.store.db, sv); err != nil {
		return adminInternal("serverOpen.editOpenTime.update", err)
	}
	resp := x1FormPost(sv, "/serverApi/setOpenTime", map[string]string{
		"openTime": strconv.FormatInt(openTimeMillis, 10),
	})
	if resp != nil && resp.Code == 0 {
		sv.SendOpenStatus = 1
	} else {
		sv.SendOpenStatus = 2
	}
	if err = updateServer(ctx, s.store.db, sv); err != nil {
		return adminInternal("serverOpen.editOpenTime.update2", err)
	}
	writeAdminOK(w, serverDetailVo(sv, nil))
	return nil
}

func (s *Server) handleServerOpenOpenNow(w http.ResponseWriter, r *http.Request, form url.Values, sess *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	serverUID := int32(formInt(form, "serverUid"))
	sv, err := getServerByID(ctx, s.store.db, serverUID)
	if err != nil {
		return adminInternal("serverOpen.openNow.server", err)
	}
	if sv == nil {
		return adminErr(tipsGameServerMiss, "未找到UID为%s的服务器信息", serverUID)
	}
	if !sv.OpenTime.After(time.Now()) {
		return adminErr(tipsServerOpened, "该服务器已经开服，不能再修改预期开服时间")
	}
	slog.Info(fmt.Sprintf("%d-%s操作立刻开服，目标服务器是%d-%d-%s", sess.UserID, sess.Name, sv.ID, sv.ServerID, sv.Name))
	sv.SendOpenStatus = 0
	sv.RealOpenTime = time.Now().Truncate(time.Second)
	sv.Hide = false
	sv.Recommend = true
	resp := x1FormPost(sv, "/serverApi/openNow", map[string]string{})
	if resp != nil && resp.Code == 0 {
		sv.SendOpenStatus = 1
	} else {
		sv.SendOpenStatus = 2
	}
	if err = updateServer(ctx, s.store.db, sv); err != nil {
		return adminInternal("serverOpen.openNow.update", err)
	}
	writeAdminOK(w, serverDetailVo(sv, nil))
	return nil
}

// ---- GameServerMaintainController ----

func buildMaintainVo(servers []*dbServer) pageDataJSON {
	list := make([]gameServerMaintainJSON, 0, len(servers))
	for _, sv := range servers {
		list = append(list, gameServerMaintainJSON{
			ServerID:         sv.ServerID,
			Name:             sv.Name,
			Maintain:         sv.Maintain,
			MaintainResponse: sv.MaintainResponse,
		})
	}
	sort.SliceStable(list, func(i, j int) bool { return list[i].ServerID < list[j].ServerID })
	return pageDataJSON{Count: adminPageCount(len(list)), Data: list}
}

func (s *Server) handleServerMaintainData(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	platformID := formInt64(form, "platformId")
	servers, err := listServers(ctx, s.store.db)
	if err != nil {
		return adminInternal("serverMaintain.data", err)
	}
	list := make([]*dbServer, 0)
	for _, sv := range servers {
		if sv.PlatformID != platformID || sv.Merge {
			continue
		}
		list = append(list, sv)
	}
	writeAdminOK(w, buildMaintainVo(list))
	return nil
}

func (s *Server) handleServerMaintainMaintain(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	platformID := formInt64(form, "platformId")
	serverIDs := parseFormInt32List(form, "serverIds")
	idSet := make(map[int32]bool, len(serverIDs))
	for _, id := range serverIDs {
		idSet[id] = true
	}
	servers, err := listServers(ctx, s.store.db)
	if err != nil {
		return adminInternal("serverMaintain.maintain.servers", err)
	}
	updateList := make([]*dbServer, 0)
	for _, sv := range servers {
		if !idSet[sv.ServerID] || sv.PlatformID != platformID || sv.Merge {
			continue
		}
		sv.Status = 0
		sv.Maintain = true
		sv.MaintainResponse = false
		updateList = append(updateList, sv)
	}
	for _, sv := range updateList {
		resp := x1FormPost(sv, "/serverApi/maintain", map[string]string{"maintain": "true"})
		if resp != nil && resp.Code == 0 {
			sv.MaintainResponse = true
		}
	}
	for _, sv := range updateList {
		if err := updateServer(ctx, s.store.db, sv); err != nil {
			return adminInternal("serverMaintain.maintain.update", err)
		}
	}
	writeAdminOK(w, buildMaintainVo(updateList))
	return nil
}

func (s *Server) handleServerMaintainResendMaintain(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	platformID := formInt64(form, "platformId")
	serverIDs := parseFormInt32List(form, "serverIds")
	idSet := make(map[int32]bool, len(serverIDs))
	for _, id := range serverIDs {
		idSet[id] = true
	}
	servers, err := listServers(ctx, s.store.db)
	if err != nil {
		return adminInternal("serverMaintain.resendMaintain.servers", err)
	}
	updateList := make([]*dbServer, 0)
	for _, sv := range servers {
		if !idSet[sv.ServerID] || sv.PlatformID != platformID || sv.Merge || sv.MaintainResponse {
			continue
		}
		updateList = append(updateList, sv)
	}
	for _, sv := range updateList {
		resp := x1FormPost(sv, "/serverApi/maintain", map[string]string{"maintain": "true"})
		if resp != nil && resp.Code == 0 {
			sv.MaintainResponse = true
		}
	}
	for _, sv := range updateList {
		if err := updateServer(ctx, s.store.db, sv); err != nil {
			return adminInternal("serverMaintain.resendMaintain.update", err)
		}
	}
	writeAdminOK(w, buildMaintainVo(updateList))
	return nil
}

func (s *Server) handleServerMaintainEndMaintain(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	platformID := formInt64(form, "platformId")
	serverIDs := parseFormInt32List(form, "serverIds")
	idSet := make(map[int32]bool, len(serverIDs))
	for _, id := range serverIDs {
		idSet[id] = true
	}
	servers, err := listServers(ctx, s.store.db)
	if err != nil {
		return adminInternal("serverMaintain.endMaintain.servers", err)
	}
	updateList := make([]*dbServer, 0)
	for _, sv := range servers {
		if !idSet[sv.ServerID] || sv.PlatformID != platformID || sv.Merge {
			continue
		}
		sv.Status = 1
		sv.Maintain = false
		sv.MaintainResponse = false
		updateList = append(updateList, sv)
	}
	for _, sv := range updateList {
		resp := x1FormPost(sv, "/serverApi/maintain", map[string]string{"maintain": "false"})
		if resp != nil && resp.Code == 0 {
			sv.MaintainResponse = true
		}
	}
	for _, sv := range updateList {
		if err := updateServer(ctx, s.store.db, sv); err != nil {
			return adminInternal("serverMaintain.endMaintain.update", err)
		}
	}
	writeAdminOK(w, buildMaintainVo(updateList))
	return nil
}

func (s *Server) handleServerMaintainResendEndMaintain(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	platformID := formInt64(form, "platformId")
	serverIDs := parseFormInt32List(form, "serverIds")
	idSet := make(map[int32]bool, len(serverIDs))
	for _, id := range serverIDs {
		idSet[id] = true
	}
	servers, err := listServers(ctx, s.store.db)
	if err != nil {
		return adminInternal("serverMaintain.resendEndMaintain.servers", err)
	}
	updateList := make([]*dbServer, 0)
	for _, sv := range servers {
		if !idSet[sv.ServerID] || sv.PlatformID != platformID || sv.Merge || sv.MaintainResponse {
			continue
		}
		updateList = append(updateList, sv)
	}
	for _, sv := range updateList {
		resp := x1FormPost(sv, "/serverApi/maintain", map[string]string{"maintain": "false"})
		if resp != nil && resp.Code == 0 {
			sv.MaintainResponse = true
		}
	}
	for _, sv := range updateList {
		if err := updateServer(ctx, s.store.db, sv); err != nil {
			return adminInternal("serverMaintain.resendEndMaintain.update", err)
		}
	}
	writeAdminOK(w, buildMaintainVo(updateList))
	return nil
}

// ---- BulletinController ----

func (s *Server) handleBulletinData(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	list, err := listBulletins(ctx, s.store.db)
	if err != nil {
		return adminInternal("bulletin.data", err)
	}
	sort.SliceStable(list, func(i, j int) bool { return list[i].ID < list[j].ID })
	paged := pageNQuery(list, formInt(form, "page"), formInt(form, "limit"))
	out := make([]bulletinJSON, 0, len(paged))
	for _, b := range paged {
		out = append(out, b.toJSON())
	}
	writeAdminOK(w, pageDataJSON{Count: adminPageCount(len(list)), Data: out})
	return nil
}

func (s *Server) handleBulletinSave(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	id := formInt64(form, "id")
	var b *dbBulletin
	var err error
	if id <= 0 {
		b = &dbBulletin{Title: formString(form, "title"), Content: formString(form, "content")}
		if err = insertBulletin(ctx, s.store.db, b); err != nil {
			return adminInternal("bulletin.save.insert", err)
		}
	} else {
		b, err = getBulletin(ctx, s.store.db, id)
		if err != nil {
			return adminInternal("bulletin.save.get", err)
		}
		if b == nil {
			return adminErr(tipsBulletinMiss, "未找到ID为%s的公告信息", id)
		}
		b.Title = formString(form, "title")
		b.Content = formString(form, "content")
		if err = updateBulletin(ctx, s.store.db, b); err != nil {
			return adminInternal("bulletin.save.update", err)
		}
	}
	writeAdminOK(w, b.toJSON())
	return nil
}

func (s *Server) handleBulletinDelete(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	id := formInt64(form, "id")
	b, err := getBulletin(ctx, s.store.db, id)
	if err != nil {
		return adminInternal("bulletin.delete.get", err)
	}
	if b == nil {
		return adminErr(tipsBulletinMiss, "未找到ID为%s的公告信息", id)
	}
	channels, err := listChannels(ctx, s.store.db)
	if err != nil {
		return adminInternal("bulletin.delete.channels", err)
	}
	for _, ch := range channels {
		if ch.BulletinID == id {
			return adminErr(tipsBulletinUsing, "该公告还在渠道[%s]下使用，请先修改引用关系", ch.Name)
		}
	}
	if err = deleteBulletin(ctx, s.store.db, b.ID); err != nil {
		return adminInternal("bulletin.delete.delete", err)
	}
	writeAdminOK(w, nil)
	return nil
}

func (s *Server) handleBulletinOptions(w http.ResponseWriter, r *http.Request, _ url.Values, _ *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	list, err := listBulletins(ctx, s.store.db)
	if err != nil {
		return adminInternal("bulletin.options", err)
	}
	sort.SliceStable(list, func(i, j int) bool { return list[i].ID < list[j].ID })
	opts := newDropDownOptions()
	for _, b := range list {
		opts.Options = append(opts.Options, dropDownOption{Value: b.ID, Text: b.Title})
	}
	sortDropDownOptions(opts)
	writeAdminOK(w, opts)
	return nil
}

// ---- ClientVersionController ----

func (s *Server) handleClientVersionData(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	channelID := formInt64(form, "channelId")
	count, rows, err := queryClientVersions(ctx, s.store.db, channelID, formInt(form, "page"), formInt(form, "limit"))
	if err != nil {
		return adminInternal("clientVersion.data", err)
	}
	out := make([]clientVersionJSON, 0, len(rows))
	for _, v := range rows {
		out = append(out, v.toJSON())
	}
	writeAdminOK(w, pageDataJSON{Count: count, Data: out})
	return nil
}

func (s *Server) handleClientVersionSave(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	id := formInt64(form, "id")
	var v *dbClientVersion
	var err error
	if id <= 0 {
		channelID := formInt64(form, "channelId")
		ch, err := getChannel(ctx, s.store.db, channelID)
		if err != nil {
			return adminInternal("clientVersion.save.channel", err)
		}
		if ch == nil {
			return adminErr(tipsChannelMiss, "未找到ID为%s的渠道信息", channelID)
		}
		v = &dbClientVersion{
			ChannelID:         ch.ID,
			ChannelName:       ch.Name,
			VersionCode:       int32(formInt(form, "versionCode")),
			ServerType:        int32(formInt(form, "serverType")),
			RemoteURL:         formString(form, "remoteUrl"),
			ResourceVersion:   formString(form, "resourceVersion"),
			Remark:            formString(form, "remark"),
			PcResourceVersion: formString(form, "pcResourceVersion"),
			QuickURL:          formString(form, "quickUrl"),
		}
		if err = insertClientVersion(ctx, s.store.db, v); err != nil {
			return adminInternal("clientVersion.save.insert", err)
		}
	} else {
		v, err = getClientVersionByID(ctx, s.store.db, id)
		if err != nil {
			return adminInternal("clientVersion.save.get", err)
		}
		if v == nil {
			return adminErr(tipsClientVersionMiss, "未找到ID为%s的客户端版本信息数据", id)
		}
		v.ServerType = int32(formInt(form, "serverType"))
		v.RemoteURL = formString(form, "remoteUrl")
		v.ResourceVersion = formString(form, "resourceVersion")
		v.Remark = formString(form, "remark")
		v.PcResourceVersion = formString(form, "pcResourceVersion")
		v.QuickURL = formString(form, "quickUrl")
		if err = updateClientVersion(ctx, s.store.db, v); err != nil {
			return adminInternal("clientVersion.save.update", err)
		}
	}
	writeAdminOK(w, v.toJSON())
	return nil
}

func (s *Server) handleClientVersionDelete(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	id := formInt64(form, "id")
	v, err := getClientVersionByID(ctx, s.store.db, id)
	if err != nil {
		return adminInternal("clientVersion.delete.get", err)
	}
	if v == nil {
		return adminErr(tipsClientVersionMiss, "未找到ID为%s的客户端版本信息数据", id)
	}
	if err = deleteClientVersion(ctx, s.store.db, v.ID); err != nil {
		return adminInternal("clientVersion.delete.delete", err)
	}
	writeAdminOK(w, nil)
	return nil
}

// ---- UserChannelController ----

func (s *Server) handleUserChannelData(w http.ResponseWriter, r *http.Request, form url.Values, sess *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	curr, aerr := s.adminCurrUser(ctx, sess)
	if aerr != nil {
		return aerr
	}
	count, users, err := s.store.queryUsers(ctx, curr.Level, formInt(form, "page"), formInt(form, "limit"))
	if err != nil {
		return adminInternal("userChannel.data", err)
	}
	out := make([]userVoJSON, 0, len(users))
	for _, u := range users {
		out = append(out, userVoJSON{ID: u.ID, Name: u.Name, Phone: u.Phone, MailAddress: u.MailAddress})
	}
	writeAdminOK(w, pageDataJSON{Count: count, Data: out})
	return nil
}

func (s *Server) handleUserChannelSave(w http.ResponseWriter, r *http.Request, form url.Values, sess *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	curr, aerr := s.adminCurrUser(ctx, sess)
	if aerr != nil {
		return aerr
	}
	targetID := formInt64(form, "userId")
	target, err := s.store.getUserByID(ctx, targetID)
	if err != nil {
		return adminInternal("userChannel.save.target", err)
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
	targetChannels, err := listUserChannels(ctx, s.store.db, target.ID)
	if err != nil {
		return adminInternal("userChannel.save.targetChannels", err)
	}
	targetMap := make(map[int64]*dbUserChannel, len(targetChannels))
	for _, uc := range targetChannels {
		targetMap[uc.ChannelID] = uc
	}
	var currMap map[int64]*dbUserChannel
	if !curr.SuperUser {
		currChannels, err := listUserChannels(ctx, s.store.db, curr.ID)
		if err != nil {
			return adminInternal("userChannel.save.currChannels", err)
		}
		currMap = make(map[int64]*dbUserChannel, len(currChannels))
		for _, uc := range currChannels {
			currMap[uc.ChannelID] = uc
		}
	}
	channelIDs := parseFormInt64List(form, "channel")
	granted := make(map[int64]bool)
	insertList := make([]*dbUserChannel, 0)
	for _, channelID := range channelIDs {
		if !curr.SuperUser && currMap[channelID] == nil {
			continue
		}
		if granted[channelID] {
			continue
		}
		ch, err := getChannel(ctx, s.store.db, channelID)
		if err != nil {
			return adminInternal("userChannel.save.channel", err)
		}
		if ch == nil {
			continue
		}
		granted[channelID] = true
		if targetMap[channelID] != nil {
			continue
		}
		insertList = append(insertList, &dbUserChannel{
			UserID:        target.ID,
			UserName:      target.Name,
			ChannelID:     ch.ID,
			ChannelName:   ch.Name,
			GrantUserID:   curr.ID,
			GrantUserName: curr.Name,
		})
	}
	deleteIDs := make([]int64, 0)
	for _, uc := range targetChannels {
		if granted[uc.ChannelID] {
			continue
		}
		deleteIDs = append(deleteIDs, uc.ID)
	}
	if err := deleteUserChannelsByIDs(ctx, s.store.db, deleteIDs); err != nil {
		return adminInternal("userChannel.save.delete", err)
	}
	for _, uc := range insertList {
		if err := insertUserChannel(ctx, s.store.db, uc); err != nil {
			return adminInternal("userChannel.save.insert", err)
		}
	}
	page, aerr := s.targetUserChannelOption(ctx, curr.ID, target.ID)
	if aerr != nil {
		return aerr
	}
	writeAdminOK(w, page)
	return nil
}

func (s *Server) handleUserChannelOptions(w http.ResponseWriter, r *http.Request, form url.Values, sess *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	page, aerr := s.targetUserChannelOption(ctx, sess.UserID, formInt64(form, "userId"))
	if aerr != nil {
		return aerr
	}
	writeAdminOK(w, page)
	return nil
}

func (s *Server) targetUserChannelOption(ctx context.Context, userID, targetUserID int64) (pageDataJSON, *adminError) {
	user, err := s.store.getUserByID(ctx, userID)
	if err != nil {
		return pageDataJSON{}, adminInternal("userChannel.options.user", err)
	}
	targetUser, err := s.store.getUserByID(ctx, targetUserID)
	if err != nil {
		return pageDataJSON{}, adminInternal("userChannel.options.target", err)
	}
	if user == nil || targetUser == nil {
		return pageDataJSON{}, adminErr(WebUserNotFound, "未找到该用户")
	}
	targetHaving, err := listUserChannels(ctx, s.store.db, targetUser.ID)
	if err != nil {
		return pageDataJSON{}, adminInternal("userChannel.options.targetChannels", err)
	}
	targetMap := make(map[int64]*dbUserChannel, len(targetHaving))
	for _, uc := range targetHaving {
		targetMap[uc.ChannelID] = uc
	}
	list := make([]channelGrantingJSON, 0)
	if user.SuperUser {
		channels, err := listChannels(ctx, s.store.db)
		if err != nil {
			return pageDataJSON{}, adminInternal("userChannel.options.channels", err)
		}
		for _, ch := range channels {
			list = append(list, channelGrantingJSON{ID: ch.ID, Name: ch.Name, Has: targetMap[ch.ID] != nil})
		}
	} else {
		// Java bug preserved: granting.id uses UserChannel.id, not channelId.
		userChannels, err := listUserChannels(ctx, s.store.db, user.ID)
		if err != nil {
			return pageDataJSON{}, adminInternal("userChannel.options.userChannels", err)
		}
		for _, uc := range userChannels {
			list = append(list, channelGrantingJSON{ID: uc.ID, Name: uc.ChannelName, Has: targetMap[uc.ChannelID] != nil})
		}
	}
	sort.SliceStable(list, func(i, j int) bool { return list[i].ID < list[j].ID })
	return pageDataJSON{Count: adminPageCount(len(list)), Data: list}, nil
}
