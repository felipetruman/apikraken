package scanner

import (
	"net/http"
	"strings"
	"time"

	"github.com/felipetruman/apikraken/packages/shared/utils"
	log "github.com/sirupsen/logrus"
)

// ContentFilter provides early content filtering to save bandwidth.
type ContentFilter struct {
	client      *http.Client
	skipExts    []string
	skipMimes   []string
	maxBodySize int64
}

// NewContentFilter creates a content filter with sensible defaults.
func NewContentFilter() *ContentFilter {
	return &ContentFilter{
		client:      utils.HTTPClient(5 * time.Second),
		maxBodySize: 10 * 1024 * 1024, // 10MB
		skipExts: []string{
			".jpg", ".jpeg", ".png", ".gif", ".bmp", ".svg", ".webp",
			".mp4", ".avi", ".mov", ".wmv", ".flv",
			".mp3", ".wav", ".ogg", ".flac",
			".pdf", ".doc", ".docx", ".xls", ".xlsx", ".ppt", ".pptx",
			".zip", ".tar", ".gz", ".bz2", ".rar", ".7z",
			".exe", ".dll", ".bin", ".dmg", ".pkg",
			".woff", ".woff2", ".ttf", ".otf", ".eot",
		},
		skipMimes: []string{
			"image/", "video/", "audio/", "font/",
			"application/pdf", "application/zip",
			"application/x-binary", "application/octet-stream",
		},
	}
}

// ShouldFetch performs HEAD request and checks if content should be fetched.
func (f *ContentFilter) ShouldFetch(url string) (shouldFetch bool, contentType string, contentLength int64) {
	// Quick check by extension
	lower := strings.ToLower(url)
	for _, ext := range f.skipExts {
		if strings.HasSuffix(lower, ext) {
			return false, "", 0
		}
	}

	// HEAD request
	resp, err := f.client.Head(url)
	if err != nil {
		// If HEAD fails, assume we should try GET
		return true, "", -1
	}
	defer resp.Body.Close()

	contentType = resp.Header.Get("Content-Type")
	contentLength = resp.ContentLength

	// Check MIME type
	for _, mime := range f.skipMimes {
		if strings.Contains(contentType, mime) {
			return false, contentType, contentLength
		}
	}

	// Check content length
	if contentLength > f.maxBodySize {
		log.Debugf("skipping large file: %s (%d bytes)", url, contentLength)
		return false, contentType, contentLength
	}

	return true, contentType, contentLength
}

// SmartFetcher wraps HTTP GET with intelligent filtering.
type SmartFetcher struct {
	filter *ContentFilter
	client *http.Client
}

// NewSmartFetcher creates a smart fetcher.
func NewSmartFetcher() *SmartFetcher {
	return &SmartFetcher{
		filter: NewContentFilter(),
		client: utils.HTTPClient(10 * time.Second),
	}
}

// Fetch performs filtered fetch returning body only for interesting content.
func (sf *SmartFetcher) Fetch(url string) (body string, shouldProcess bool, info *FetchInfo) {
	info = &FetchInfo{URL: url}

	// Apply content filter
	shouldFetch, contentType, contentLength := sf.filter.ShouldFetch(url)
	if !shouldFetch {
		info.Skipped = true
		info.ContentType = contentType
		info.ContentLength = contentLength
		return "", false, info
	}

	info.ContentType = contentType
	info.ContentLength = contentLength

	// Perform GET
	resp, err := sf.client.Get(url)
	if err != nil {
		info.Error = err
		return "", false, info
	}
	defer resp.Body.Close()

	info.StatusCode = resp.StatusCode

	// Check status
	if resp.StatusCode < 200 || resp.StatusCode >= 400 {
		return "", false, info
	}

	// Read limited body
	body = utils.ReadLimitedBody(resp, 500*1024) // 500KB max
	info.BodySize = len(body)

	return body, true, info
}

// FetchInfo contains metadata about a fetch operation.
type FetchInfo struct {
	URL           string
	StatusCode    int
	ContentType   string
	ContentLength int64
	BodySize      int
	Skipped       bool
	Error         error
}
