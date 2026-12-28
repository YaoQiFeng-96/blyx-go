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
