package backstage

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

func registerAdminRecharge(s *Server) {
	// RechargeCallbackController
	s.registerAdminRoute("/recharge/data.auth", "RechargeCallbackController", s.handleRechargeData)
	s.registerAdminRoute("/recharge/manual.authw", "RechargeCallbackController", s.handleRechargeManual)

	// RechargeProductCountController
	s.registerAdminRoute("/rechargeProductCount/data.auth", "RechargeProductCountController", s.handleRechargeProductCountData)

	// RechargeRankController
	s.registerAdminRoute("/rechargeRank/data.auth", "RechargeRankController", s.handleRechargeRankData)

	// RechargeVirtualController
	s.registerAdminRoute("/rechargeVirtual/data.auth", "RechargeVirtualController", s.handleRechargeVirtualData)
	s.registerAdminRoute("/rechargeVirtual/add.authw", "RechargeVirtualController", s.handleRechargeVirtualAdd)
}

// ---- recharge callback statuses (RechargeStatus) ----

const (
	rechargeStatusNone int32 = iota
	rechargeStatusNotCheck
	rechargeStatusSuccess
	rechargeStatusFail
	rechargeStatusRepeated
)

func appendRechargeRemark(rc *dbRechargeCallback, remark string) {
	rc.RemarkIdx++
	rc.Remark = rc.Remark + strconv.Itoa(int(rc.RemarkIdx)) + "." + remark + ";"
}

// gsonServerResponseJSON mirrors GsonUtil.toJson(ServerResponse): Gson omits
// null fields, so data is only present when non-empty here.
func gsonServerResponseJSON(resp *serverResponse) string {
	out := struct {
		Code    int32   `json:"code"`
		Message string  `json:"message"`
		Data    *string `json:"data,omitempty"`
	}{Code: resp.Code, Message: resp.Message}
	if resp.Data != "" {
		d := resp.Data
		out.Data = &d
	}
	b, _ := json.Marshal(out)
	return string(b)
}

// processRechargeCallback ports RechargeCallbackService.handleCallback.
func (s *Server) processRechargeCallback(ctx context.Context, rc *dbRechargeCallback) (int32, error) {
	if !rc.AllCheck {
		return rechargeStatusNotCheck, nil
	}
	status := rechargeStatusNone
	var gameServer *dbServer
	failed := false
	sv, err := getServerByPlatformAndServer(ctx, s.store.db, rc.PlatformID, rc.ServerID)
	if err != nil {
		slog.Error("充值通知发货查询服务器失败", "err", err)
		failed = true
	} else if sv == nil {
		slog.Error("充值通知发货服务器不存在", "platformId", rc.PlatformID, "serverId", rc.ServerID)
		failed = true
	} else {
		gameServer = sv
		params := map[string]string{
			"orderId":          rc.GameOrderID,
			"payMoney":         strconv.FormatInt(rc.Money, 10),
			"test":             strconv.Itoa(int(rc.Test)),
			"backstageOrderId": strconv.FormatInt(rc.ID, 10),
		}
		slog.Info("充值通知发货参数", "orderId", rc.GameOrderID, "payMoney", rc.Money, "test", rc.Test, "backstageOrderId", rc.ID)
		slog.Info("充值通知发货服务器", "id", gameServer.ID, "serverId", gameServer.ServerID, "name", gameServer.Name, "internalIp", gameServer.InternalIP, "httpPort", gameServer.HTTPPort)
		resp := x1FormPost(gameServer, "/rechargeApi/rechargeCallback", params)
		slog.Info("充值通知发货响应", "resp", resp)
		if resp == nil {
			appendRechargeRemark(rc, "服务器未响应")
			status = rechargeStatusFail
		} else {
			rc.GameResponse = gsonServerResponseJSON(resp)
			switch resp.Code {
			case 0:
				rc.Give = 1
				appendRechargeRemark(rc, "发货成功")
				status = rechargeStatusSuccess
			case 1900001:
				rc.Give = 2
				appendRechargeRemark(rc, strconv.Itoa(int(resp.Code))+"-"+resp.Message)
				status = rechargeStatusRepeated
			default:
				rc.Give = 2
				appendRechargeRemark(rc, strconv.Itoa(int(resp.Code))+"-"+resp.Message)
				status = rechargeStatusFail
			}
		}
	}
	if failed {
		status = rechargeStatusFail
	}
	if err := updateRechargeCallback(ctx, s.store.db, rc); err != nil {
		return status, err
	}
	if rc.Give == 1 {
		if err := insertRechargeToday(ctx, s.store.db, rc.ChannelID, rc.PlayerID, rc.Money, rc.ProductID, rc.ProductName); err != nil {
			return status, err
		}
		if err := insertRechargeProductCount(ctx, s.store.db, rc.ChannelID, rc.ProductID, rc.ProductName, rc.PlayerID, rc.Money, rc.ID, gameServer.ID); err != nil {
			return status, err
		}
	}
	return status, nil
}

