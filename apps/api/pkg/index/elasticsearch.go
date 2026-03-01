package index

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/elastic/go-elasticsearch/v8"
	"github.com/elastic/go-elasticsearch/v8/esapi"
)

// ElasticsearchClient wraps the official ES client.
type ElasticsearchClient struct {
	client *elasticsearch.Client
	index  string
}

// NewElasticsearchClient creates a new ES client.
func NewElasticsearchClient(addresses []string, index string) (*ElasticsearchClient, error) {
	if len(addresses) == 0 {
		addresses = []string{"http://localhost:9200"}
	}
	if index == "" {
		index = "apikraken-endpoints"
	}

	cfg := elasticsearch.Config{
		Addresses: addresses,
	}

	client, err := elasticsearch.NewClient(cfg)
	if err != nil {
		return nil, fmt.Errorf("create ES client: %w", err)
	}

	return &ElasticsearchClient{
		client: client,
		index:  index,
	}, nil
}

// IndexEndpoint indexes a single endpoint.
func (e *ElasticsearchClient) IndexEndpoint(ctx context.Context, ep *Endpoint) error {
	data, err := json.Marshal(ep)
	if err != nil {
		return err
	}

	req := esapi.IndexRequest{
		Index:      e.index,
		DocumentID: documentID(ep.URL),
		Body:       bytes.NewReader(data),
		Refresh:    "true",
	}

	res, err := req.Do(ctx, e.client)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	if res.IsError() {
		return fmt.Errorf("index error: %s", res.String())
	}

	return nil
}

// BulkIndex indexes multiple endpoints efficiently.
func (e *ElasticsearchClient) BulkIndex(ctx context.Context, endpoints []*Endpoint) error {
	var buf bytes.Buffer

	for _, ep := range endpoints {
		meta := []byte(fmt.Sprintf(`{"index":{"_index":"%s","_id":"%s"}}%s`, e.index, documentID(ep.URL), "\n"))
		data, err := json.Marshal(ep)
		if err != nil {
			continue
		}
		data = append(data, "\n"...)

		buf.Grow(len(meta) + len(data))
		buf.Write(meta)
		buf.Write(data)
	}

	req := esapi.BulkRequest{
		Body:    &buf,
		Refresh: "true",
	}

	res, err := req.Do(ctx, e.client)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	if res.IsError() {
		return fmt.Errorf("bulk index error: %s", res.String())
	}

	return nil
}

// SearchEndpoints searches for endpoints matching the query.
func (e *ElasticsearchClient) SearchEndpoints(ctx context.Context, query string) ([]Endpoint, error) {
	searchQuery := map[string]interface{}{
		"query": map[string]interface{}{
			"multi_match": map[string]interface{}{
				"query":  query,
				"fields": []string{"url^3", "domain", "title", "tech"},
			},
		},
	}

	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(searchQuery); err != nil {
		return nil, err
	}

	res, err := e.client.Search(
		e.client.Search.WithContext(ctx),
		e.client.Search.WithIndex(e.index),
		e.client.Search.WithBody(&buf),
		e.client.Search.WithTrackTotalHits(true),
	)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	if res.IsError() {
		return nil, fmt.Errorf("search error: %s", res.String())
	}

	var result struct {
		Hits struct {
			Hits []struct {
				Source Endpoint `json:"_source"`
			} `json:"hits"`
		} `json:"hits"`
	}

	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return nil, err
	}

	endpoints := make([]Endpoint, len(result.Hits.Hits))
	for i, hit := range result.Hits.Hits {
		endpoints[i] = hit.Source
	}

	return endpoints, nil
}

// CreateIndex creates the endpoint index with proper mappings.
func (e *ElasticsearchClient) CreateIndex(ctx context.Context) error {
	mapping := map[string]interface{}{
		"mappings": map[string]interface{}{
			"properties": map[string]interface{}{
				"url":           map[string]interface{}{"type": "keyword"},
				"domain":        map[string]interface{}{"type": "keyword"},
				"ip":            map[string]interface{}{"type": "ip"},
				"port":          map[string]interface{}{"type": "integer"},
				"status_code":   map[string]interface{}{"type": "integer"},
				"content_type":  map[string]interface{}{"type": "keyword"},
				"title":         map[string]interface{}{"type": "text"},
				"tech":          map[string]interface{}{"type": "keyword"},
				"tool_type":     map[string]interface{}{"type": "keyword"},
				"risk_score":    map[string]interface{}{"type": "float"},
				"quality_score": map[string]interface{}{"type": "float"},
				"is_working":    map[string]interface{}{"type": "boolean"},
				"tags":          map[string]interface{}{"type": "keyword"},
				"discovered_at": map[string]interface{}{"type": "date"},
			},
		},
	}

	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(mapping); err != nil {
		return err
	}

	req := esapi.IndicesCreateRequest{
		Index: e.index,
		Body:  &buf,
	}

	res, err := req.Do(ctx, e.client)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	// Ignore 400 (index already exists)
	if res.IsError() && !strings.Contains(res.String(), "resource_already_exists") {
		return fmt.Errorf("create index error: %s", res.String())
	}

	return nil
}

func documentID(url string) string {
	h := sha256.Sum256([]byte(url))
	return fmt.Sprintf("%x", h)
}

// pingElasticsearch checks if ES is available
func pingElasticsearch(client *elasticsearch.Client) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	res, err := client.Info(client.Info.WithContext(ctx))
	if err != nil {
		return err
	}
	defer res.Body.Close()

	if res.IsError() {
		return fmt.Errorf("elasticsearch error: %s", res.String())
	}
	return nil
}
