package validator

import (
	"testing"
)

func TestExtractDomain(t *testing.T) {
	tests := []struct {
		url      string
		expected string
	}{
		{"https://api.example.com/v1/users", "api.example.com"},
		{"http://example.com", "example.com"},
		{"https://sub.domain.example.com:8080/path", "sub.domain.example.com"},
		{"http://localhost:3000", "localhost"},
		{"https://example.com", "example.com"},
	}

	for _, tt := range tests {
		t.Run(tt.url, func(t *testing.T) {
			result := extractDomain(tt.url)
			if result != tt.expected {
				t.Errorf("extractDomain(%q) = %q, want %q", tt.url, result, tt.expected)
			}
		})
	}
}

func TestAppendUnique(t *testing.T) {
	tests := []struct {
		slice    []string
		item     string
		expected []string
	}{
		{[]string{"a", "b", "c"}, "d", []string{"a", "b", "c", "d"}},
		{[]string{"a", "b", "c"}, "b", []string{"a", "b", "c"}},
		{[]string{}, "a", []string{"a"}},
		{[]string{"a", "a"}, "a", []string{"a", "a"}},
	}

	for _, tt := range tests {
		t.Run(tt.item, func(t *testing.T) {
			result := appendUnique(tt.slice, tt.item)
			if len(result) != len(tt.expected) {
				t.Errorf("appendUnique(%v, %q) = %v, want %v", tt.slice, tt.item, result, tt.expected)
			}
			for i, v := range result {
				if v != tt.expected[i] {
					t.Errorf("appendUnique(%v, %q)[%d] = %q, want %q", tt.slice, tt.item, i, v, tt.expected[i])
				}
			}
		})
	}
}
