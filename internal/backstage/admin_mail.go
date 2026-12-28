package backstage

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// TipsCode codes used by the mail backstage modules (x1-backstage TipsCode).
const (
	tipsPostNoResponse      int32 = 100001
	tipsPostFail            int32 = 100002
	tipsMailMiss            int32 = 300001
	tipsMailHasCheck        int32 = 300002
	tipsMailEditNeedCreator int32 = 300003
	tipsMailNotCheckPass    int32 = 300004
	tipsMailResendChecker   int32 = 300005
	tipsMailDeletePlayerErr int32 = 300006
	tipsMailItemMiss        int32 = 300007
	tipsMailDeleteAfterPass int32 = 300008
	tipsMailServerEmpty     int32 = 300009
	tipsPlayerNotExist      int32 = 400001
	tipsChannelGameServer   int32 = 200010
)

func registerAdminMail(s *Server) {
	// MailSystemController
	s.registerAdminRoute("/mail/data.auth", "MailSystemController", s.handleMailData)
	s.registerAdminRoute("/mail/save.authw", "MailSystemController", s.handleMailSave)
	s.registerAdminRoute("/mail/checkPass.authw", "MailSystemController", s.handleMailCheckPass)
	s.registerAdminRoute("/mail/checkNotPass.authw", "MailSystemController", s.handleMailCheckNotPass)
	s.registerAdminRoute("/mail/resend.auth", "MailSystemController", s.handleMailResend)
	s.registerAdminRoute("/mail/delete.authw", "MailSystemController", s.handleMailDelete)
	s.registerAdminRoute("/mail/mailResult.auth", "MailSystemController", s.handleMailResult)

	// PlayerMailController
	s.registerAdminRoute("/playerMail/data.auth", "PlayerMailController", s.handlePlayerMailData)
	s.registerAdminRoute("/playerMail/delete.authw", "PlayerMailController", s.handlePlayerMailDelete)
}

// ---- MailSystemController ----

func (s *Server) handleMailData(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	count, rows, err := queryMailSystemsPage(ctx, s.store.db, formInt(form, "page"), formInt(form, "limit"))
	if err != nil {
		return adminInternal("mail.data", err)
	}
	out := make([]mailSystemVoJSON, 0, len(rows))
	for _, m := range rows {
		out = append(out, m.toVoJSON())
	}
	writeAdminOK(w, pageDataJSON{Count: count, Data: out})
	return nil
}

func (s *Server) handleMailSave(w http.ResponseWriter, r *http.Request, form url.Values, sess *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	serverUids := parseFormInt32List(form, "serverUids")
	// Java Set<Integer> deduplicates.
	uniq := make([]int32, 0, len(serverUids))
	for _, uid := range serverUids {
		uniq = appendUniqueInt32(uniq, uid)
	}
	if len(uniq) == 0 {
		return adminErr(tipsMailServerEmpty, "服务器列表不能为空")
	}
	id := formInt64(form, "id")
	var mail *dbMailSystem
	var err error
	if id <= 0 {
		curr, aerr := s.adminCurrUser(ctx, sess)
		if aerr != nil {
			return aerr
		}
		mail = &dbMailSystem{
			UserID:           curr.ID,
			UserName:         nsFromStr(curr.Name),
			Rewards:          make([]mailAttachmentJSON, 0),
			ServerUids:       make([]int32, 0),
			SendServerUids:   make([]int32, 0),
			DeleteServerUids: make([]int32, 0),
		}
		if aerr := s.formatMail(ctx, sess, mail, form, uniq); aerr != nil {
			return aerr
		}
		if err = insertMailSystem(ctx, s.store.db, mail); err != nil {
			return adminInternal("mail.save.insert", err)
		}
	} else {
		mail, err = getMailSystem(ctx, s.store.db, id)
		if err != nil {
			return adminInternal("mail.save.get", err)
		}
		if mail == nil {
			return adminErr(tipsMailMiss, "未找到ID为%s的系统邮件", id)
		}
		if mail.Status != 0 {
			return adminErr(tipsMailHasCheck, "系统邮件%s已经审核，无法修改", id)
		}
		if mail.UserID != sess.UserID {
			return adminErr(tipsMailEditNeedCreator, "系统邮件只能由创建人修改")
		}
		if aerr := s.formatMail(ctx, sess, mail, form, uniq); aerr != nil {
			return aerr
		}
		if err = updateMailSystem(ctx, s.store.db, mail); err != nil {
			return adminInternal("mail.save.update", err)
		}
	}
	writeAdminOK(w, mail.toEntityJSON())
	return nil
}