// ---- RechargeCallbackController ----

func (s *Server) handleRechargeData(w http.ResponseWriter, r *http.Request, form url.Values, sess *adminSession) *adminError {
	currChannel, aerr := s.currChannel(sess.UserID)
	if aerr != nil {
		return aerr
	}
	status := int32(-1)
	if _, ok := form["status"]; ok {
		status = int32(formInt(form, "status"))
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	count, rows, err := queryRechargeCallbacksPage(ctx, s.store.db, rechargeCallbackFilter{
		ChannelID:   currChannel,
		PlayerID:    formInt64(form, "playerId"),
		Nick:        formString(form, "nick"),
		OpenID:      formString(form, "openId"),
		SdkOrderID:  formString(form, "sdkOrderId"),
		StartSecond: formInt64(form, "startTime"),
		EndSecond:   formInt64(form, "endTime"),
		Status:      status,
		Page:        formInt(form, "page"),
		Limit:       formInt(form, "limit"),
	})
	if err != nil {
		return adminInternal("recharge.data", err)
	}
	out := make([]rechargeCallbackJSON, 0, len(rows))
	for _, row := range rows {
		out = append(out, row.toJSON())
	}
	writeAdminOK(w, pageDataJSON{Count: count, Data: out})
	return nil
}

func (s *Server) handleRechargeManual(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	rechargeID := formInt64(form, "rechargeId")
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	rc, err := getRechargeCallbackByID(ctx, s.store.db, rechargeID)
	if err != nil {
		return adminInternal("recharge.manual.get", err)
	}
	if rc == nil {
		return adminInternal("recharge.manual.get", errors.New("recharge callback not found"))
	}
	if _, err := s.processRechargeCallback(ctx, rc); err != nil {
		return adminInternal("recharge.manual.callback", err)
	}
	writeAdminOK(w, nil)
	return nil
}

// ---- RechargeProductCountController ----

func (s *Server) handleRechargeProductCountData(w http.ResponseWriter, r *http.Request, form url.Values, sess *adminSession) *adminError {
	currChannel, aerr := s.currChannel(sess.UserID)
	if aerr != nil {
		return aerr
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	nowMs := time.Now().UnixMilli()
	startMs := formInt64(form, "startTime") * 1000
	if startMs <= 0 {
		startMs = nowMs
	}
	startStr := formatMs(startMs, "2006-01-02")
	endMs := formInt64(form, "endTime") * 1000
	if endMs <= 0 {
		endMs = nowMs + millisPerDay
	}
	endStr := formatMs(endMs, "2006-01-02")

	names, err := queryRechargeProductCfgNames(ctx, s.store.db)
	if err != nil {
		return adminInternal("rechargeProductCount.cfg", err)
	}
	list, err := queryRechargeProductCounts(ctx, s.store.db, currChannel, startStr, endStr)
	if err != nil {
		return adminInternal("rechargeProductCount.data", err)
	}
	var totalPay int64
	for _, vo := range list {
		totalPay += vo.TotalPay
	}
	for _, vo := range list {
		if name, ok := names[vo.ProductID]; ok {
			vo.ProductName = name
		}
		if totalPay != 0 {
			vo.Rate = int32(float64(vo.TotalPay) * 10000.0 / float64(totalPay))
		}
	}
	writeAdminOK(w, pageDataJSON{Count: int64(len(list)), Data: list})
	return nil
}

// ---- RechargeRankController ----

func (s *Server) handleRechargeRankData(w http.ResponseWriter, r *http.Request, form url.Values, sess *adminSession) *adminError {
	currChannel, aerr := s.currChannel(sess.UserID)
	if aerr != nil {
		return aerr
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	nowMs := time.Now().UnixMilli()
	startMs := formInt64(form, "startTime") * 1000
	if startMs <= 0 {
		startMs = nowMs
	}
	startStr := formatMs(startMs, "20060102")
	endMs := formInt64(form, "endTime") * 1000
	if endMs <= 0 {
		endMs = nowMs
	}
	endStr := formatMs(endMs, "20060102")

	rows, err := queryRechargeRank(ctx, s.store.db, currChannel, startStr, endStr, parseFormInt32List(form, "serverUids"), formInt(form, "limit"))
	if err != nil {
		return adminInternal("rechargeRank.data", err)
	}
	ch, err := getChannel(ctx, s.store.db, currChannel)
	if err != nil {
		return adminInternal("rechargeRank.channel", err)
	}
	relations, err := listChannelServersByChannel(ctx, s.store.db, currChannel)
	if err != nil {
		return adminInternal("rechargeRank.relations", err)
	}
	serverMap := make(map[int32]*dbServer)
	for _, rel := range relations {
		sv, err := getServerByID(ctx, s.store.db, rel.ServerUID)
		if err != nil {
			return adminInternal("rechargeRank.server", err)
		}
		if sv != nil {
			serverMap[sv.ServerID] = sv
		}
	}
	out := make([]*rechargeRankVoJSON, 0, len(rows))
	for _, row := range rows {
		vo := &rechargeRankVoJSON{PlayerID: row.PlayerID, Money: row.Money}
		if !row.LastRechargeTime.IsZero() {
			ms := row.LastRechargeTime.UnixMilli()
			vo.LastRechargeTime = &ms
		}
		if ch != nil {
			vo.ChannelID = ch.ID
			vo.ChannelName = ch.Name
		}
		player, err := getBackstagePlayerByID(ctx, s.store.db, row.PlayerID)
		if err != nil {
			return adminInternal("rechargeRank.player", err)
		}
		if player != nil {
			if sv, ok := serverMap[player.ServerID]; ok {
				vo.ServerUID = int64(sv.ID)
				vo.ServerID = sv.ServerID
				vo.ServerName = sv.Name
			}
			vo.Nick = player.Nick
			vo.Level = player.Level
			vo.Fighting = player.Fighting
			vo.Diamond = player.Diamond
			vo.Gold = player.Gold
			vo.LastLoginTime = msPtr(player.LastLoginTime)
			vo.BornTime = msPtr(player.BornTime)
		}
		out = append(out, vo)
	}
	writeAdminOK(w, pageDataJSON{Count: int64(len(out)), Data: out})
	return nil
}

// ---- RechargeVirtualController ----

func (s *Server) handleRechargeVirtualData(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	count, rows, err := queryRechargeVirtualsPage(ctx, s.store.db,
		formString(form, "openId"), formInt64(form, "playerId"), formString(form, "nick"),
		formInt(form, "page"), formInt(form, "limit"))
	if err != nil {
		return adminInternal("rechargeVirtual.data", err)
	}
	out := make([]rechargeVirtualJSON, 0, len(rows))
	for _, row := range rows {
		out = append(out, row.toJSON())
	}
	writeAdminOK(w, pageDataJSON{Count: count, Data: out})
	return nil
}

func (s *Server) handleRechargeVirtualAdd(w http.ResponseWriter, r *http.Request, form url.Values, sess *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	currChannel, aerr := s.currChannel(sess.UserID)
	if aerr != nil {
		return aerr
	}
	curr, aerr := s.adminCurrUser(ctx, sess)
	if aerr != nil {
		return aerr
	}
	playerID := formInt64(form, "playerId")
	productID := int32(formInt(form, "productId"))
	player, err := getBackstagePlayerByID(ctx, s.store.db, playerID)
	if err != nil {
		return adminInternal("rechargeVirtual.add.player", err)
	}
	if player == nil {
		return adminErr(tipsPlayerNotExist, "未找到玩家%s", playerID)
	}
	gameServer, err := getServerByPlatformAndServer(ctx, s.store.db, player.PlatformID, player.ServerID)
	if err != nil {
		return adminInternal("rechargeVirtual.add.server", err)
	}
	if gameServer == nil {
		return adminInternal("rechargeVirtual.add.server", fmt.Errorf("game server not found platform=%d server=%d", player.PlatformID, player.ServerID))
	}
	row := &dbRechargeVirtual{
		ChannelID:  currChannel,
		PlayerID:   player.ID,
		Nick:       player.Nick,
		OpenID:     player.OpenID,
		ProductID:  productID,
		ServerUID:  int64(gameServer.ID),
		ServerID:   gameServer.ServerID,
		ServerName: gameServer.Name,
		UserID:     curr.ID,
		UserName:   curr.Name,
		Remark:     formString(form, "remark"),
	}
	if err := insertRechargeVirtual(ctx, s.store.db, row); err != nil {
		return adminInternal("rechargeVirtual.add.insert", err)
	}
	resp := x1FormPost(gameServer, "/rechargeApi/virtualRecharge", map[string]string{
		"playerId":  strconv.FormatInt(playerID, 10),
		"productId": strconv.Itoa(int(productID)),
	})
	if resp != nil && resp.Code == 0 {
		row.Status = 1
	} else {
		row.Status = 2
	}
	if err := updateRechargeVirtualStatus(ctx, s.store.db, row.ID, row.Status); err != nil {
		return adminInternal("rechargeVirtual.add.update", err)
	}
	row.UpdateTime = time.Now().Truncate(time.Second)
	writeAdminOK(w, row.toJSON())
	return nil
}

// ---- RechargerTimer / RechargeTodayService.runInSchedule ----

func (s *Server) rechargeTimerLoop(stop <-chan struct{}) {
	timer := time.NewTimer(time.Second)
	defer timer.Stop()
	select {
	case <-stop:
		return
	case <-timer.C:
	}
	run := func() {
		ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
		defer cancel()
		s.runRechargeTodaySchedule(ctx)
	}
	run()
	ticker := time.NewTicker(time.Hour)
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

func (s *Server) runRechargeTodaySchedule(ctx context.Context) {
	defer func() {
		if r := recover(); r != nil {
			slog.Error("recharge timer panic", "panic", r)
		}
	}()
	rows, err := queryRechargeTodayAll(ctx, s.store.db)
	if err != nil {
		slog.Error("recharge timer: query recharge_today failed", "err", err)
		return
	}
	byChannel := make(map[int64][]*dbRechargeToday)
	for _, row := range rows {
		byChannel[row.ChannelID] = append(byChannel[row.ChannelID], row)
	}
	for channelID, list := range byChannel {
		dateSplit := make(map[string][]*dbRechargeToday)
		for _, row := range list {
			dateStr := formatMs(row.InsertTime.UnixMilli(), "20060102")
			dateSplit[dateStr] = append(dateSplit[dateStr], row)
		}
		for dateStr, group := range dateSplit {
			if err := updateRechargeOneDate(ctx, s.store.db, channelID, dateStr, group); err != nil {
				slog.Error("recharge timer: update recharge_one_date failed", "channelId", channelID, "dateStr", dateStr, "err", err)
				return
			}
		}
	}
	for _, row := range rows {
		if _, err := s.store.db.ExecContext(ctx, "DELETE FROM recharge_today WHERE id = ?", row.ID); err != nil {
			slog.Error("recharge timer: delete recharge_today failed", "err", err)
			return
		}
	}
	slog.Info("充值统计，已处理数据数量", "count", len(rows))
}
