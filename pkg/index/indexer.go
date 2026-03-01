package index

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	log "github.com/sirupsen/logrus"
)

// Store is the central index for all discovered endpoints.
type Store struct {
	mu        sync.RWMutex
	endpoints map[string]*Endpoint // keyed by URL
	outputDir string
}

// NewStore creates a new store instance.
func NewStore(outputDir string) *Store {
	return &Store{
		endpoints: make(map[string]*Endpoint),
		outputDir: outputDir,
	}
}

// IndexEndpoint adds or updates an endpoint in the store.
func (s *Store) IndexEndpoint(ep *Endpoint) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if ep.DiscoveredAt.IsZero() {
		ep.DiscoveredAt = time.Now()
	}
	s.endpoints[ep.URL] = ep
	log.WithField("url", ep.URL).Debug("indexed endpoint")
}

// GetGoldEndpoints returns endpoints with QualityScore >= threshold.
func (s *Store) GetGoldEndpoints(threshold float64) []*Endpoint {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var gold []*Endpoint
	for _, ep := range s.endpoints {
		if ep.QualityScore >= threshold {
			gold = append(gold, ep)
		}
	}
	return gold
}

// GetAll returns all indexed endpoints.
func (s *Store) GetAll() []*Endpoint {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]*Endpoint, 0, len(s.endpoints))
	for _, ep := range s.endpoints {
		result = append(result, ep)
	}
	return result
}

// Count returns the total number of indexed endpoints.
func (s *Store) Count() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.endpoints)
}

// ExportJSON writes all endpoints to a JSON file in the output directory.
func (s *Store) ExportJSON(filename string) error {
	s.mu.RLock()
	defer s.mu.RUnlock()

	all := make([]*Endpoint, 0, len(s.endpoints))
	for _, ep := range s.endpoints {
		all = append(all, ep)
	}

	data, err := json.MarshalIndent(all, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal endpoints: %w", err)
	}

	path := filepath.Join(s.outputDir, filename)
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return fmt.Errorf("mkdir: %w", err)
	}
	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}

	log.Infof("exported %d endpoints to %s", len(all), path)
	return nil
}