func (s *Server) formatMail(ctx context.Context, sess *adminSession, mail *dbMailSystem, form url.Values, serverUids []int32) *adminError {
	currChannel, aerr := s.currChannel(sess.UserID)
	if aerr != nil {
		return aerr
	}
	relations, err := listChannelServersByChannel(ctx, s.store.db, currChannel)
	if err != nil {
		return adminInternal("mail.save.relations", err)
	}
	serverSet := make(map[int32]bool, len(relations))
	for _, rel := range relations {
		sv, err := getServerByID(ctx, s.store.db, rel.ServerUID)
		if err != nil {
			return adminInternal("mail.save.server", err)
		}
		if sv != nil {
			serverSet[sv.ID] = true
		}
	}
	mail.Title = nsFromPtr(paramStringPtr(form, "title"))
	mail.Content = nsFromPtr(paramStringPtr(form, "content"))
	if _, ok := form["rewards"]; ok {
		raw := formString(form, "rewards")
		list := make([]mailAttachmentJSON, 0)
		if strings.TrimSpace(raw) != "" {
			if err := json.Unmarshal([]byte(raw), &list); err != nil {
				return adminInternal("mail.save.rewards", err)
			}
		}
		if len(list) > 0 {
			itemNames, err := listItemCfgNames(ctx, s.store.db)
			if err != nil {
				return adminInternal("mail.save.itemCfg", err)
			}
			out := make([]mailAttachmentJSON, 0, len(list))
			for _, att := range list {
				name, exists := itemNames[att.Item]
				if !exists {
					return adminErr(tipsMailItemMiss, "邮件附件未找到道具%s，请更新道具配置", att.Item)
				}
				att.Name = name
				out = append(out, att)
			}
			mail.Rewards = out
		} else {
			mail.Rewards = make([]mailAttachmentJSON, 0)
		}
	}
	if mail.Rewards == nil {
		mail.Rewards = make([]mailAttachmentJSON, 0)
	}
	mail.Type = int32(formInt(form, "type"))
	if form["serverUids"] != nil || form["serverUids[]"] != nil {
		out := make([]int32, 0, len(serverUids))
		for _, uid := range serverUids {
			if !serverSet[uid] {
				return adminErr(tipsChannelGameServer, "渠道%s下未找到服务器UID%s", currChannel, uid)
			}
			out = appendUniqueInt32(out, uid)
		}
		mail.ServerUids = sortInt32s(out)
	}
	if _, ok := form["pids"]; ok {
		mail.Pids = nsFromPtr(paramStringPtr(form, "pids"))
	}
	mail.PlayerLevel = int32(formInt(form, "playerLevel"))
	return nil
}

