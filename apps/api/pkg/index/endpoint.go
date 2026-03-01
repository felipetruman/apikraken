package index

import (
	"time"
)

// Endpoint represents a discovered API endpoint with metadata.
type Endpoint struct {
	URL          string    `json:"url"`
	Domain       string    `json:"domain"`
	IP           string    `json:"ip,omitempty"`
	Port         int       `json:"port,omitempty"`
	StatusCode   int       `json:"status_code,omitempty"`
	ContentType  string    `json:"content_type,omitempty"`
	Title        string    `json:"title,omitempty"`
	Tech         []string  `json:"tech,omitempty"`
	ToolType     string    `json:"tool_type,omitempty"`
	RiskScore    float64   `json:"risk_score"`
	QualityScore float64   `json:"quality_score"`
	IsWorking    bool      `json:"is_working"`
	Tags         []string  `json:"tags"`
	Source       string    `json:"source,omitempty"`
	DiscoveredAt time.Time `json:"discovered_at"`
}

// ScanResult holds all results from a scan phase.
type ScanResult struct {
	Subdomains []string    `json:"subdomains,omitempty"`
	LiveHosts  []string    `json:"live_hosts,omitempty"`
	OpenPorts  []HostPort  `json:"open_ports,omitempty"`
	URLs       []string    `json:"urls,omitempty"`
	Endpoints  []*Endpoint `json:"endpoints,omitempty"`
	Secrets    []Secret    `json:"secrets,omitempty"`
}

// HostPort pairs a host with an open port.
type HostPort struct {
	Host string `json:"host"`
	Port int    `json:"port"`
}

// Secret represents a leaked credential or secret.
type Secret struct {
	File      string `json:"file"`
	Rule      string `json:"rule"`
	Match     string `json:"match"`
	Line      int    `json:"line"`
	Commit    string `json:"commit,omitempty"`
	StartLine int    `json:"start_line"`
	EndLine   int    `json:"end_line"`
}

// NucleiResult represents a single Nuclei finding.
type NucleiResult struct {
	TemplateID string `json:"template-id"`
	Name       string `json:"info.name"`
	Severity   string `json:"info.severity"`
	Host       string `json:"host"`
	MatchedAt  string `json:"matched-at"`
	Type       string `json:"type"`
}
