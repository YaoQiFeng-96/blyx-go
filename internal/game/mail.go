package game

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strconv"
	"time"

	"google.golang.org/protobuf/proto"

	pb "github.com/YaoQiFeng-96/blyx-go/gen/pb"
	"github.com/YaoQiFeng-96/blyx-go/internal/bizerr"
	"github.com/YaoQiFeng-96/blyx-go/internal/design"
	"github.com/YaoQiFeng-96/blyx-go/internal/store"
)

// MailBelong values (Java MailBelong enum).
const (
	MailBelongEveryone = "EVERYONE" // 全服邮件
	MailBelongSomeone  = "SOMEONE"  // 特定玩家邮件
)

// MailTemplate values (Java module.mail.constant.MailTemplate).
const (
	MailTemplateSys                        int32 = 1
	MailTemplateTest                       int32 = 999
	MailTemplateForceChangeName            int32 = 200001
	MailTemplateEquipLimit                 int32 = 1200001
	MailTemplateTowerReward                int32 = 1800001
	MailTemplatePurgatoryRankFinish        int32 = 2600001
	MailTemplateVillageRankFinish          int32 = 2700001
	MailTemplateTongxingzhengExpiredReward int32 = 2100101
	MailTemplateTrainGodTokenExpiredReward int32 = 2100201
	MailTemplateSanqiHuyuGift              int32 = 3200001
	MailTemplateSanqiHuyuAsk               int32 = 3200002
	MailTemplateHuoBanZhanLiBang           int32 = 2100801
	MailTemplateZhuangBeiZhanLiBang        int32 = 2100901
	MailTemplateFaBaoZhanLiBang            int32 = 2101001
	MailTemplateArenaDaily                 int32 = 3800001
	MailTemplateArenaSeason                int32 = 3800002
)

// MailConstant.ID_TO_NICK: the only arg format rule the server converts.
const mailArgRulePlayer = "PLAYER"

// mailArgs mirrors org.gaming.prefab.mail.MailArgs (Object... args); nil
// means "no args" (Java null MailArgs: title/content args stay empty).
type mailArgs []string

// mailArgsOf formats the args like Java Object.toString() (ints/longs/strings).
func mailArgsOf(args ...any) mailArgs {
	out := make(mailArgs, len(args))
	for i, a := range args {
		out[i] = fmt.Sprint(a)
	}
	return out
}

// mailAttachment mirrors Java RewardThing as serialized by GsonUtil.toJson
// ({"item":1,"num":100}).
type mailAttachment struct {
	Item int32 `json:"item"`
	Num  int64 `json:"num"`
}

func parseMailAttachment(raw string) []design.Item {
	if raw == "" {
		return nil
	}
	var list []mailAttachment
	if err := json.Unmarshal([]byte(raw), &list); err != nil {
		return nil
	}
	out := make([]design.Item, 0, len(list))
	for _, a := range list {
		out = append(out, design.Item{Item: a.Item, Num: a.Num})
	}
	return out
}

func encodeMailAttachment(items []design.Item) string {
	list := make([]mailAttachment, 0, len(items))
	for _, it := range items {
		list = append(list, mailAttachment{Item: it.Item, Num: it.Num})
	}
	return encodeJSON(list, "[]")
}

// decodeMailStringList decodes a Gson List<String> column ("[]", "[\"a\"]").
func decodeMailStringList(raw string) []string {
	if raw == "" {
		return nil
	}
	var out []string
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		return nil
	}
	return out
}

// decodeMailInt64List decodes a Gson Set<Long>/List<Integer> column.
func decodeMailInt64List(raw string) []int64 {
	if raw == "" {
		return nil
	}
	var out []int64
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		return nil
	}
	return out
}

func containsInt64(list []int64, v int64) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

// convertMailArgs ports MailService.changerArgs: for each format rule (while
// rules and args remain) a "PLAYER" rule replaces the arg with that player's
// nick; every other rule ("SHOW", "ITEM", the CSV typo "PlAYER", ...) keeps
// the raw arg string.
func (s *Service) convertMailArgs(ctx context.Context, rules []string, args mailArgs) ([]string, error) {
	result := make([]string, 0, len(rules))
	for i := 0; i < len(rules) && i < len(args); i++ {
		if rules[i] == mailArgRulePlayer {
			playerID, err := strconv.ParseInt(args[i], 10, 64)
			if err != nil {
				return nil, err
			}
			p, err := s.players.GetByID(ctx, playerID)
			if err != nil {
				return nil, err
			}
			if p == nil {
				return nil, bizerr.New(bizerr.PlayerNotExist, fmt.Sprint(playerID))
			}
			result = append(result, p.Nick)
		} else {
			result = append(result, args[i])
		}
	}
	return result, nil
}

