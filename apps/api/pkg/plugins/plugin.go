package plugins

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
)

// Plugin defines the interface for plugins.
type Plugin interface {
	Name() string
	Version() string
	Init(config map[string]interface{}) error
	OnCrawl(ctx context.Context, url string) error
	OnSecretFound(ctx context.Context, secretType, value, url string) error
	OnEndpointFound(ctx context.Context, endpoint interface{}) error
}

// Manager manages loaded plugins.
type Manager struct {
	plugins []Plugin
}

// NewManager creates a new plugin manager.
func NewManager() *Manager {
	return &Manager{
		plugins: make([]Plugin, 0),
	}
}

// LoadPlugins loads all plugins from the plugins directory.
func (m *Manager) LoadPlugins(dir string) error {
	if dir == "" {
		dir = "./plugins"
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("read plugins dir: %w", err)
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		ext := filepath.Ext(entry.Name())
		if ext != ".wasm" {
			continue
		}

		// WASM plugin loading would go here
		// For now, stub implementation
		fmt.Printf("Found plugin: %s\n", entry.Name())
	}

	return nil
}

// Register registers a plugin.
func (m *Manager) Register(p Plugin) {
	m.plugins = append(m.plugins, p)
}

// OnCrawl triggers OnCrawl for all plugins.
func (m *Manager) OnCrawl(ctx context.Context, url string) {
	for _, p := range m.plugins {
		_ = p.OnCrawl(ctx, url)
	}
}

// OnSecretFound triggers OnSecretFound for all plugins.
func (m *Manager) OnSecretFound(ctx context.Context, secretType, value, url string) {
	for _, p := range m.plugins {
		_ = p.OnSecretFound(ctx, secretType, value, url)
	}
}

// NativePlugin is a native Go plugin.
type NativePlugin struct {
	name    string
	version string
}

// Name returns plugin name.
func (p *NativePlugin) Name() string { return p.name }

// Version returns plugin version.
func (p *NativePlugin) Version() string { return p.version }

// Init initializes the plugin.
func (p *NativePlugin) Init(config map[string]interface{}) error { return nil }

// OnCrawl handles crawl events.
func (p *NativePlugin) OnCrawl(ctx context.Context, url string) error { return nil }

// OnSecretFound handles secret events.
func (p *NativePlugin) OnSecretFound(ctx context.Context, secretType, value, url string) error {
	return nil
}

// OnEndpointFound handles endpoint events.
func (p *NativePlugin) OnEndpointFound(ctx context.Context, endpoint interface{}) error {
	return nil
}
