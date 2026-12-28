package game

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/YaoQiFeng-96/blyx-go/internal/design"
	"github.com/YaoQiFeng-96/blyx-go/internal/store"
)

// MailApi repeat code (pojo ServerResponseCode.MAIL_REPEAT).
const MailSystemRepeatCode int32 = 600001

// MailAttachment is pojo.xiugou.x1.pojo.module.mail.MailAttachment.
type MailAttachment struct {
	Item int32  `json:"item"`
	Name string `json:"name,omitempty"`
	Num  int64  `json:"num"`
}

// MailToGameServer mirrors pojo.xiugou.x1.pojo.module.mail.MailToGameServer.
type MailToGameServer struct {
	ID          int64            `json:"id"`
	Title       *string          `json:"title,omitempty"`
	Content     *string          `json:"content,omitempty"`
	Rewards     []MailAttachment `json:"rewards"`
	Type        int32            `json:"type"`
	Pids        *string          `json:"pids,omitempty"`
	PlayerLevel int32            `json:"playerLevel"`
}

// MailTable mirrors pojo.xiugou.x1.pojo.module.mail.MailTable.
type MailTable struct {
	Datas []MailData `json:"datas"`
}

// MailData mirrors MailTable.MailData.
type MailData struct {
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

// SendMailSystem ports MailApi.sendMailSystem: returns the ServerResponse code
// and message. 600001 when the backstage mail id was already processed; 0 on
// success; 1 with the error message on failure.
func (s *Service) SendMailSystem(ctx context.Context, in MailToGameServer) (int32, string) {
	exists, err := s.mailSystemRslts.Exists(ctx, in.ID)
	if err != nil {
		return 1, err.Error()
	}
	if exists {
		return MailSystemRepeatCode, "系统邮件重复发送"
	}
	belong := MailBelongSomeone
	if in.Type == 1 {
		belong = MailBelongEveryone
	}
	rewards := make([]design.Item, 0, len(in.Rewards))
	for _, a := range in.Rewards {
		rewards = append(rewards, design.Item{Item: a.Item, Num: a.Num})
	}
	receivers := make([]int64, 0)
	if in.Pids != nil && *in.Pids != "" {
		parts := strings.Split(*in.Pids, ";")
		// Java String.split discards trailing empty strings.
		for len(parts) > 0 && parts[len(parts)-1] == "" {
			parts = parts[:len(parts)-1]
		}
		for _, part := range parts {
			pid, err := strconv.ParseInt(part, 10, 64)
			if err != nil {
				return 1, err.Error()
			}
			if !containsInt64(receivers, pid) {
				receivers = append(receivers, pid)
			}
		}
	}
	if err := s.mailSystemRslts.Insert(ctx, in.ID); err != nil {
		return 1, err.Error()
	}
	title := ""
	if in.Title != nil {
		title = *in.Title
	}
	content := ""
	if in.Content != nil {
		content = *in.Content
	}
	pool, err := s.createMailPoolSystem(ctx, MailTemplateSys, mailArgs{title}, mailArgs{content},
		belong, receivers, rewards, GameCauseMailSys, []int32{int32(s.cfg.GameServerID)}, in.ID)
	if err != nil {
		return 1, err.Error()
	}
	pool.Level = in.PlayerLevel
	if err := s.saveMailSystem(ctx, pool); err != nil {
		return 1, err.Error()
	}
	return 0, "SUCCESS"
}

// DeleteMailSystem ports MailApi.deleteMailSystem.
func (s *Service) DeleteMailSystem(ctx context.Context, mailSystemID int64) error {
	pool, err := s.mailSystems.Get(ctx, mailSystemID)
	if err != nil {
		return err
	}
	if pool != nil {
		return s.deleteMailSystem(ctx, mailSystemID)
	}
	return nil
}

// QueryPlayerMails ports MailApi.queryPlayerMails: returns the JSON text of
// MailTable (stored in ServerResponse.data).
func (s *Service) QueryPlayerMails(ctx context.Context, playerID int64) (string, error) {
	player, err := s.players.GetByID(ctx, playerID)
	if err != nil {
		return "", err
	}
	if player == nil {
		return "", fmt.Errorf("玩家%d不存在", playerID)
	}
	mails, err := s.mails(ctx, playerID)
	if err != nil {
		return "", err
	}
	table := MailTable{Datas: make([]MailData, 0, len(mails))}
	for _, m := range mails {
		titleArgs := decodeMailStringList(m.TitleArgsJSON)
		if titleArgs == nil {
			titleArgs = make([]string, 0)
		}
		contentArgs := decodeMailStringList(m.ContentArgsJSON)
		if contentArgs == nil {
			contentArgs = make([]string, 0)
		}
		expire := ""
		if !m.ExpireTime.IsZero() {
			expire = m.ExpireTime.Format("2006-01-02 15:04:05")
		}
		table.Datas = append(table.Datas, MailData{
			ID:            m.ID,
			Receiver:      m.Receiver,
			Template:      m.Template,
			TitleArgs:     titleArgs,
			ContentArgs:   contentArgs,
			Attachment:    m.Attachment,
			Read:          m.Read,
			Receive:       m.Receive,
			ExpireTime:    expire,
			GameCause:     m.GameCause,
			GameCauseText: m.GameCauseText,
			FromPoolID:    m.FromPoolID,
			ChannelID:     int64(player.CreateChannel),
		})
	}
	b, err := json.Marshal(table)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// DeletePlayerMail ports MailApi.deletePlayerMail.
func (s *Service) DeletePlayerMail(ctx context.Context, playerID, mailID int64) error {
	m, err := s.getMail(ctx, playerID, mailID)
	if err != nil {
		return err
	}
	if m != nil {
		return s.deleteMails(ctx, []*store.Mail{m})
	}
	return nil
}
