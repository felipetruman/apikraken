package secrets

import (
	"regexp"

	"github.com/cloudflare/ahocorasick"
)

// Pattern represents a secret detection pattern.
type Pattern struct {
	Name     string
	Regex    *regexp.Regexp
	Strings  []string // For Aho-Corasick fast matching
	Severity string   // critical, high, medium, low
	Category string   // api_key, token, password, etc
}

// Engine performs fast secret detection using Aho-Corasick + Regex.
type Engine struct {
	patterns    []Pattern
	ahoCorasick *ahocorasick.Matcher
	stringMap   map[string][]int // Maps string to pattern indices
	allStrings  []string
}

// NewEngine creates a new secrets detection engine.
func NewEngine() *Engine {
	patterns := defaultPatterns()

	// Collect all strings for Aho-Corasick
	var allStrings []string
	stringMap := make(map[string][]int)

	for i, p := range patterns {
		for _, s := range p.Strings {
			allStrings = append(allStrings, s)
			stringMap[s] = append(stringMap[s], i)
		}
	}

	// Build Aho-Corasick matcher
	matcher := ahocorasick.NewStringMatcher(allStrings)

	return &Engine{
		patterns:    patterns,
		ahoCorasick: matcher,
		stringMap:   stringMap,
		allStrings:  allStrings,
	}
}

// Finding represents a detected secret.
type Finding struct {
	Type     string `json:"type"`
	Value    string `json:"value"`
	Severity string `json:"severity"`
	Category string `json:"category"`
	Position int    `json:"position"`
}

// Scan analyzes content for secrets.
func (e *Engine) Scan(content string) []Finding {
	var findings []Finding
	seen := make(map[string]bool)

	// Phase 1: Fast Aho-Corasick matching
	hits := e.ahoCorasick.Match([]byte(content))
	for _, hitIdx := range hits {
		hit := e.allStrings[hitIdx]
		indices := e.stringMap[hit]
		for _, idx := range indices {
			pattern := e.patterns[idx]
			key := pattern.Name + ":" + hit
			if !seen[key] {
				seen[key] = true
				findings = append(findings, Finding{
					Type:     pattern.Name,
					Value:    hit,
					Severity: pattern.Severity,
					Category: pattern.Category,
				})
			}
		}
	}

	// Phase 2: Regex validation for complex patterns
	for _, p := range e.patterns {
		if p.Regex == nil {
			continue
		}
		matches := p.Regex.FindAllStringIndex(content, -1)
		for _, match := range matches {
			if len(match) >= 2 {
				value := content[match[0]:match[1]]
				key := p.Name + ":" + value
				if !seen[key] {
					seen[key] = true
					findings = append(findings, Finding{
						Type:     p.Name,
						Value:    truncate(value, 100),
						Severity: p.Severity,
						Category: p.Category,
						Position: match[0],
					})
				}
			}
		}
	}

	return findings
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}

// defaultPatterns returns the built-in secret patterns.
func defaultPatterns() []Pattern {
	return []Pattern{
		// AWS
		{
			Name:     "AWS Access Key ID",
			Regex:    regexp.MustCompile(`AKIA[0-9A-Z]{16}`),
			Severity: "critical",
			Category: "api_key",
		},
		{
			Name:     "AWS Secret Key",
			Regex:    regexp.MustCompile(`(?i)aws(.{0,20})?['"][0-9a-zA-Z/+]{40}['"]`),
			Severity: "critical",
			Category: "api_key",
		},
		// Google
		{
			Name:     "Google API Key",
			Regex:    regexp.MustCompile(`AIza[0-9A-Za-z-_]{35}`),
			Severity: "high",
			Category: "api_key",
		},
		{
			Name:     "Google OAuth Token",
			Regex:    regexp.MustCompile(`ya29\.[0-9A-Za-z\-_]+`),
			Severity: "critical",
			Category: "token",
		},
		// GitHub
		{
			Name:     "GitHub Token",
			Strings:  []string{"ghp_", "gho_", "ghu_", "ghs_", "ghr_"},
			Regex:    regexp.MustCompile(`gh[pousr]_[A-Za-z0-9_]{36}`),
			Severity: "critical",
			Category: "token",
		},
		// Slack
		{
			Name:     "Slack Token",
			Strings:  []string{"xoxb-", "xoxa-", "xoxr-"},
			Regex:    regexp.MustCompile(`xox[bapr]-[0-9]{10,13}-[0-9]{10,13}[a-zA-Z0-9-]*`),
			Severity: "critical",
			Category: "token",
		},
		// JWT
		{
			Name:     "JWT Token",
			Regex:    regexp.MustCompile(`eyJ[A-Za-z0-9-_=]+\.eyJ[A-Za-z0-9-_=]+\.[A-Za-z0-9-_=]*`),
			Severity: "high",
			Category: "token",
		},
		// Generic API Keys
		{
			Name:     "Generic API Key",
			Regex:    regexp.MustCompile(`(?i)(api[_-]?key|apikey)[\s]*[:=][\s]*['"][a-zA-Z0-9_\-]{16,64}['"]`),
			Severity: "high",
			Category: "api_key",
		},
		// Private Keys
		{
			Name:     "Private Key",
			Strings:  []string{"-----BEGIN RSA PRIVATE KEY-----", "-----BEGIN OPENSSH PRIVATE KEY-----", "-----BEGIN PGP PRIVATE KEY BLOCK-----"},
			Severity: "critical",
			Category: "private_key",
		},
		// Database URLs
		{
			Name:     "Database Connection String",
			Regex:    regexp.MustCompile(`(mongodb|postgres|mysql)://[^:]+:[^@]+@[^/]+`),
			Severity: "critical",
			Category: "database",
		},
		// Stripe
		{
			Name:     "Stripe API Key",
			Regex:    regexp.MustCompile(`sk_live_[0-9a-zA-Z]{24}`),
			Severity: "critical",
			Category: "api_key",
		},
		// Twilio
		{
			Name:     "Twilio API Key",
			Regex:    regexp.MustCompile(`SK[0-9a-fA-F]{32}`),
			Severity: "high",
			Category: "api_key",
		},
	}
}