func (s *Server) handleMailCheckPass(w http.ResponseWriter, r *http.Request, form url.Values, sess *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	ids := parseFormInt64List(form, "ids")
	mails := make([]*dbMailSystem, 0, len(ids))
	for _, id := range ids {
		mail, err := getMailSystem(ctx, s.store.db, id)
		if err != nil {
			return adminInternal("mail.checkPass.get", err)
		}
		if mail == nil {
			return adminErr(tipsMailMiss, "未找到ID为%s的系统邮件", id)
		}
		if mail.Status != 0 {
			return adminErr(tipsMailHasCheck, "系统邮件%s已经审核，无法修改", id)
		}
		mails = append(mails, mail)
	}
	curr, aerr := s.adminCurrUser(ctx, sess)
	if aerr != nil {
		return aerr
	}
	for _, mail := range mails {
		mail.Status = 1
		mail.CheckUserID = curr.ID
		mail.CheckUserName = nsFromStr(curr.Name)
	}
	for _, mail := range mails {
		if err := updateMailSystem(ctx, s.store.db, mail); err != nil {
			return adminInternal("mail.checkPass.update", err)
		}
	}
	for _, mail := range mails {
		s.enqueueMail(mail)
	}
	out := &mailCheckJSON{Mails: make([]mailSystemEntityJSON, 0, len(mails))}
	for _, mail := range mails {
		out.Mails = append(out.Mails, mail.toEntityJSON())
	}
	writeAdminOK(w, out)
	return nil
}

type mailCheckJSON struct {
	Mails []mailSystemEntityJSON `json:"mails"`
}

func (s *Server) handleMailCheckNotPass(w http.ResponseWriter, r *http.Request, form url.Values, sess *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	ids := parseFormInt64List(form, "ids")
	mails := make([]*dbMailSystem, 0, len(ids))
	for _, id := range ids {
		mail, err := getMailSystem(ctx, s.store.db, id)
		if err != nil {
			return adminInternal("mail.checkNotPass.get", err)
		}
		if mail == nil {
			return adminErr(tipsMailMiss, "未找到ID为%s的系统邮件", id)
		}
		if mail.Status != 0 {
			return adminErr(tipsMailHasCheck, "系统邮件%s已经审核，无法修改", id)
		}
		mails = append(mails, mail)
	}
	curr, aerr := s.adminCurrUser(ctx, sess)
	if aerr != nil {
		return aerr
	}
	for _, mail := range mails {
		mail.Status = 2
		mail.CheckUserID = curr.ID
		mail.CheckUserName = nsFromStr(curr.Name)
	}
	for _, mail := range mails {
		if err := updateMailSystem(ctx, s.store.db, mail); err != nil {
			return adminInternal("mail.checkNotPass.update", err)
		}
	}
	out := &mailCheckJSON{Mails: make([]mailSystemEntityJSON, 0, len(mails))}
	for _, mail := range mails {
		out.Mails = append(out.Mails, mail.toEntityJSON())
	}
	writeAdminOK(w, out)
	return nil
}

func (s *Server) handleMailResend(w http.ResponseWriter, r *http.Request, form url.Values, sess *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	id := formInt64(form, "id")
	mail, err := getMailSystem(ctx, s.store.db, id)
	if err != nil {
		return adminInternal("mail.resend.get", err)
	}
	if mail == nil {
		return adminErr(tipsMailMiss, "未找到ID为%s的系统邮件", id)
	}
	if mail.Status != 1 {
		return adminErr(tipsMailNotCheckPass, "该系统邮件还没有审核通过")
	}
	if mail.CheckUserID != sess.UserID {
		return adminErr(tipsMailResendChecker, "只有审核员才能对该系统邮件进行重发")
	}
	s.enqueueMail(mail)
	writeAdminOK(w, nil)
	return nil
}

func (s *Server) handleMailDelete(w http.ResponseWriter, r *http.Request, form url.Values, sess *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	id := formInt64(form, "id")
	mail, err := getMailSystem(ctx, s.store.db, id)
	if err != nil {
		return adminInternal("mail.delete.get", err)
	}
	if mail == nil {
		return adminErr(tipsMailMiss, "未找到ID为%s的系统邮件", id)
	}
	if mail.CheckUserID != sess.UserID {
		return adminErr(tipsMailResendChecker, "只有审核员才能对该系统邮件进行重发")
	}
	if mail.Status != 1 {
		return adminErr(tipsMailDeleteAfterPass, "审核通过的系统邮件才有必要通知删除")
	}
	mail.Status = 3
	if err := updateMailSystem(ctx, s.store.db, mail); err != nil {
		return adminInternal("mail.delete.update", err)
	}
	s.enqueueMail(mail)
	writeAdminOK(w, nil)
	return nil
}