// mailTemplateOrNotFound ports MailCache.getOrThrow.
func (s *Service) mailTemplateOrNotFound(template int32) (*design.MailRow, error) {
	cfg := s.tables.Mail.Get(template)
	if cfg == nil {
		return nil, bizerr.New(bizerr.DesignNotFound)
	}
	return cfg, nil
}

// newMail ports MailAbstractService.newMail: builds an unsaved mail with the
// template's expiry (now + ExpireDay days), converted title/content args and
// attachment JSON ("" when attachments is nil, "[]" for an empty list).
func (s *Service) newMail(ctx context.Context, receiver int64, template int32, titleArgs, contentArgs mailArgs,
	attachments []design.Item, cause int32) (*store.Mail, error) {
	cfg, err := s.mailTemplateOrNotFound(template)
	if err != nil {
		return nil, err
	}
	m := &store.Mail{
		Receiver:        receiver,
		Template:        template,
		TitleArgsJSON:   "[]",
		ContentArgsJSON: "[]",
		GameCause:       cause,
		GameCauseText:   gameCauseText(cause),
		ExpireTime:      time.Now().AddDate(0, 0, int(cfg.ExpireDay)),
	}
	if titleArgs != nil {
		args, err := s.convertMailArgs(ctx, cfg.ServerTitleFormat, titleArgs)
		if err != nil {
			return nil, err
		}
		m.TitleArgsJSON = encodeJSON(args, "[]")
	}
	if contentArgs != nil {
		args, err := s.convertMailArgs(ctx, cfg.ServerContentFormat, contentArgs)
		if err != nil {
			return nil, err
		}
		m.ContentArgsJSON = encodeJSON(args, "[]")
	}
	if attachments != nil {
		m.Attachment = encodeMailAttachment(attachments)
	}
	return m, nil
}

// ---------- mail_player (MailPlayerService) ----------

// createMailPlayerRow ports PlayerOneToOneService.newWhenPlayerCreate for
// MailPlayerService.createWhenNull: read_time defaults to now, last_read_time
// stays 0 (the first getEntity's onGet fills it).
func (s *Service) createMailPlayerRow(ctx context.Context, pid int64) error {
	mp := &store.MailPlayer{Pid: pid, ReadTime: time.Now().Truncate(time.Second)}
	if err := s.mailPlayers.Insert(ctx, mp); err != nil {
		if !store.IsDuplicateKey(err) {
			return err
		}
	}
	return nil
}

// getMailPlayerEntity ports MailPlayerService.getEntity (OneToOneService):
// create the row when missing, then onGet fills last_read_time from read_time
// when it is still 0.
func (s *Service) getMailPlayerEntity(ctx context.Context, pid int64) (*store.MailPlayer, error) {
	mp, err := s.mailPlayers.Get(ctx, pid)
	if err != nil {
		return nil, err
	}
	if mp == nil {
		mp = &store.MailPlayer{Pid: pid, ReadTime: time.Now().Truncate(time.Second)}
		if err := s.mailPlayers.Insert(ctx, mp); err != nil {
			if !store.IsDuplicateKey(err) {
				return nil, err
			}
			mp, err = s.mailPlayers.Get(ctx, pid)
			if err != nil {
				return nil, err
			}
			if mp == nil {
				return nil, fmt.Errorf("mail_player row of %d missing after duplicate key", pid)
			}
		}
	}
	if mp.LastReadTime == 0 {
		rt := mp.ReadTime
		if rt.IsZero() {
			rt = time.Now()
		}
		mp.LastReadTime = int32(rt.Unix())
		if err := s.mailPlayers.Update(ctx, mp); err != nil {
			return nil, err
		}
	}
	return mp, nil
}

// ---------- system mail pool (MailPoolAbstractService / MailSystemService) ----------

