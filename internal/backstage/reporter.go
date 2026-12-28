package backstage

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
	"time"
)

// Reporter posts game server snapshots to the backstage HTTP API
// (Java: BackstagePoster.jsonPost + PlayerService.reportToBackstage).
type Reporter struct {
	baseURL string
	client  *http.Client
}

// NewReporter creates a reporter; baseURL empty disables reporting.
func NewReporter(baseURL string) *Reporter {
	return &Reporter{
		baseURL: strings.TrimRight(baseURL, "/"),
		client:  &http.Client{Timeout: 5 * time.Second},
	}
}

// ServerRuntimeReport mirrors pojo ServerRuntimeForm / backstage /api/heartBeat.
type ServerRuntimeReport struct {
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

// ReportHeartBeat asynchronously posts a game server heartbeat to
// /api/heartBeat (Java ServerInfoService.runForHeartBeat/stop).
func (r *Reporter) ReportHeartBeat(form ServerRuntimeReport) {
	if r == nil || r.baseURL == "" {
		return
	}
	b, err := json.Marshal(form)
	if err != nil {
		slog.Warn("backstage report: marshal heartbeat failed", "err", err)
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, r.baseURL+"/api/heartBeat", bytes.NewReader(b))
		if err != nil {
			slog.Warn("backstage report: build heartbeat request failed", "err", err)
			return
		}
		req.Header.Set("Content-Type", "application/json")
		resp, err := r.client.Do(req)
		if err != nil {
			slog.Warn("backstage report: heartbeat post failed", "url", r.baseURL, "err", err)
			return
		}
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			slog.Warn("backstage report: heartbeat bad status", "status", resp.StatusCode)
		}
	}()
}

// LoginTimingData / LoginTimingTable mirror pojo LoginTimingTable (used by
// game PlayerService.reportCreateTiming -> /api/loginDotReport).
type LoginTimingData struct {
	ChannelID int32  `json:"channelId"`
	OpenID    string `json:"openId"`
	Timing    int32  `json:"timing"`
	Time      int64  `json:"time"`
}

type LoginTimingTable struct {
	Datas []LoginTimingData `json:"datas"`
}

// ReportLoginTiming asynchronously reports freshly created players to
// /api/loginDotReport.
func (r *Reporter) ReportLoginTiming(table LoginTimingTable) {
	if r == nil || r.baseURL == "" {
		return
	}
	b, err := json.Marshal(table)
	if err != nil {
		slog.Warn("backstage report: marshal loginTiming failed", "err", err)
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, r.baseURL+"/api/loginDotReport", bytes.NewReader(b))
	if err != nil {
		slog.Warn("backstage report: build loginDotReport request failed", "err", err)
		return
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := r.client.Do(req)
	if err != nil {
		slog.Warn("backstage report: loginDotReport post failed", "url", r.baseURL, "err", err)
		return
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		slog.Warn("backstage report: loginDotReport bad status", "status", resp.StatusCode)
	}
}

// ReportPlayer asynchronously reports one player snapshot to /api/playerReport.
func (r *Reporter) ReportPlayer(serverID int32, d PlayerData) {
	if r == nil || r.baseURL == "" {
		return
	}
	body := PlayerTable{ServerID: serverID, Datas: []PlayerData{d}}
	b, err := json.Marshal(body)
	if err != nil {
		slog.Warn("backstage report: marshal failed", "err", err)
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, r.baseURL+"/api/playerReport", bytes.NewReader(b))
		if err != nil {
			slog.Warn("backstage report: build request failed", "err", err)
			return
		}
		req.Header.Set("Content-Type", "application/json")
		resp, err := r.client.Do(req)
		if err != nil {
			slog.Warn("backstage report: post failed", "url", r.baseURL, "err", err)
			return
		}
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			slog.Warn("backstage report: bad status", "status", resp.StatusCode)
		}
	}()
}
