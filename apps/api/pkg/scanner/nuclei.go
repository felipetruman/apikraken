package scanner

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/felipetruman/apikraken/apps/api/pkg/index"
	"github.com/felipetruman/apikraken/packages/shared/utils"
	log "github.com/sirupsen/logrus"
)

// NucleiIntegrator wraps the Nuclei vulnerability scanner CLI.
type NucleiIntegrator struct {
	TemplatesDir string
	ResultsDir   string
	Severity     string
}

// NewNuclei creates a NucleiIntegrator with defaults.
func NewNuclei() *NucleiIntegrator {
	return &NucleiIntegrator{
		TemplatesDir: "nuclei-templates",
		ResultsDir:   "nuclei-results",
		Severity:     "critical,high,medium",
	}
}

// GenerateTemplate creates a custom Nuclei template for a gold endpoint.
func (n *NucleiIntegrator) GenerateTemplate(ep *index.Endpoint) error {
	if ep.QualityScore < 7.0 {
		return nil
	}
	_ = utils.EnsureDir(n.TemplatesDir)

	safeName := strings.NewReplacer("/", "_", ":", "_", ".", "_").Replace(ep.URL)
	tpl := fmt.Sprintf(`id: apikraken-%s

info:
  name: "ApiKraken Auto: %s"
  author: apikraken
  severity: critical
  tags: apikraken,auto-generated

http:
  - method: GET
    path:
      - "{{BaseURL}}"
    matchers:
      - type: status
        status:
          - %d
`, safeName, ep.URL, ep.StatusCode)

	filename := fmt.Sprintf("%s/apikraken-%s.yaml", n.TemplatesDir, safeName)
	return os.WriteFile(filename, []byte(tpl), 0644)
}

// RunOnGoldEndpoints generates templates and runs Nuclei on all gold endpoints.
func (n *NucleiIntegrator) RunOnGoldEndpoints(ctx context.Context, store *index.Store) error {
	_ = utils.EnsureDir(n.ResultsDir)
	gold := store.GetGoldEndpoints(7.0)
	if len(gold) == 0 {
		log.Warn("no gold endpoints for nuclei")
		return nil
	}

	log.Infof("nuclei: scanning %d gold endpoints", len(gold))
	for _, ep := range gold {
		_ = n.GenerateTemplate(ep)
	}

	var urls []string
	for _, ep := range gold {
		urls = append(urls, ep.URL)
	}
	targetsFile := fmt.Sprintf("%s/gold-targets.txt", n.ResultsDir)
	if err := utils.WriteLines(targetsFile, urls); err != nil {
		return fmt.Errorf("write targets: %w", err)
	}

	args := []string{"-list", targetsFile, "-severity", n.Severity, "-silent", "-no-color", "-o", fmt.Sprintf("%s/results.txt", n.ResultsDir)}
	if _, err := os.Stat(n.TemplatesDir); err == nil {
		args = append(args, "-t", n.TemplatesDir)
	}

	_, err := utils.RunCmd(ctx, "nuclei", args, 10*time.Minute)
	if err != nil {
		return fmt.Errorf("nuclei: %w", err)
	}
	log.Infof("nuclei complete → %s/results.txt", n.ResultsDir)
	return nil
}

// RunNucleiOnGold is a convenience function for the CLI.
func RunNucleiOnGold(ctx context.Context) error {
	store := index.NewStore("./output")
	return NewNuclei().RunOnGoldEndpoints(ctx, store)
}