// createMailPoolSystem ports MailPoolAbstractService.createMail: builds an
// unsaved mail_system row (title/content converted, expire now + ExpireDay,
// post_time = now).
func (s *Service) createMailPoolSystem(ctx context.Context, template int32, titleArgs, contentArgs mailArgs,
	belong string, receivers []int64, attachments []design.Item, cause int32, serverIDs []int32, fromID int64) (*store.MailSystem, error) {
	cfg, err := s.mailTemplateOrNotFound(template)
	if err != nil {
		return nil, err
	}
	if receivers == nil {
		receivers = []int64{}
	}
	if serverIDs == nil {
		serverIDs = []int32{}
	}
	pool := &store.MailSystem{
		Template:        template,
		Belong:          belong,
		ReceiversJSON:   encodeJSON(receivers, "[]"),
		ServerIDsJSON:   encodeJSON(serverIDs, "[]"),
		TitleArgsJSON:   "[]",
		ContentArgsJSON: "[]",
		GameCause:       cause,
		GameCauseText:   gameCauseText(cause),
		FromID:          fromID,
		PostTime:        int32(time.Now().Unix()),
		ExpireTime:      time.Now().AddDate(0, 0, int(cfg.ExpireDay)),
	}
	if titleArgs != nil {
		args, err := s.convertMailArgs(ctx, cfg.ServerTitleFormat, titleArgs)
		if err != nil {
			return nil, err
		}
		pool.TitleArgsJSON = encodeJSON(args, "[]")
	}
	if contentArgs != nil {
		args, err := s.convertMailArgs(ctx, cfg.ServerContentFormat, contentArgs)
		if err != nil {
			return nil, err
		}
		pool.ContentArgsJSON = encodeJSON(args, "[]")
	}
	if attachments != nil {
		pool.Attachment = encodeMailAttachment(attachments)
	}
	return pool, nil
}

// checkUnreadMails ports MailPoolAbstractService.checkUnreadMails: pick every
// pool mail that is not expired (expire_time > now), not yet pulled
// (post_time > watermark), addressed to this player (EVERYONE, or SOMEONE with
// the receiver listed) and satisfying customCondition (player.level >=
// pool.level). Returns the new player mails and the new watermark.
func (s *Service) checkUnreadMails(ctx context.Context, receiver int64, currLastReadTime int32) ([]*store.Mail, int32, error) {
	pools, err := s.mailSystems.ListAll(ctx)
	if err != nil {
		return nil, currLastReadTime, err
	}
	nowTime := time.Now().Unix()
	maxLastReadTime := currLastReadTime
	var mails []*store.Mail
	for _, pool := range pools {
		expireTime := pool.ExpireTime.Unix()
		if expireTime <= nowTime {
			continue
		}
		postTime := pool.PostTime
		if postTime <= currLastReadTime {
			continue
		}
		switch pool.Belong {
		case MailBelongEveryone:
		case MailBelongSomeone:
			if !containsInt64(decodeMailInt64List(pool.ReceiversJSON), receiver) {
				continue
			}
		default:
			continue
		}
		p, err := s.players.GetByID(ctx, receiver)
		if err != nil {
			return nil, currLastReadTime, err
		}
		if p == nil {
			return nil, currLastReadTime, bizerr.New(bizerr.PlayerNotExist, fmt.Sprint(receiver))
		}
		if p.Level < pool.Level {
			continue
		}
		cfg, err := s.mailTemplateOrNotFound(pool.Template)
		if err != nil {
			return nil, currLastReadTime, err
		}
		mails = append(mails, &store.Mail{
			Receiver:        receiver,
			Template:        pool.Template,
			TitleArgsJSON:   jsonOr(pool.TitleArgsJSON, "[]"),
			ContentArgsJSON: jsonOr(pool.ContentArgsJSON, "[]"),
			Attachment:      pool.Attachment,
			ExpireTime:      time.Now().AddDate(0, 0, int(cfg.ExpireDay)),
			GameCause:       pool.GameCause,
			GameCauseText:   pool.GameCauseText,
			FromPoolID:      pool.ID,
		})
		if postTime > maxLastReadTime {
			maxLastReadTime = postTime
		}
	}
	return mails, maxLastReadTime, nil
}

// pullMailFromSystem ports MailSystemService.pullMailFromSystem.
func (s *Service) pullMailFromSystem(ctx context.Context, playerID int64) ([]*store.Mail, error) {
	mp, err := s.getMailPlayerEntity(ctx, playerID)
	if err != nil {
		return nil, err
	}
	mails, lastReadTime, err := s.checkUnreadMails(ctx, playerID, mp.LastReadTime)
	if err != nil {
		return nil, err
	}
	if len(mails) == 0 {
		return nil, nil
	}
	mp.LastReadTime = lastReadTime
	mp.ReadTime = time.Unix(int64(lastReadTime), 0)
	if err := s.mailPlayers.Update(ctx, mp); err != nil {
		return nil, err
	}
	return mails, nil
}

