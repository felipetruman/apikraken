package scanner

import (
	"context"
	"fmt"
	"time"

	"github.com/felipetruman/apikraken/packages/shared/utils"
	log "github.com/sirupsen/logrus"
)

type KatanaIntegrator struct{}

func (k *KatanaIntegrator) Crawl(ctx context.Context, targets []string) ([]string, error) {
	tmpFile := "/tmp/kraken-katana-input.txt"
	if err := utils.WriteLines(tmpFile, targets); err != nil {
		return nil, fmt.Errorf("write input: %w", err)
	}

	args := []string{"-list", tmpFile, "-silent", "-depth", "3", "-concurrency", "20"}

	lines, err := utils.RunCmdLines(ctx, "katana", args, 3*time.Minute)
	if err != nil {
		return nil, err
	}

	log.Infof("katana: %d URLs crawled", len(lines))
	return lines, nil
}

type GauIntegrator struct{}

func (g *GauIntegrator) FetchHistorical(ctx context.Context, domain string) ([]string, error) {
	args := []string{"--subs", "--providers", "wayback,commoncrawl,otx", "--threads", "5", domain}

	lines, err := utils.RunCmdLines(ctx, "gau", args, 2*time.Minute)
	if err != nil {
		return nil, err
	}

	log.Infof("gau: %d historical URLs for %s", len(lines), domain)
	return lines, nil
}
