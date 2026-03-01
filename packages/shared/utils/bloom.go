package utils

import (
	"sync"

	"github.com/bits-and-blooms/bloom/v3"
)

// BloomDedup is a thread-safe Bloom filter for URL deduplication.
type BloomDedup struct {
	mu     sync.Mutex
	filter *bloom.BloomFilter
}

// NewBloomDedup creates a Bloom filter sized for expectedItems with the given false-positive rate.
func NewBloomDedup(expectedItems uint, fpRate float64) *BloomDedup {
	return &BloomDedup{
		filter: bloom.NewWithEstimates(expectedItems, fpRate),
	}
}

// SeenOrAdd returns true if the item was already seen; otherwise marks it and returns false.
func (b *BloomDedup) SeenOrAdd(item string) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.filter.TestString(item) {
		return true
	}
	b.filter.AddString(item)
	return false
}

// Count returns the approximate number of items added.
func (b *BloomDedup) Count() uint32 {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.filter.ApproximatedSize()
}