// FixMailSystemPostTime ports MailSystemService.start(): pool rows whose
// post_time is still 0 get post_time = epochSecond(insert_time).
func (s *Service) FixMailSystemPostTime(ctx context.Context) error {
	pools, err := s.mailSystems.ListAll(ctx)
	if err != nil {
		return err
	}
	for _, pool := range pools {
		if pool.PostTime != 0 {
			continue
		}
		it := pool.InsertTime
		if it.IsZero() {
			it = time.Now()
		}
		pool.PostTime = int32(it.Unix())
		if err := s.mailSystems.UpdatePostTime(ctx, pool); err != nil {
			return err
		}
	}
	return nil
}

// saveMailSystem ports MailSystemService.saveMail: insert the pool row, then
// notify online targets (EVERYONE: all online players; SOMEONE: online
// receivers) by pulling their new system mails and pushing MailPushMessage.
func (s *Service) saveMailSystem(ctx context.Context, pool *store.MailSystem) error {
	if err := s.mailSystems.Insert(ctx, pool); err != nil {
		return err
	}
	if pool.Belong == MailBelongEveryone {
		if s.onlineLister != nil {
			for _, pid := range s.onlineLister() {
				s.checkMail(ctx, pid)
			}
		}
		return nil
	}
	for _, pid := range decodeMailInt64List(pool.ReceiversJSON) {
		if s.isPlayerOnline(pid) {
			s.checkMail(ctx, pid)
		}
	}
	return nil
}

// checkMail ports MailHandler.checkMail(SystemMailMessage): pull new system
// mails for the player and send them (insert + MailPushMessage when online).
func (s *Service) checkMail(ctx context.Context, playerID int64) {
	newMails, err := s.pullMailFromSystem(ctx, playerID)
	if err != nil {
		slog.Error("checkMail: pull system mails failed", "playerID", playerID, "err", err)
		return
	}
	if len(newMails) == 0 {
		return
	}
	if err := s.sendMails(ctx, newMails, NoticeNormal); err != nil {
		slog.Error("checkMail: send mails failed", "playerID", playerID, "err", err)
	}
}

// deleteMailSystem ports MailSystemService.delete.
func (s *Service) deleteMailSystem(ctx context.Context, id int64) error {
	return s.mailSystems.Delete(ctx, id)
}

// ---------- MailService ----------

// mails ports MailService.mails: pull new system mails into the mailbox, then
// list all player mails.
func (s *Service) mails(ctx context.Context, pid int64) ([]*store.Mail, error) {
	newMails, err := s.pullMailFromSystem(ctx, pid)
	if err != nil {
		return nil, err
	}
	if len(newMails) > 0 {
		for _, m := range newMails {
			if err := s.mailsRepo.Insert(ctx, m); err != nil {
				return nil, err
			}
		}
	}
	return s.mailsRepo.ListByReceiver(ctx, pid)
}

// getMail ports MailService.getMail.
func (s *Service) getMail(ctx context.Context, pid, mailID int64) (*store.Mail, error) {
	return s.mailsRepo.Get(ctx, pid, mailID)
}

// buildMailData ports MailService.build: PbMailData with attachment items and
// send_time = insert_time in milliseconds.
func (s *Service) buildMailData(m *store.Mail) *pb.PbMailData {
	data := &pb.PbMailData{
		Id:         m.ID,
		TemplateId: m.Template,
		Title:      decodeMailStringList(m.TitleArgsJSON),
		Content:    decodeMailStringList(m.ContentArgsJSON),
		Read:       m.Read,
		Receive:    m.Receive,
		SendTime:   m.InsertTime.UnixMilli(),
	}
	for _, it := range parseMailAttachment(m.Attachment) {
		data.Attachment = append(data.Attachment, &pb.PbItem{Item: it.Item, Num: it.Num})
	}
	return data
}

// sendMail ports MailService.sendMail(Mail, NoticeType): insert and push
// MailPushMessage unless notice is SLIENT.
func (s *Service) sendMail(ctx context.Context, m *store.Mail, notice int32) error {
	if err := s.mailsRepo.Insert(ctx, m); err != nil {
		return err
	}
	if notice != NoticeSilent {
		s.pushToPlayer(m.Receiver, &pb.MailPushMessage{Mails: []*pb.PbMailData{s.buildMailData(m)}})
	}
	return nil
}

