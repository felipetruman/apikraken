package scanner

import (
	"context"
	"time"

	"github.com/felipetruman/apikraken/packages/shared/utils"
	log "github.com/sirupsen/logrus"
)

type AmassIntegrator struct{}

func (a *AmassIntegrator) EnumSubdomains(ctx context.Context, domain string, passive bool) ([]string, error) {
	args := []string{"enum", "-d", domain, "-timeout", "5"}
	if passive {
		args = append(args, "-passive")
	}

	lines, err := utils.RunCmdLines(ctx, "amass", args, 5*time.Minute)
	if err != nil {
		return nil, err
	}

	log.Infof("amass: %d subdomains for %s", len(lines), domain)
	return lines, nil
}
