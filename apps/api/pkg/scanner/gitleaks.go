package scanner

import (
	"context"
	"encoding/json"
	"time"

	"github.com/felipetruman/apikraken/apps/api/pkg/index"
	"github.com/felipetruman/apikraken/packages/shared/utils"
	log "github.com/sirupsen/logrus"
)

type GitleaksIntegrator struct{}

func (g *GitleaksIntegrator) ScanDirectory(ctx context.Context, path string) ([]index.Secret, error) {
	args := []string{"detect", "--source", path, "--report-format", "json", "--no-banner", "--exit-code", "0"}

	output, err := utils.RunCmd(ctx, "gitleaks", args, 2*time.Minute)
	if err != nil {
		return nil, err
	}

	var secrets []index.Secret
	if output == "" {
		return secrets, nil
	}
	if json.Unmarshal([]byte(output), &secrets) != nil {
		log.Warn("gitleaks: could not parse output")
		return nil, nil
	}

	log.Infof("gitleaks: %d secrets found in %s", len(secrets), path)
	return secrets, nil
}