// sendMails ports MailService.sendMail(List<Mail>, NoticeType): insert all,
// then push MailPushMessage to each online receiver unless notice is SLIENT.
func (s *Service) sendMails(ctx context.Context, mails []*store.Mail, notice int32) error {
	for _, m := range mails {
		if err := s.mailsRepo.Insert(ctx, m); err != nil {
			return err
		}
	}
	if notice != NoticeSilent {
		for _, m := range mails {
			if !s.isPlayerOnline(m.Receiver) {
				continue
			}
			s.pushToPlayer(m.Receiver, &pb.MailPushMessage{Mails: []*pb.PbMailData{s.buildMailData(m)}})
		}
	}
	return nil
}

// deleteMails ports MailService.delete: delete rows and write MailLog rows.
func (s *Service) deleteMails(ctx context.Context, mails []*store.Mail) error {
	if len(mails) == 0 {
		return nil
	}
	for _, m := range mails {
		if err := s.mailsRepo.Delete(ctx, m.ID); err != nil {
			return err
		}
	}
	s.writeMailLogs(ctx, mails)
	return nil
}

// writeMailLogs ports MailLogger.logOnDelete: one mail_log_YYYYMM row per
// deleted mail (owner_name = current nick of the receiver).
func (s *Service) writeMailLogs(ctx context.Context, mails []*store.Mail) {
	if s.mailLogs == nil || len(mails) == 0 {
		return
	}
	now := time.Now()
	logs := make([]store.MailLog, 0, len(mails))
	for _, m := range mails {
		ownerName := ""
		if p, err := s.players.GetByID(ctx, m.Receiver); err == nil && p != nil {
			ownerName = p.Nick
		}
		logs = append(logs, store.MailLog{
			OriMailID:     m.ID,
			OwnerID:       m.Receiver,
			OwnerName:     ownerName,
			Template:      m.Template,
			TitleArgs:     m.TitleArgsJSON,
			ContentArgs:   m.ContentArgsJSON,
			Attachment:    m.Attachment,
			Read:          m.Read,
			Receive:       m.Receive,
			ExpireTime:    m.ExpireTime,
			GameCause:     m.GameCause,
			GameCauseText: m.GameCauseText,
			FromPoolID:    m.FromPoolID,
			Time:          now,
		})
	}
	if err := s.mailLogs.Insert(ctx, logs); err != nil {
		slog.Error("mail log insert failed", "err", err)
	}
}

// ---------- handlers (MailHandler) ----------

// PushMail ports MailHandler.pushInfo (DETAIL priority): MailInfoResponse
// 600001 with every mail of the player.
func (s *Service) PushMail(ctx context.Context, playerID int64) (proto.Message, error) {
	mails, err := s.mails(ctx, playerID)
	if err != nil {
		return nil, err
	}
	resp := &pb.MailInfoResponse{}
	for _, m := range mails {
		resp.Mails = append(resp.Mails, s.buildMailData(m))
	}
	return resp, nil
}

// MailReceiveOne ports MailHandler.receiveOne (600002): claim one mail's
// attachment. Checks: mail exists (MAIL_NOT_EXIST + id), has an attachment
// (MAIL_NO_ATTACHMENT), not claimed yet (MAIL_RECEIVES), capacity via tryAdd
// (MAIL_CAPACITY_LIMIT); grants with NoticeType.TIPS and remark
// "<gameCause>:<gameCauseText>", then marks read+receive.
func (s *Service) MailReceiveOne(ctx context.Context, pid, mailID int64) (*pb.MailReceiveOneResponse, error) {
	m, err := s.getMail(ctx, pid, mailID)
	if err != nil {
		return nil, err
	}
	if m == nil {
		return nil, bizerr.New(bizerr.MailNotExist, fmt.Sprint(mailID))
	}
	if m.Attachment == "" {
		return nil, bizerr.New(bizerr.MailNoAttachment)
	}
	if m.Receive {
		return nil, bizerr.New(bizerr.MailReceives)
	}
	rewards := parseMailAttachment(m.Attachment)
	ok, err := s.ThingTryAdd(ctx, pid, rewards)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, bizerr.New(bizerr.MailCapacityLimit)
	}
	if _, err := s.ThingAddCause(ctx, pid, rewards, NoticeTips, GameCauseMailTakeReward,
		fmt.Sprintf("%d:%s", m.GameCause, m.GameCauseText)); err != nil {
		return nil, err
	}
	m.Read = true
	m.Receive = true
	if err := s.mailsRepo.Update(ctx, m); err != nil {
		return nil, err
	}
	return &pb.MailReceiveOneResponse{Id: m.ID, Receive: m.Receive}, nil
}

