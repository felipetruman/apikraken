package crawler

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/felipetruman/apikraken/apps/api/pkg/index"
	"github.com/felipetruman/apikraken/packages/shared/utils"
	log "github.com/sirupsen/logrus"
)

type Config struct {
	MaxDepth        int
	MaxConcurrency  int
	Timeout         time.Duration
	FollowRedirects bool
	RateLimit       time.Duration
	RespectRobots   bool
}

func DefaultConfig() Config {
	return Config{
		MaxDepth:        3,
		MaxConcurrency:  20,
		Timeout:         10 * time.Second,
		FollowRedirects: true,
		RateLimit:       100 * time.Millisecond,
		RespectRobots:   true,
	}
}

type Crawler struct {
	config    Config
	client    *http.Client
	visited   *utils.BloomDedup
	results   chan *index.Endpoint
	semaphore chan struct{}
	wg        sync.WaitGroup
}

func New(cfg Config) *Crawler {
	client := &http.Client{
		Timeout: cfg.Timeout,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if !cfg.FollowRedirects {
				return http.ErrUseLastResponse
			}
			if len(via) >= 5 {
				return http.ErrUseLastResponse
			}
			return nil
		},
	}

	return &Crawler{
		config:    cfg,
		client:    client,
		visited:   utils.NewBloomDedup(1_000_000, 0.01),
		results:   make(chan *index.Endpoint, 1000),
		semaphore: make(chan struct{}, cfg.MaxConcurrency),
	}
}

type crawlJob struct {
	url   *url.URL
	depth int
}

func (c *Crawler) Crawl(ctx context.Context, seeds []string) chan *index.Endpoint {
	queue := make(chan crawlJob, 1000)

	go c.processQueue(ctx, queue)

	go func() {
		defer close(queue)
		for _, seed := range seeds {
			if u, err := url.Parse(seed); err == nil {
				select {
				case queue <- crawlJob{url: u, depth: 0}:
				case <-ctx.Done():
					return
				}
			}
		}
	}()

	return c.results
}

func (c *Crawler) processQueue(ctx context.Context, queue chan crawlJob) {
	defer func() {
		c.wg.Wait()
		close(c.results)
	}()

	for job := range queue {
		select {
		case <-ctx.Done():
			return
		case c.semaphore <- struct{}{}:
			c.wg.Add(1)
			go func(j crawlJob) {
				defer func() {
					<-c.semaphore
					c.wg.Done()
				}()
				c.crawlURL(ctx, j, queue)
			}(job)
		}
	}
}

func (c *Crawler) crawlURL(ctx context.Context, job crawlJob, queue chan<- crawlJob) {
	if ctx.Err() != nil {
		return
	}

	urlStr := job.url.String()

	if job.depth > c.config.MaxDepth || c.visited.SeenOrAdd(urlStr) {
		return
	}

	if c.config.RateLimit > 0 {
		time.Sleep(c.config.RateLimit)
	}

	req, err := http.NewRequestWithContext(ctx, "GET", urlStr, nil)
	if err != nil {
		return
	}
	req.Header.Set("User-Agent", "ApiKraken/2.0 (Security Research)")

	resp, err := c.client.Do(req)
	if err != nil {
		return
	}
	defer resp.Body.Close()

	body := utils.ReadLimitedBody(resp, 100*1024)

	ep := &index.Endpoint{
		URL:         urlStr,
		Domain:      job.url.Host,
		StatusCode:  resp.StatusCode,
		ContentType: resp.Header.Get("Content-Type"),
		IsWorking:   resp.StatusCode >= 200 && resp.StatusCode < 400,
		Source:      "crawler",
	}

	if title := extractTitle(body); title != "" {
		ep.Title = title
	}

	select {
	case c.results <- ep:
	case <-ctx.Done():
		return
	}

	log.Debugf("crawled: %s (depth: %d, status: %d)", urlStr, job.depth, resp.StatusCode)

	if job.depth < c.config.MaxDepth && queue != nil {
		links := extractLinks(body, job.url)
		for _, link := range links {
			select {
			case queue <- crawlJob{url: link, depth: job.depth + 1}:
			case <-ctx.Done():
				return
			}
		}
	}
}

func extractTitle(body string) string {
	start := strings.Index(strings.ToLower(body), "<title>")
	if start == -1 {
		return ""
	}
	start += 7
	end := strings.Index(strings.ToLower(body[start:]), "</title>")
	if end == -1 {
		return ""
	}
	return strings.TrimSpace(body[start : start+end])
}

func extractLinks(body string, base *url.URL) []*url.URL {
	var links []*url.URL
	for {
		idx := strings.Index(body, "href=\"")
		if idx == -1 {
			idx = strings.Index(body, "href='")
			if idx == -1 {
				break
			}
			idx += 6
		} else {
			idx += 6
		}

		body = body[idx:]
		end := strings.IndexAny(body, "\"'")
		if end == -1 {
			break
		}

		href := body[:end]
		body = body[end:]

		u, err := base.Parse(href)
		if err != nil {
			continue
		}

		if u.Host != base.Host || (u.Scheme != "http" && u.Scheme != "https") {
			continue
		}

		skip := []string{".jpg", ".jpeg", ".png", ".gif", ".css", ".js", ".ico", ".pdf", ".zip"}
		lower := strings.ToLower(u.Path)
		skipThis := false
		for _, ext := range skip {
			if strings.HasSuffix(lower, ext) {
				skipThis = true
				break
			}
		}
		if skipThis {
			continue
		}

		links = append(links, u)
	}
	return links
}
