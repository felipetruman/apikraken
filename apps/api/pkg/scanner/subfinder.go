package scanner

import (
	"context"
	"time"

	"github.com/felipetruman/apikraken/packages/shared/utils"
	log "github.com/sirupsen/logrus"
)

type SubfinderIntegrator struct{}

func (s *SubfinderIntegrator) EnumSubdomains(ctx context.Context, domain string) ([]string, error) {
	args := []string{"-d", domain, "-silent", "-all"}

	lines, err := utils.RunCmdLines(ctx, "subfinder", args, 2*time.Minute)
	if err != nil {
		return nil, err
	}

	log.Infof("subfinder: %d subdomains for %s", len(lines), domain)
	return lines, nil
}
