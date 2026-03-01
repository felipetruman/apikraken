package validator

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/felipetruman/apikraken/apps/api/pkg/index"
	"github.com/felipetruman/apikraken/packages/shared/utils"
	log "github.com/sirupsen/logrus"
)

// Service validates discovered endpoints for liveness and quality.
type Service struct {
	client    *http.Client
	pool      *utils.WorkerPool
	threshold float64
}

// New creates a validator service with the given quality threshold.
func New(threshold float64) *Service {
	pool := utils.NewWorkerPool(128)
	// The context passed here should be a background context,
	// as the validator might be used in different scopes.
	// The actual request context is passed to TestEndpoint.
	pool.Start(context.Background())
	return &Service{
		client:    utils.HTTPClient(10 * time.Second),
		pool:      pool,
		threshold: threshold,
	}
}

// TestEndpoint validates an endpoint: checks HTTP status, content type, and assigns quality score.
func (s *Service) TestEndpoint(ctx context.Context, ep *index.Endpoint, results chan<- *index.Endpoint) {
	req, err := http.NewRequestWithContext(ctx, "GET", ep.URL, nil)
	if err != nil {
		log.WithField("url", ep.URL).Debugf("request creation failed: %v", err)
		return
	}

	resp, err := s.client.Do(req)
	if err != nil {
		log.WithField("url", ep.URL).Debugf("unreachable: %v", err)
		ep.IsWorking = false
		ep.QualityScore = 0
		return
	}
	defer resp.Body.Close()

	body := utils.ReadLimitedBody(resp, 30*1024)

	ep.StatusCode = resp.StatusCode
	ep.ContentType = resp.Header.Get("Content-Type")
	ep.IsWorking = resp.StatusCode >= 200 && resp.StatusCode < 400

	score := 0.0
	if ep.IsWorking {
		score += 3.0
	}
	if strings.Contains(ep.ContentType, "json") {
		score += 2.0
	}
	if strings.Contains(ep.ContentType, "openapi") || strings.Contains(body, "swagger") || strings.Contains(body, "openapi") {
		score += 3.0
		ep.Tags = appendUnique(ep.Tags, "openapi")
	}
	if len(body) > 100 {
		score += 1.0
	}
	if resp.StatusCode == 200 {
		score += 1.0
	}
	ep.QualityScore = score

	if score >= s.threshold {
		ep.Tags = appendUnique(ep.Tags, "gold-api")
		log.WithFields(log.Fields{"url": ep.URL, "score": score}).Info("gold endpoint")
	}

	if results != nil {
		results <- ep
	}
}

// ValidateAll reads a file of URLs, validates each, and returns gold endpoints.
func ValidateAll(ctx context.Context, path string) ([]*index.Endpoint, error) {
	lines, err := utils.ReadLines(path)
	if err != nil {
		return nil, fmt.Errorf("read targets: %w", err)
	}

	svc := New(7.0)
	results := make(chan *index.Endpoint, len(lines))
	var gold []*index.Endpoint

	for _, line := range lines {
		url := strings.TrimSpace(line)
		if url == "" {
			continue
		}
		ep := &index.Endpoint{URL: url, Domain: extractDomain(url)}
		svc.pool.Submit(func() error {
			svc.TestEndpoint(ctx, ep, results)
			return nil
		})
	}

	go func() {
		svc.pool.Wait()
		close(results)
	}()

	for ep := range results {
		if ep.QualityScore >= svc.threshold {
			gold = append(gold, ep)
		}
	}

	log.Infof("validated %d URLs, %d gold", len(lines), len(gold))
	return gold, nil
}

func extractDomain(url string) string {
	url = strings.TrimPrefix(url, "http://")
	url = strings.TrimPrefix(url, "https://")
	parts := strings.SplitN(url, "/", 2)
	host := parts[0]
	host = strings.SplitN(host, ":", 2)[0]
	return host
}

func appendUnique(slice []string, item string) []string {
	for _, s := range slice {
		if s == item {
			return slice
		}
	}
	return append(slice, item)
}