// MailReceiveBatch ports MailHandler.receiveBatch (600003): claim every
// unclaimed mail with an attachment, one by one; mails whose rewards do not
// fit (tryAdd false) are skipped and set has_full, others are marked
// read+receive, listed in ids, and their rewards granted silently (SLIENT);
// things merges all receipts.
func (s *Service) MailReceiveBatch(ctx context.Context, pid int64) (*pb.MailReceiveBatchResponse, error) {
	list, err := s.mails(ctx, pid)
	if err != nil {
		return nil, err
	}
	var collect []*store.Mail
	for _, m := range list {
		if m.Attachment != "" && !m.Receive {
			collect = append(collect, m)
		}
	}
	if len(collect) == 0 {
		return &pb.MailReceiveBatchResponse{}, nil
	}
	resp := &pb.MailReceiveBatchResponse{}
	var details []thingDetail
	for _, m := range collect {
		rewards := parseMailAttachment(m.Attachment)
		ok, err := s.ThingTryAdd(ctx, pid, rewards)
		if err != nil {
			return nil, err
		}
		if !ok {
			resp.HasFull = true
			continue
		}
		m.Read = true
		m.Receive = true
		if err := s.mailsRepo.Update(ctx, m); err != nil {
			return nil, err
		}
		resp.Ids = append(resp.Ids, m.ID)
		if len(rewards) > 0 {
			rcpt, err := s.ThingAddCause(ctx, pid, rewards, NoticeSilent, GameCauseMailTakeReward, "")
			if err != nil {
				return nil, err
			}
			details = append(details, rcpt.details...)
		}
	}
	for _, d := range details {
		resp.Things = append(resp.Things, &pb.PbThing{Identity: d.ThingID, Num: d.Num, Data: d.Extra})
	}
	return resp, nil
}

// MailRead ports MailHandler.read (600006): mark the mail read when it is not.
func (s *Service) MailRead(ctx context.Context, pid, mailID int64) (*pb.MailReadResponse, error) {
	m, err := s.getMail(ctx, pid, mailID)
	if err != nil {
		return nil, err
	}
	if m == nil {
		return nil, bizerr.New(bizerr.MailNotExist, fmt.Sprint(mailID))
	}
	if !m.Read {
		m.Read = true
		if err := s.mailsRepo.Update(ctx, m); err != nil {
			return nil, err
		}
	}
	return &pb.MailReadResponse{Id: m.ID, Read: m.Read}, nil
}

// MailDeleteOne ports MailHandler.deleteOne (600005): requires the mail to be
// read (MAIL_UNREAD) and without an unclaimed attachment (MAIL_NO_RECEIVES).
// (Java NPEs on a missing mail; Go returns MAIL_NOT_EXIST instead.)
func (s *Service) MailDeleteOne(ctx context.Context, pid, mailID int64) (*pb.MailDeleteOneResponse, error) {
	m, err := s.getMail(ctx, pid, mailID)
	if err != nil {
		return nil, err
	}
	if m == nil {
		return nil, bizerr.New(bizerr.MailNotExist, fmt.Sprint(mailID))
	}
	if !m.Read {
		return nil, bizerr.New(bizerr.MailUnread)
	}
	if m.Attachment != "" && !m.Receive {
		return nil, bizerr.New(bizerr.MailNoReceives)
	}
	if err := s.deleteMails(ctx, []*store.Mail{m}); err != nil {
		return nil, err
	}
	return &pb.MailDeleteOneResponse{Id: m.ID}, nil
}

// MailDeleteBatch ports MailHandler.deleteBatch (600004): delete every mail
// that is read and has no unclaimed attachment.
func (s *Service) MailDeleteBatch(ctx context.Context, pid int64) (*pb.MailDeleteBatchResponse, error) {
	list, err := s.mails(ctx, pid)
	if err != nil {
		return nil, err
	}
	var del []*store.Mail
	for _, m := range list {
		if !m.Read {
			continue
		}
		if m.Attachment != "" && !m.Receive {
			continue
		}
		del = append(del, m)
	}
	if err := s.deleteMails(ctx, del); err != nil {
		return nil, err
	}
	resp := &pb.MailDeleteBatchResponse{}
	for _, m := range del {
		resp.Ids = append(resp.Ids, m.ID)
	}
	return resp, nil
}
