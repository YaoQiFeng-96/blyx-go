package game

import (
	"context"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/YaoQiFeng-96/blyx-go/internal/design"
)

// GMItem is one item line in a GM give-item request.
type GMItem struct {
	Item int32 `json:"item"`
	Num  int64 `json:"num"`
}

// GMSendItemsRequest is the payload of /gmApi/sendItem.
type GMSendItemsRequest struct {
	PlayerID int64    `json:"playerId"`
	Items    []GMItem `json:"items"`
	Mail     bool     `json:"mail"`
	Title    string   `json:"title"`
	Content  string   `json:"content"`
}

// GMSendItems grants items to a player, either directly into the bag (online
// players also get the ThingChangeMessage push) or as a system mail attachment.
func (s *Service) GMSendItems(ctx context.Context, req GMSendItemsRequest) error {
	if req.PlayerID <= 0 {
		return fmt.Errorf("playerId 参数错误")
	}
	if len(req.Items) == 0 {
		return fmt.Errorf("请至少添加一个物品")
	}
	items := make([]design.Item, 0, len(req.Items))
	for _, it := range req.Items {
		if it.Item <= 0 {
			return fmt.Errorf("物品ID必须大于0")
		}
		if it.Num <= 0 {
			return fmt.Errorf("物品 %d 数量必须大于0", it.Item)
		}
		if s.tables.Item.Get(it.Item) == nil {
			return fmt.Errorf("物品ID %d 不存在", it.Item)
		}
		items = append(items, design.Item{Item: it.Item, Num: it.Num})
	}

	if req.Mail {
		title := strings.TrimSpace(req.Title)
		if title == "" {
			title = "GM 物品发放"
		}
		content := strings.TrimSpace(req.Content)
		if content == "" {
			content = "GM 发放物品，请查收附件"
		}
		rewards := make([]MailAttachment, 0, len(items))
		for _, it := range items {
			rewards = append(rewards, MailAttachment{Item: it.Item, Num: it.Num})
		}
		pids := strconv.FormatInt(req.PlayerID, 10)
		mailID := time.Now().UnixNano()
		code, msg := s.SendMailSystem(ctx, MailToGameServer{
			ID:          mailID,
			Title:       &title,
			Content:     &content,
			Rewards:     rewards,
			Type:        2, // SOMEONE
			Pids:        &pids,
			PlayerLevel: 0,
		})
		if code != 0 {
			return fmt.Errorf("发送邮件失败: %s", msg)
		}
		slog.Info("GM 邮件发放物品", "playerId", req.PlayerID, "items", items)
		return nil
	}

	unlock := s.lockPlayer(req.PlayerID)
	defer unlock()
	p, err := s.players.GetByID(ctx, req.PlayerID)
	if err != nil {
		return err
	}
	if p == nil {
		return fmt.Errorf("玩家 %d 不存在", req.PlayerID)
	}
	if _, err := s.ThingAddCause(ctx, req.PlayerID, items, NoticeNormal, GameCauseGodFinger, "GM发放"); err != nil {
		return err
	}
	slog.Info("GM 直接发放物品", "playerId", req.PlayerID, "nick", p.Nick, "items", items)
	return nil
}
