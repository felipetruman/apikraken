package cache

import (
	"encoding/json"
	"time"

	"github.com/felipetruman/apikraken/apps/api/pkg/index"
)

// CachedResponse represents a cached HTTP response.
type CachedResponse struct {
	URL          string            `json:"url"`
	Body         []byte            `json:"body"`
	Headers      map[string]string `json:"headers"`
	StatusCode   int               `json:"status_code"`
	ETag         string            `json:"etag"`
	LastModified string            `json:"last_modified"`
	CachedAt     time.Time         `json:"cached_at"`
}

// ScanCache provides caching for scan results.
type ScanCache struct {
	cache Cache
}

// NewScanCache creates a new scan cache.
func NewScanCache(cache Cache) *ScanCache {
	return &ScanCache{cache: cache}
}

// GetResponse retrieves a cached HTTP response.
func (s *ScanCache) GetResponse(url string) (*CachedResponse, error) {
	key := "resp:" + CacheKey(url)
	data, err := s.cache.Get(key)
	if err != nil {
		return nil, err
	}

	var resp CachedResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// SetResponse caches an HTTP response.
func (s *ScanCache) SetResponse(url string, resp *CachedResponse, ttl time.Duration) error {
	key := "resp:" + CacheKey(url)
	data, err := json.Marshal(resp)
	if err != nil {
		return err
	}
	return s.cache.Set(key, data, ttl)
}

// GetEndpoint retrieves a cached endpoint.
func (s *ScanCache) GetEndpoint(url string) (*index.Endpoint, error) {
	key := "ep:" + CacheKey(url)
	data, err := s.cache.Get(key)
	if err != nil {
		return nil, err
	}

	var ep index.Endpoint
	if err := json.Unmarshal(data, &ep); err != nil {
		return nil, err
	}
	return &ep, nil
}

// SetEndpoint caches an endpoint.
func (s *ScanCache) SetEndpoint(url string, ep *index.Endpoint, ttl time.Duration) error {
	key := "ep:" + CacheKey(url)
	data, err := json.Marshal(ep)
	if err != nil {
		return err
	}
	return s.cache.Set(key, data, ttl)
}

// IsFresh checks if a cached response is still fresh based on ETag/Last-Modified.
func (s *ScanCache) IsFresh(url string, etag, lastMod string) bool {
	resp, err := s.GetResponse(url)
	if err != nil {
		return false
	}

	if etag != "" && resp.ETag == etag {
		return true
	}

	if lastMod != "" && resp.LastModified == lastMod {
		return true
	}

	return false
}
