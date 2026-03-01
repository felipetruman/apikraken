package scanner

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/felipetruman/apikraken/apps/api/pkg/index"
	"github.com/felipetruman/apikraken/packages/shared/utils"
	log "github.com/sirupsen/logrus"
)

// NaabuIntegrator wraps the Naabu port scanner CLI.
type NaabuIntegrator struct{}

// Scan runs Naabu against targets and returns open host:port pairs.
func (n *NaabuIntegrator) Scan(ctx context.Context, targets []string, ports string) ([]index.HostPort, error) {
	tmpFile := "/tmp/kraken-naabu-targets.txt"
	if err := utils.WriteLines(tmpFile, targets); err != nil {
		return nil, fmt.Errorf("write targets: %w", err)
	}

	args := []string{"-list", tmpFile, "-p", ports, "-rate", "5000", "-silent"}

	lines, err := utils.RunCmdLines(ctx, "naabu", args, 5*time.Minute)
	if err != nil {
		return nil, fmt.Errorf("naabu: %w", err)
	}

	var results []index.HostPort
	for _, line := range lines {
		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 {
			continue
		}
		port := 0
		fmt.Sscanf(parts[1], "%d", &port)
		if port > 0 {
			results = append(results, index.HostPort{Host: parts[0], Port: port})
		}
	}

	log.Infof("naabu: %d open ports across %d targets", len(results), len(targets))
	return results, nil
}

// ScanAndHunt runs Naabu then hunts for self-hosted AI on discovered ports.
func (n *NaabuIntegrator) ScanAndHunt(ctx context.Context, targetsFile string, ports string) error {
	targets, err := utils.ReadLines(targetsFile)
	if err != nil {
		return fmt.Errorf("read targets: %w", err)
	}

	openPorts, err := n.Scan(ctx, targets, ports)
	if err != nil {
		return err
	}

	if len(openPorts) == 0 {
		log.Info("No open ports found, skipping AI hunt.")
		return nil
	}

	results := make(chan *index.Endpoint, 100)
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for ep := range results {
			log.WithFields(log.Fields{"url": ep.URL, "type": ep.ToolType}).Info("AI found")
		}
	}()

	log.Infof("Probing %d hosts for AI services...", len(openPorts))
	hunter := NewAIHunter()
	hunter.HuntFromHostPorts(ctx, openPorts, results)
	close(results)

	wg.Wait()
	log.Info("Scan complete")
	return nil
}
