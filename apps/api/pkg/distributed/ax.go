package distributed

import (
	"encoding/json"
	"fmt"
)

// AxModule represents an Ax Framework module.
type AxModule struct {
	Name    string `json:"name"`
	Command string `json:"command"`
	Output  string `json:"output"`
	Flags   string `json:"flags"`
}

// GenerateAxModule generates the Ax module JSON.
func GenerateAxModule() AxModule {
	return AxModule{
		Name:    "apikraken",
		Command: "cat {{input}} | kraken validate - --output /tmp/kraken-{{uuid}}",
		Output:  "/tmp/kraken-{{uuid}}/all-endpoints.json",
		Flags:   "",
	}
}

// AxConfig holds Ax Framework configuration.
type AxConfig struct {
	Provider  string  `json:"provider"` // hetzner, digitalocean
	Instances int     `json:"instances"`
	MaxPrice  float64 `json:"max_price"`
}

// GenerateFleetScript generates a script to create Ax fleet.
func GenerateFleetScript(cfg AxConfig) string {
	script := fmt.Sprintf(`#!/bin/bash
# ApiKraken Ax Fleet Generator

# Create fleet
ax fleet new -i %d -s %s

# Install ApiKraken on all instances
ax exec "go install github.com/felipetruman/apikraken/cmd/kraken@latest"

# Run distributed scan
ax scan targets.txt -m apikraken -o results/

# Destroy fleet when done
ax fleet rm -f
`, cfg.Instances, cfg.Provider)

	return script
}

// DistributedScan coordinates scanning across multiple instances.
type DistributedScan struct {
	Config  AxConfig
	Targets []string
	Results chan ScanResult
}

// ScanResult represents a result from a distributed instance.
type ScanResult struct {
	InstanceID string         `json:"instance_id"`
	Endpoints  []EndpointInfo `json:"endpoints"`
	Error      string         `json:"error,omitempty"`
}

// EndpointInfo is a simplified endpoint for transmission.
type EndpointInfo struct {
	URL    string  `json:"url"`
	Status int     `json:"status"`
	Score  float64 `json:"score"`
}

// ToJSON converts module to JSON.
func (m AxModule) ToJSON() ([]byte, error) {
	return json.MarshalIndent(m, "", "  ")
}