func (s *Server) handleMailResult(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	id := formInt64(form, "id")
	if id == 0 {
		writeAdminOK(w, pageDataJSON{Count: 0, Data: make([]mailSystemResultJSON, 0)})
		return nil
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	rows, err := listMailSystemResultsByMail(ctx, s.store.db, id)
	if err != nil {
		return adminInternal("mail.mailResult", err)
	}
	out := make([]mailSystemResultJSON, 0, len(rows))
	for _, row := range rows {
		out = append(out, row.toJSON())
	}
	writeAdminOK(w, pageDataJSON{Count: int64(len(out)), Data: out})
	return nil
}

// ---- PlayerMailController ----

type mailTableJSON struct {
	Datas []gameMailDataJSON `json:"datas"`
}

type gameMailDataJSON struct {
	ID            int64    `json:"id"`
	Receiver      int64    `json:"receiver"`
	Template      int32    `json:"template"`
	TitleArgs     []string `json:"titleArgs"`
	ContentArgs   []string `json:"contentArgs"`
	Attachment    string   `json:"attachment"`
	Read          bool     `json:"read"`
	Receive       bool     `json:"receive"`
	ExpireTime    string   `json:"expireTime"`
	GameCause     int32    `json:"gameCause"`
	GameCauseText string   `json:"gameCauseText"`
	FromPoolID    int64    `json:"fromPoolId"`
	ChannelID     int64    `json:"channelId"`
}

func (s *Server) handlePlayerMailData(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	playerID := formInt64(form, "playerId")
	player, err := getBackstagePlayerByID(ctx, s.store.db, playerID)
	if err != nil {
		return adminInternal("playerMail.data.player", err)
	}
	if player == nil {
		return adminErr(tipsPlayerNotExist, "未找到玩家%s", playerID)
	}
	sv, err := getServerByPlatformAndServer(ctx, s.store.db, player.PlatformID, player.ServerID)
	if err != nil {
		return adminInternal("playerMail.data.server", err)
	}
	if sv == nil {
		return adminInternal("playerMail.data.server", fmt.Errorf("game server not found platform=%d server=%d", player.PlatformID, player.ServerID))
	}
	resp := x1FormPost(sv, "/mailApi/queryPlayerMails", map[string]string{
		"playerId": strconv.FormatInt(playerID, 10),
	})
	if resp == nil {
		return adminInternal("playerMail.data.simplePost", fmt.Errorf("no response from %s", "/mailApi/queryPlayerMails"))
	}
	if resp.Code != 0 {
		return adminInternal("playerMail.data.simplePost", fmt.Errorf("code=%d message=%s", resp.Code, resp.Message))
	}
	table := mailTableJSON{}
	if strings.TrimSpace(resp.Data) != "" && resp.Data != "null" {
		if err := json.Unmarshal([]byte(resp.Data), &table); err != nil {
			return adminInternal("playerMail.data.parse", err)
		}
	}
	if table.Datas == nil {
		table.Datas = make([]gameMailDataJSON, 0)
	}
	for i := range table.Datas {
		if table.Datas[i].TitleArgs == nil {
			table.Datas[i].TitleArgs = make([]string, 0)
		}
		if table.Datas[i].ContentArgs == nil {
			table.Datas[i].ContentArgs = make([]string, 0)
		}
	}
	writeAdminOK(w, pageDataJSON{Count: int64(len(table.Datas)), Data: table.Datas})
	return nil
}

func (s *Server) handlePlayerMailDelete(w http.ResponseWriter, r *http.Request, form url.Values, _ *adminSession) *adminError {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	playerID := formInt64(form, "playerId")
	mailID := formInt64(form, "mailId")
	player, err := getBackstagePlayerByID(ctx, s.store.db, playerID)
	if err != nil {
		return adminInternal("playerMail.delete.player", err)
	}
	if player == nil {
		return adminErr(tipsPlayerNotExist, "未找到玩家%s", playerID)
	}
	sv, err := getServerByPlatformAndServer(ctx, s.store.db, player.PlatformID, player.ServerID)
	if err != nil {
		return adminInternal("playerMail.delete.server", err)
	}
	if sv == nil {
		return adminErr(tipsMailDeletePlayerErr, "删除玩家邮件出现异常")
	}
	resp := x1FormPost(sv, "/mailApi/deletePlayerMail", map[string]string{
		"playerId": strconv.FormatInt(playerID, 10),
		"mailId":   strconv.FormatInt(mailID, 10),
	})
	if resp == nil || resp.Code != 0 {
		return adminErr(tipsMailDeletePlayerErr, "删除玩家邮件出现异常")
	}
	writeAdminOK(w, nil)
	return nil
}

// ---- MailSystemTimer / sending queue ----

// mailToGameServerJSON mirrors pojo MailToGameServer (Gson omits nulls).
type mailToGameServerJSON struct {
	ID          int64                `json:"id"`
	Title       *string              `json:"title,omitempty"`
	Content     *string              `json:"content,omitempty"`
	Rewards     []mailAttachmentJSON `json:"rewards"`
	Type        int32                `json:"type"`
	Pids        *string              `json:"pids,omitempty"`
	PlayerLevel int32                `json:"playerLevel"`
}

func (s *Server) enqueueMail(m *dbMailSystem) {
	s.mailQueueMu.Lock()
	defer s.mailQueueMu.Unlock()
	s.mailQueue = append(s.mailQueue, m)
}

func (s *Server) pollMail() *dbMailSystem {
	s.mailQueueMu.Lock()
	defer s.mailQueueMu.Unlock()
	if len(s.mailQueue) == 0 {
		return nil
	}
	m := s.mailQueue[0]
	s.mailQueue = s.mailQueue[1:]
	return m
}

func (s *Server) mailTimerLoop(stop <-chan struct{}) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-stop:
			return
		case <-ticker.C:
			s.RunMailScheduleOnce()
		}
	}
}

