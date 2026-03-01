package cache

import (
	"testing"
	"time"
)

func TestMemoryCache(t *testing.T) {
	cache := NewMemoryCache()
	defer cache.Close()

	t.Run("Set and Get", func(t *testing.T) {
		key := "test-key"
		value := []byte("test-value")

		err := cache.Set(key, value, 5*time.Minute)
		if err != nil {
			t.Errorf("Set failed: %v", err)
		}

		retrieved, err := cache.Get(key)
		if err != nil {
			t.Errorf("Get failed: %v", err)
		}

		if string(retrieved) != string(value) {
			t.Errorf("Expected %q, got %q", value, retrieved)
		}
	})

	t.Run("Get non-existent key", func(t *testing.T) {
		_, err := cache.Get("non-existent")
		if err == nil {
			t.Error("Expected error for non-existent key")
		}
	})

	t.Run("Expired key", func(t *testing.T) {
		key := "expired-key"
		value := []byte("expired-value")

		// Set with very short TTL
		cache.Set(key, value, 1*time.Millisecond)
		time.Sleep(10 * time.Millisecond)

		_, err := cache.Get(key)
		if err == nil {
			t.Error("Expected error for expired key")
		}
	})

	t.Run("Delete", func(t *testing.T) {
		key := "delete-key"
		value := []byte("delete-value")

		cache.Set(key, value, 5*time.Minute)
		err := cache.Delete(key)
		if err != nil {
			t.Errorf("Delete failed: %v", err)
		}

		_, err = cache.Get(key)
		if err == nil {
			t.Error("Expected error after delete")
		}
	})
}

func TestFileCache(t *testing.T) {
	tmpDir := t.TempDir()
	cache, err := NewFileCache(tmpDir)
	if err != nil {
		t.Fatalf("NewFileCache failed: %v", err)
	}
	defer cache.Close()

	t.Run("Set and Get", func(t *testing.T) {
		key := "test-key"
		value := []byte("test-value")

		err := cache.Set(key, value, 5*time.Minute)
		if err != nil {
			t.Errorf("Set failed: %v", err)
		}

		retrieved, err := cache.Get(key)
		if err != nil {
			t.Errorf("Get failed: %v", err)
		}

		if string(retrieved) != string(value) {
			t.Errorf("Expected %q, got %q", value, retrieved)
		}
	})

	t.Run("Get non-existent key", func(t *testing.T) {
		_, err := cache.Get("non-existent")
		if err == nil {
			t.Error("Expected error for non-existent key")
		}
	})

	t.Run("Expired key", func(t *testing.T) {
		key := "expired-key"
		value := []byte("expired-value")

		// Set with very short TTL
		cache.Set(key, value, 1*time.Millisecond)
		time.Sleep(10 * time.Millisecond)

		_, err := cache.Get(key)
		if err == nil {
			t.Error("Expected error for expired key")
		}
	})

	t.Run("Delete", func(t *testing.T) {
		key := "delete-key"
		value := []byte("delete-value")

		cache.Set(key, value, 5*time.Minute)
		err := cache.Delete(key)
		if err != nil {
			t.Errorf("Delete failed: %v", err)
		}

		_, err = cache.Get(key)
		if err == nil {
			t.Error("Expected error after delete")
		}
	})
}

func TestCacheKey(t *testing.T) {
	url := "https://api.example.com/test"
	key := CacheKey(url)

	if key == "" {
		t.Error("CacheKey returned empty string")
	}

	// Same URL should generate same key
	key2 := CacheKey(url)
	if key != key2 {
		t.Error("CacheKey should be deterministic")
	}
}
