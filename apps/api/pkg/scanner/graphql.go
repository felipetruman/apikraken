package scanner

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/felipetruman/apikraken/apps/api/pkg/index"
	"github.com/felipetruman/apikraken/packages/shared/utils"
	log "github.com/sirupsen/logrus"
)

// GraphQLIntrospectionQuery is the standard introspection query.
const GraphQLIntrospectionQuery = `
{
  __schema {
    queryType { name }
    mutationType { name }
    subscriptionType { name }
    types {
      name
      kind
      fields {
        name
        type { name kind }
      }
    }
  }
}
`

// GraphQLResult represents a discovered GraphQL endpoint.
type GraphQLResult struct {
	URL          string
	HasSchema    bool
	RequiresAuth bool
	Queries      []string
	Mutations    []string
	Types        []string
	SensitiveOps []string
	Score        float64
}

// GraphQLDetector discovers and analyzes GraphQL endpoints.
type GraphQLDetector struct {
	client *http.Client
}

// NewGraphQLDetector creates a new GraphQL detector.
func NewGraphQLDetector() *GraphQLDetector {
	return &GraphQLDetector{
		client: utils.HTTPClient(15 * time.Second),
	}
}

// CommonGraphQLPaths are typical GraphQL endpoint locations.
var CommonGraphQLPaths = []string{
	"/graphql",
	"/api/graphql",
	"/gql",
	"/query",
	"/api/gql",
	"/graphiql",
	"/playground",
}

// Detect checks if a URL is a GraphQL endpoint.
func (g *GraphQLDetector) Detect(baseURL string) (*GraphQLResult, error) {
	var authRequiredResult *GraphQLResult

	for _, path := range CommonGraphQLPaths {
		url := strings.TrimRight(baseURL, "/") + path
		result, err := g.introspect(url)
		if err == nil {
			if result.HasSchema {
				return result, nil
			}
			if result.RequiresAuth {
				authRequiredResult = result
			}
		}
	}

	if authRequiredResult != nil {
		return authRequiredResult, nil
	}

	return nil, fmt.Errorf("no GraphQL endpoint found")
}

func (g *GraphQLDetector) introspect(url string) (*GraphQLResult, error) {
	payload := map[string]string{
		"query": GraphQLIntrospectionQuery,
	}
	data, _ := json.Marshal(payload)

	resp, err := g.client.Post(url, "application/json", bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == 401 || resp.StatusCode == 403 {
		return &GraphQLResult{
			URL:          url,
			HasSchema:    false,
			RequiresAuth: true,
			Score:        2.0,
		}, nil
	}

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("status %d", resp.StatusCode)
	}

	body, _ := io.ReadAll(resp.Body)

	var result struct {
		Data struct {
			Schema struct {
				QueryType    struct{ Name string } `json:"queryType"`
				MutationType struct{ Name string } `json:"mutationType"`
				Types        []struct {
					Name   string `json:"name"`
					Kind   string `json:"kind"`
					Fields []struct {
						Name string `json:"name"`
						Type struct {
							Name string `json:"name"`
							Kind string `json:"kind"`
						} `json:"type"`
					} `json:"fields"`
				} `json:"types"`
			} `json:"__schema"`
		} `json:"data"`
		Errors []interface{} `json:"errors"`
	}

	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}

	if len(result.Errors) > 0 {
		return nil, fmt.Errorf("GraphQL errors: %v", result.Errors)
	}

	graphql := &GraphQLResult{
		URL:       url,
		HasSchema: true,
	}

	// Extract queries and mutations
	for _, t := range result.Data.Schema.Types {
		if t.Name == result.Data.Schema.QueryType.Name {
			for _, f := range t.Fields {
				graphql.Queries = append(graphql.Queries, f.Name)
			}
		}
		if t.Name == result.Data.Schema.MutationType.Name {
			for _, f := range t.Fields {
				graphql.Mutations = append(graphql.Mutations, f.Name)
			}
		}
		graphql.Types = append(graphql.Types, t.Name)
	}

	// Identify sensitive operations
	sensitive := []string{"delete", "update", "create", "admin", "remove", "drop", "destroy"}
	for _, op := range graphql.Queries {
		for _, s := range sensitive {
			if strings.Contains(strings.ToLower(op), s) {
				graphql.SensitiveOps = append(graphql.SensitiveOps, op)
				break
			}
		}
	}
	for _, op := range graphql.Mutations {
		for _, s := range sensitive {
			if strings.Contains(strings.ToLower(op), s) {
				graphql.SensitiveOps = append(graphql.SensitiveOps, op)
				break
			}
		}
	}

	// Score based on sensitivity
	graphql.Score = 5.0
	if len(graphql.Mutations) > 0 {
		graphql.Score += 2.0
	}
	if len(graphql.SensitiveOps) > 0 {
		graphql.Score += 3.0
	}

	log.WithFields(log.Fields{
		"url":       url,
		"queries":   len(graphql.Queries),
		"mutations": len(graphql.Mutations),
		"score":     graphql.Score,
	}).Info("GraphQL endpoint detected")

	return graphql, nil
}

// ToEndpoint converts GraphQL result to index.Endpoint.
func (g *GraphQLResult) ToEndpoint() *index.Endpoint {
	tags := []string{"graphql"}
	if g.HasSchema {
		tags = append(tags, "introspection-enabled")
	}
	if g.RequiresAuth {
		tags = append(tags, "auth-required")
	}

	return &index.Endpoint{
		URL:          g.URL,
		ToolType:     "graphql",
		RiskScore:    g.Score,
		QualityScore: 8.0,
		Tags:         tags,
		IsWorking:    true,
		Source:       "graphql-detector",
	}
}