// RunMailScheduleOnce ports MailSystemService.runInSchedule: process at most
// one queued mail per call.
func (s *Server) RunMailScheduleOnce() {
	mail := s.pollMail()
	if mail == nil {
		return
	}
	switch mail.Status {
	case 1:
		s.tellSendMail(mail)
	case 3:
		s.tellDeleteMail(mail)
	}
}

func (s *Server) tellSendMail(mail *dbMailSystem) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	defer func() {
		if err := updateMailSystem(ctx, s.store.db, mail); err != nil {
			slog.Error("mail: update after send failed", "id", mail.ID, "err", err)
		}
	}()
	to := mailToGameServerJSON{
		ID:          mail.ID,
		Title:       nsPtr(mail.Title),
		Content:     nsPtr(mail.Content),
		Rewards:     mail.Rewards,
		Type:        mail.Type,
		Pids:        nsPtr(mail.Pids),
		PlayerLevel: mail.PlayerLevel,
	}
	if to.Rewards == nil {
		to.Rewards = make([]mailAttachmentJSON, 0)
	}
	slog.Info(fmt.Sprintf("正在将邮件%d发向各服务器", mail.ID))
	for _, serverUid := range mail.ServerUids {
		if containsInt32(mail.SendServerUids, serverUid) {
			continue
		}
		result := &dbMailSystemResult{
			MailID:    mail.ID,
			ServerUID: int64(serverUid),
			TypeText:  nsFromStr("发送邮件"),
		}
		sv, err := getServerByID(ctx, s.store.db, serverUid)
		if err != nil {
			slog.Error("mail: get server failed", "serverUid", serverUid, "err", err)
			return
		}
		if sv == nil {
			result.Message = nsFromStr("通过唯一ID" + strconv.FormatInt(int64(serverUid), 10) + "未找到服务器")
			result.Status = 2
		} else {
			result.ServerID = sv.ServerID
			result.ServerName = nsFromStr(sv.Name)
			resp := x1JsonPost(sv, "/mailApi/sendMailSystem", to)
			if resp == nil {
				result.Status = 2
				result.Message = nsFromStr("未收到游戏服" + strconv.FormatInt(int64(serverUid), 10) + "的响应")
			} else {
				result.Message = nsFromStr(resp.Message)
				if resp.Code == 0 {
					result.Status = 1
					mail.SendServerUids = appendUniqueInt32(mail.SendServerUids, serverUid)
				} else {
					result.Status = 2
				}
			}
		}
		if err := insertMailSystemResult(ctx, s.store.db, result); err != nil {
			slog.Error("mail: insert result failed", "mailId", mail.ID, "err", err)
			return
		}
	}
}

