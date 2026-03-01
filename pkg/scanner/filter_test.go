package scanner

import (
	"testing"
)

func TestContentFilter_ShouldFetchByExtension(t *testing.T) {
	filter := NewContentFilter()

	tests := []struct {
		url         string
		shouldFetch bool
	}{
		{"https://example.com/api.json", true},
		{"https://example.com/image.jpg", false},
		{"https://example.com/photo.png", false},
		{"https://example.com/doc.pdf", false},
		{"https://example.com/archive.zip", false},
		{"https://example.com/page.html", true},
		{"https://example.com/style.css", true},
		{"https://example.com/script.js", true},
	}

	for _, tt := range tests {
		t.Run(tt.url, func(t *testing.T) {
			shouldFetch, _, _ := filter.ShouldFetch(tt.url)
			if shouldFetch != tt.shouldFetch {
				t.Errorf("ShouldFetch(%q) = %v, want %v", tt.url, shouldFetch, tt.shouldFetch)
			}
		})
	}
}

func TestSmartFetcher(t *testing.T) {
	fetcher := NewSmartFetcher()

	if fetcher == nil {
		t.Error("NewSmartFetcher returned nil")
	}

	if fetcher.filter == nil {
		t.Error("SmartFetcher.filter is nil")
	}
}

func TestFetchInfo(t *testing.T) {
	info := &FetchInfo{
		URL:           "https://example.com",
		StatusCode:    200,
		ContentType:   "application/json",
		ContentLength: 1024,
		BodySize:      512,
		Skipped:       false,
	}

	if info.URL != "https://example.com" {
		t.Errorf("Expected URL %q, got %q", "https://example.com", info.URL)
	}

	if info.StatusCode != 200 {
		t.Errorf("Expected StatusCode 200, got %d", info.StatusCode)
	}
}
