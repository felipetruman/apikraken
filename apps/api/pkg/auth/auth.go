package auth

import (
	"fmt"
	"net/http"
	"os"

	"gopkg.in/yaml.v3"
)

// Credentials holds authentication methods.
type Credentials struct {
	Cookie    string            `yaml:"cookie"`
	Bearer    string            `yaml:"bearer"`
	BasicUser string            `yaml:"basic_user"`
	BasicPass string            `yaml:"basic_pass"`
	APIKey    string            `yaml:"api_key"`
	Headers   map[string]string `yaml:"headers"`
}

// AuthProvider applies authentication to requests.
type AuthProvider struct {
	creds Credentials
}

// LoadCredentials loads auth from YAML file.
func LoadCredentials(path string) (*AuthProvider, error) {
	if path == "" {
		path = "configs/auth.yaml"
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read auth file: %w", err)
	}

	var creds Credentials
	if err := yaml.Unmarshal(data, &creds); err != nil {
		return nil, fmt.Errorf("parse auth file: %w", err)
	}

	return &AuthProvider{creds: creds}, nil
}

// Apply modifies a request to include authentication.
func (a *AuthProvider) Apply(req *http.Request) {
	if a == nil {
		return
	}

	if a.creds.Cookie != "" {
		req.Header.Set("Cookie", a.creds.Cookie)
	}

	if a.creds.Bearer != "" {
		req.Header.Set("Authorization", "Bearer "+a.creds.Bearer)
	}

	if a.creds.BasicUser != "" && a.creds.BasicPass != "" {
		req.SetBasicAuth(a.creds.BasicUser, a.creds.BasicPass)
	}

	if a.creds.APIKey != "" {
		req.Header.Set("X-API-Key", a.creds.APIKey)
	}

	for k, v := range a.creds.Headers {
		req.Header.Set(k, v)
	}
}

// HasAuth returns true if any auth method is configured.
func (a *AuthProvider) HasAuth() bool {
	if a == nil {
		return false
	}
	return a.creds.Cookie != "" || a.creds.Bearer != "" ||
		a.creds.BasicUser != "" || a.creds.APIKey != ""
}
