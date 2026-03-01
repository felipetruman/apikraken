package cache

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// Cache defines the interface for caching implementations.
type Cache interface {
	Get(key string) ([]byte, error)
	Set(key string, value []byte, ttl time.Duration) error
	Delete(key string) error
	Close() error
}

// MemoryCache is a simple in-memory cache with TTL.
type MemoryCache struct {
	mu    sync.RWMutex
	items map[string]*cacheItem
}

type cacheItem struct {
	value     []byte
	expiresAt time.Time
}

// NewMemoryCache creates a new memory-based cache.
func NewMemoryCache() *MemoryCache {
	c := &MemoryCache{
		items: make(map[string]*cacheItem),
	}
	// Start cleanup goroutine
	go c.cleanup()
	return c
}

// Get retrieves a value from cache.
func (c *MemoryCache) Get(key string) ([]byte, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	item, exists := c.items[key]
	if !exists {
		return nil, fmt.Errorf("key not found: %s", key)
	}

	if time.Now().After(item.expiresAt) {
		return nil, fmt.Errorf("key expired: %s", key)
	}

	return item.value, nil
}

// Set stores a value in cache with TTL.
func (c *MemoryCache) Set(key string, value []byte, ttl time.Duration) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.items[key] = &cacheItem{
		value:     value,
		expiresAt: time.Now().Add(ttl),
	}
	return nil
}

// Delete removes a key from cache.
func (c *MemoryCache) Delete(key string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	delete(c.items, key)
	return nil
}

// Close closes the cache.
func (c *MemoryCache) Close() error {
	return nil
}

// cleanup periodically removes expired items.
func (c *MemoryCache) cleanup() {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		c.mu.Lock()
		now := time.Now()
		for key, item := range c.items {
			if now.After(item.expiresAt) {
				delete(c.items, key)
			}
		}
		c.mu.Unlock()
	}
}

// FileCache is a file-based cache for persistence.
type FileCache struct {
	dir string
	mu  sync.RWMutex
}

// NewFileCache creates a new file-based cache.
func NewFileCache(dir string) (*FileCache, error) {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, err
	}
	return &FileCache{dir: dir}, nil
}

// Get retrieves a value from file cache.
func (f *FileCache) Get(key string) ([]byte, error) {
	f.mu.RLock()
	defer f.mu.RUnlock()

	path := filepath.Join(f.dir, key+".cache")
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	// Parse wrapper with expiration
	var wrapper struct {
		Value     []byte    `json:"value"`
		ExpiresAt time.Time `json:"expires_at"`
	}
	if err := json.Unmarshal(data, &wrapper); err != nil {
		return nil, err
	}

	if time.Now().After(wrapper.ExpiresAt) {
		os.Remove(path)
		return nil, fmt.Errorf("cache expired")
	}

	return wrapper.Value, nil
}

// Set stores a value in file cache.
func (f *FileCache) Set(key string, value []byte, ttl time.Duration) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	wrapper := struct {
		Value     []byte    `json:"value"`
		ExpiresAt time.Time `json:"expires_at"`
	}{
		Value:     value,
		ExpiresAt: time.Now().Add(ttl),
	}

	data, err := json.Marshal(wrapper)
	if err != nil {
		return err
	}

	path := filepath.Join(f.dir, key+".cache")
	return os.WriteFile(path, data, 0644)
}

// Delete removes from file cache.
func (f *FileCache) Delete(key string) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	path := filepath.Join(f.dir, key+".cache")
	return os.Remove(path)
}

// Close closes the file cache.
func (f *FileCache) Close() error {
	return nil
}

// CacheKey generates a cache key from URL.
func CacheKey(url string) string {
	return fmt.Sprintf("%x", url)
}
