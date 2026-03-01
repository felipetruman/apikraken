package scanner

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/felipetruman/apikraken/apps/api/pkg/index"
	"github.com/felipetruman/apikraken/packages/shared/utils"
	log "github.com/sirupsen/logrus"
)

type HttpxIntegrator struct{}

type httpxResult struct {
	URL        string   `json:"url"`
	StatusCode int      `json:"status_code"`
	Title      string   `json:"title"`
	Tech       []string `json:"tech"`
	Host       string   `json:"host"`
}

func (h *HttpxIntegrator) ProbeLiveHosts(ctx context.Context, subdomains []string) ([]*index.Endpoint, error) {
	tmpFile := "/tmp/kraken-httpx-input.txt"
	if err := utils.WriteLines(tmpFile, subdomains); err != nil {
		return nil, fmt.Errorf("write input: %w", err)
	}

	args := []string{
		"-l", tmpFile,
		"-silent",
		"-json",
		"-tech-detect",
		"-follow-redirects",
		"-threads", "100",
		"-timeout", "15",
	}

	lines, err := utils.RunCmdLines(ctx, "httpx", args, 3*time.Minute)
	if err != nil {
		return nil, err
	}

	var endpoints []*index.Endpoint
	for _, line := range lines {
		var r httpxResult
		if json.Unmarshal([]byte(line), &r) != nil {
			continue
		}
		endpoints = append(endpoints, &index.Endpoint{
			URL:        r.URL,
			Domain:     r.Host,
			StatusCode: r.StatusCode,
			Title:      r.Title,
			Tech:       r.Tech,
			IsWorking:  r.StatusCode >= 200 && r.StatusCode < 400,
			Source:     "httpx",
		})
	}

	log.Infof("httpx: %d live hosts from %d subdomains", len(endpoints), len(subdomains))
	return endpoints, nil
}