func (s *Server) tellDeleteMail(mail *dbMailSystem) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	defer func() {
		if err := updateMailSystem(ctx, s.store.db, mail); err != nil {
			slog.Error("mail: update after delete failed", "id", mail.ID, "err", err)
		}
	}()
	for _, serverUid := range mail.ServerUids {
		if containsInt32(mail.DeleteServerUids, serverUid) {
			continue
		}
		result := &dbMailSystemResult{
			MailID:    mail.ID,
			ServerUID: int64(serverUid),
			TypeText:  nsFromStr("删除邮件"),
		}
		sv, err := getServerByID(ctx, s.store.db, serverUid)
		if err != nil {
			slog.Error("mail: get server failed", "serverUid", serverUid, "err", err)
			return
		}
		if sv == nil {
			result.Message = nsFromStr("通过唯一ID" + strconv.FormatInt(int64(serverUid), 10) + "未找到服务器")
		} else {
			result.ServerID = sv.ServerID
			result.ServerName = nsFromStr(sv.Name)
			resp := x1FormPost(sv, "/mailApi/deleteMailSystem", map[string]string{
				"mailSystemId": strconv.FormatInt(mail.ID, 10),
			})
			if resp == nil {
				result.Message = nsFromStr("请求服务器返回null")
			} else {
				result.Message = nsFromStr(resp.Message)
				if resp.Code == 0 {
					mail.DeleteServerUids = appendUniqueInt32(mail.DeleteServerUids, serverUid)
				}
			}
		}
		if err := insertMailSystemResult(ctx, s.store.db, result); err != nil {
			slog.Error("mail: insert result failed", "mailId", mail.ID, "err", err)
			return
		}
	}
}

// x1JsonPost mirrors X1HttpUtil.jsonPost: POST JSON body, parse ServerResponse,
// return nil on any transport/parse error (logged).
func x1JsonPost(sv *dbServer, path string, payload any) *serverResponse {
	httpURL := "http://" + sv.InternalIP + ":" + strconv.FormatInt(int64(sv.HTTPPort), 10) + path
	body, err := json.Marshal(payload)
	if err != nil {
		slog.Error("请求"+httpURL+"发生异常", "err", err)
		return nil
	}
	req, err := http.NewRequest(http.MethodPost, httpURL, bytes.NewReader(body))
	if err != nil {
		slog.Error("请求"+httpURL+"发生异常", "err", err)
		return nil
	}
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		slog.Error("请求"+httpURL+"发生异常", "err", err)
		return nil
	}
	defer resp.Body.Close()
	respBody, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		slog.Error("请求"+httpURL+"发生异常", "err", err)
		return nil
	}
	var out serverResponse
	if err := json.Unmarshal(respBody, &out); err != nil {
		slog.Error("请求"+httpURL+"发生异常", "err", err)
		return nil
	}
	return &out
}
