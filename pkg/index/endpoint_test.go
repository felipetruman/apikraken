package index

import (
	"testing"
)

func TestEndpoint(t *testing.T) {
	ep := &Endpoint{
		URL:          "https://api.example.com/v1/users",
		Domain:       "api.example.com",
		StatusCode:   200,
		ContentType:  "application/json",
		QualityScore: 8.0,
		IsWorking:    true,
	}

	if ep.URL != "https://api.example.com/v1/users" {
		t.Errorf("Expected URL %q, got %q", "https://api.example.com/v1/users", ep.URL)
	}

	if ep.StatusCode != 200 {
		t.Errorf("Expected StatusCode 200, got %d", ep.StatusCode)
	}

	if !ep.IsWorking {
		t.Error("Expected IsWorking to be true")
	}
}

func TestScanResult(t *testing.T) {
	result := &ScanResult{
		Subdomains: []string{"api.example.com", "dev.example.com"},
		LiveHosts:  []string{"192.168.1.1"},
		OpenPorts:  []HostPort{{Host: "example.com", Port: 443}},
		URLs:       []string{"https://example.com"},
	}

	if len(result.Subdomains) != 2 {
		t.Errorf("Expected 2 subdomains, got %d", len(result.Subdomains))
	}

	if len(result.LiveHosts) != 1 {
		t.Errorf("Expected 1 live host, got %d", len(result.LiveHosts))
	}
}

func TestHostPort(t *testing.T) {
	hp := HostPort{Host: "example.com", Port: 8080}

	if hp.Host != "example.com" {
		t.Errorf("Expected Host %q, got %q", "example.com", hp.Host)
	}

	if hp.Port != 8080 {
		t.Errorf("Expected Port 8080, got %d", hp.Port)
	}
}

func TestSecret(t *testing.T) {
	secret := Secret{
		File:      "config.js",
		Rule:      "api-key",
		Match:     "api_key=sk-12345",
		Line:      42,
		Commit:    "abc123",
		StartLine: 40,
		EndLine:   45,
	}

	if secret.Rule != "api-key" {
		t.Errorf("Expected Rule %q, got %q", "api-key", secret.Rule)
	}

	if secret.Line != 42 {
		t.Errorf("Expected Line 42, got %d", secret.Line)
	}
}

func TestNucleiResult(t *testing.T) {
	result := NucleiResult{
		TemplateID: "cve-2024-1234",
		Name:       "Test Vulnerability",
		Severity:   "high",
		Host:       "example.com",
		MatchedAt:  "https://example.com/api",
		Type:       "http",
	}

	if result.Severity != "high" {
		t.Errorf("Expected Severity %q, got %q", "high", result.Severity)
	}

	if result.TemplateID != "cve-2024-1234" {
		t.Errorf("Expected TemplateID %q, got %q", "cve-2024-1234", result.TemplateID)
	}
}
