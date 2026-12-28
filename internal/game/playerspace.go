package game

import (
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

	"github.com/YaoQiFeng-96/blyx-go/internal/bizerr"
)

// GameApi.canUseCode (x1-pojo GameApi).
const gameAPICanUseCode = "/api/canUseCode"

// giftCodeResponse mirrors pojo GiftCodeResponse.
type giftCodeResponse struct {
	GiftConfigID int32 `json:"giftConfigId"`
	TipsCode     int32 `json:"tipsCode"`
}

var backstageFormClient = &http.Client{Timeout: 10 * time.Second}

// GiftCodeUse ports PlayerSpaceHandler.useCode:
//  1. POST the code to the backstage /api/canUseCode form endpoint (channelId,
//     code, playerId, playerName); any transport/HTTP error is CODE_UNUSABLE.
//  2. Map backstage tipsCode 1/2/3 to CODE_NOT_FOUND / CODE_USED /
//     CODE_USE_SAME_TYPE.
//  3. Check the GiftCode design row exists and now is within
//     [startTime, endTime] (inclusive, yyyy-MM-dd local midnight) else
//     CODE_EXPIRE.
//  4. Grant rewards via ThingService.add(..., NORMAL, GIFTCODE_USE).
func (s *Service) GiftCodeUse(ctx context.Context, pid int64, code string) error {
	p, err := s.players.GetByID(ctx, pid)
	if err != nil {
		return err
	}
	if p == nil {
		return bizerr.New(bizerr.PlayerNotExist, fmt.Sprint(pid))
	}
	form := url.Values{}
	form.Set("channelId", strconv.Itoa(int(p.CreateChannel)))
	form.Set("code", code)
	form.Set("playerId", strconv.FormatInt(p.ID, 10))
	form.Set("playerName", p.Nick)
	body, ok := s.backstageFormPost(ctx, gameAPICanUseCode, form)
	if !ok {
		return bizerr.New(bizerr.CodeUnusable)
	}
	if strings.TrimSpace(body) == "null" {
		return bizerr.New(bizerr.RequestFailed)
	}
	var data giftCodeResponse
	if err := json.Unmarshal([]byte(body), &data); err != nil {
		slog.Warn("gift code: parse backstage response failed", "pid", pid, "body", body, "err", err)
		return bizerr.New(bizerr.RequestFailed)
	}
	switch data.TipsCode {
	case 1:
		return bizerr.New(bizerr.CodeNotFound)
	case 2:
		return bizerr.New(bizerr.CodeUsed)
	case 3:
		return bizerr.New(bizerr.CodeUseSameType)
	}
	cfg := s.tables.GiftCode.Get(data.GiftConfigID)
	if cfg == nil {
		return bizerr.New(bizerr.DesignNotFound)
	}
	startTime := parseGiftCodeDate(cfg.StartTime)
	endTime := parseGiftCodeDate(cfg.EndTime)
	now := time.Now()
	if now.Before(startTime) || now.After(endTime) {
		return bizerr.New(bizerr.CodeExpire)
	}
	_, err = s.ThingAddCause(ctx, pid, cfg.Rewards, NoticeNormal, GameCauseGiftCodeUse, "")
	return err
}

// parseGiftCodeDate mirrors DateTimeUtil.stringToMillis("yyyy-MM-dd", s):
// lenient parsing of "2024-1-1" and "2024-01-01" at local midnight; empty or
// unparsable input falls back to the current time (Java returns new Date()).
func parseGiftCodeDate(s string) time.Time {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Now()
	}
	for _, layout := range []string{"2006-01-02", "2006-1-2"} {
		if t, err := time.ParseInLocation(layout, s, time.Local); err == nil {
			return t
		}
	}
	return time.Now()
}

// backstageFormPost ports BackstagePoster.formPost + HttpUtil.formPost:
// application/x-www-form-urlencoded POST with a 5s-level timeout; ok is false
// on URL/transport errors, non-2xx statuses or read failures (Java returns
// null so the caller raises CODE_UNUSABLE).
func (s *Service) backstageFormPost(ctx context.Context, path string, form url.Values) (string, bool) {
	base := strings.TrimRight(s.cfg.BackstageURL, "/")
	if base == "" {
		return "", false
	}
	endpoint := base + path
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		slog.Warn("backstage formPost: build request failed", "url", endpoint, "err", err)
		return "", false
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := backstageFormClient.Do(req)
	if err != nil {
		slog.Warn("backstage formPost: request failed", "url", endpoint, "err", err)
		return "", false
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		slog.Warn("backstage formPost: bad status", "url", endpoint, "status", resp.StatusCode)
		return "", false
	}
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		slog.Warn("backstage formPost: read body failed", "url", endpoint, "err", err)
		return "", false
	}
	return string(b), true
}
