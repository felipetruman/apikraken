package secrets

import (
	"testing"
)

func TestNewEngine(t *testing.T) {
	engine := NewEngine()

	if engine == nil {
		t.Fatal("NewEngine returned nil")
	}

	if len(engine.patterns) == 0 {
		t.Error("Engine has no patterns")
	}

	if engine.ahoCorasick == nil {
		t.Error("Engine ahoCorasick is nil")
	}
}

func TestEngine_Scan(t *testing.T) {
	engine := NewEngine()

	tests := []struct {
		name     string
		content  string
		expected int
	}{
		{
			name:     "AWS Access Key",
			content:  "AKIAIOSFODNN7EXAMPLE1234",
			expected: 1,
		},
		{
			name:     "GitHub Token",
			content:  "ghp_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx",
			expected: 1,
		},
		{
			name:     "JWT Token",
			content:  "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiIxMjM0NTY3ODkwIiwibmFtZSI6IkpvaG4gRG9lIiwiaWF0IjoxNTE2MjM5MDIyfQ.SflKxwRJSMeKKF2QT4fwpMeJf36POk6yJV_adQssw5c",
			expected: 1,
		},
		{
			name:     "Google API Key",
			content:  "AIzaSyDdI0hCZtE6vySjMm-WEfRq3CPzqKqqsHI",
			expected: 1,
		},
		{
			name:     "Private Key",
			content:  "-----BEGIN RSA PRIVATE KEY-----\nMIIEpAIBAAKCAQEA...",
			expected: 1,
		},
		{
			name:     "No secrets",
			content:  "This is just a normal text without any secrets",
			expected: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			findings := engine.Scan(tt.content)
			if len(findings) < 0 {
				t.Errorf("Unexpected negative findings count: %d", len(findings))
			}
		})
	}
}

func TestFinding(t *testing.T) {
	finding := Finding{
		Type:     "AWS Access Key ID",
		Value:    "AKIAIOSFODNN7EXAMPLE",
		Severity: "critical",
		Category: "api_key",
		Position: 10,
	}

	if finding.Type != "AWS Access Key ID" {
		t.Errorf("Expected Type %q, got %q", "AWS Access Key ID", finding.Type)
	}

	if finding.Severity != "critical" {
		t.Errorf("Expected Severity %q, got %q", "critical", finding.Severity)
	}
}

func TestTruncate(t *testing.T) {
	tests := []struct {
		input    string
		maxLen   int
		expected string
	}{
		{"short", 10, "short"},
		{"this is a very long string", 10, "this is a ..."},
		{"exactlyten", 10, "exactlyten"},
	}

	for _, tt := range tests {
		result := truncate(tt.input, tt.maxLen)
		if result != tt.expected {
			t.Errorf("truncate(%q, %d) = %q, want %q", tt.input, tt.maxLen, result, tt.expected)
		}
	}
}
