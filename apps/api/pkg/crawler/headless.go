package crawler

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/felipetruman/apikraken/apps/api/pkg/index"
	log "github.com/sirupsen/logrus"
)

// HeadlessCrawler uses Chrome DevTools Protocol for JS-heavy pages.
type HeadlessCrawler struct {
	allocator context.Context
	cancel    context.CancelFunc
	timeout   time.Duration
}

// NewHeadlessCrawler creates a new headless browser instance.
func NewHeadlessCrawler() *HeadlessCrawler {
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.Flag("headless", true),
		chromedp.Flag("disable-gpu", true),
		chromedp.Flag("no-sandbox", true),
		chromedp.Flag("disable-dev-shm-usage", true),
		chromedp.WindowSize(1920, 1080),
	)

	allocCtx, cancel := chromedp.NewExecAllocator(context.Background(), opts...)

	return &HeadlessCrawler{
		allocator: allocCtx,
		cancel:    cancel,
		timeout:   30 * time.Second,
	}
}

// Crawl navigates to a URL and extracts the rendered content.
func (h *HeadlessCrawler) Crawl(url string) (*index.Endpoint, string, error) {
	ctx, cancel := chromedp.NewContext(h.allocator)
	defer cancel()

	ctx, cancel = context.WithTimeout(ctx, h.timeout)
	defer cancel()

	var title, content string
	var links []string

	err := chromedp.Run(ctx,
		chromedp.Navigate(url),
		chromedp.WaitReady("body", chromedp.ByQuery),
		chromedp.Title(&title),
		chromedp.OuterHTML("html", &content),
		chromedp.Evaluate(`Array.from(document.querySelectorAll('a[href]')).map(a => a.href)`, &links),
	)

	if err != nil {
		return nil, "", fmt.Errorf("headless crawl failed: %w", err)
	}

	ep := &index.Endpoint{
		URL:       url,
		Title:     title,
		IsWorking: true,
		Source:    "headless",
	}

	log.WithFields(log.Fields{
		"url":   url,
		"title": title,
		"links": len(links),
	}).Debug("Headless crawl completed")

	return ep, content, nil
}

// Close shuts down the headless browser.
func (h *HeadlessCrawler) Close() {
	if h.cancel != nil {
		h.cancel()
	}
}

// ShouldUseHeadless determines if a page needs headless rendering.
func ShouldUseHeadless(content string) bool {
	indicators := []string{
		"react",
		"vue",
		"angular",
		"__next",
		"__nuxt",
		"data-reactroot",
		"ng-app",
		"v-app",
		"#app",
		"window.__INITIAL_STATE__",
	}

	lower := strings.ToLower(content[:min(len(content), 5000)])
	for _, ind := range indicators {
		if strings.Contains(lower, ind) {
			return true
		}
	}
	return false
}
