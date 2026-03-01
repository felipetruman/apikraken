package scanner

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/felipetruman/apikraken/apps/api/pkg/index"
	"github.com/felipetruman/apikraken/packages/shared/utils"
	log "github.com/sirupsen/logrus"
)

// AIService defines a known self-hosted AI service signature.
type AIService struct {
	Port       int
	Name       string
	Signatures []string
}

// DefaultAIServices returns the known self-hosted AI services.
func DefaultAIServices() []AIService {
	return []AIService{
		{11434, "Ollama", []string{"Ollama", "/api/tags"}},
		{8080, "llama.cpp / OpenWebUI", []string{"llama.cpp", "Open WebUI"}},
		{8000, "vLLM", []string{"vLLM"}},
		{3000, "OpenWebUI", []string{"Open WebUI"}},
		{8123, "Home Assistant", []string{"Home Assistant"}},
		{7860, "Gradio", []string{"gradio", "Gradio"}},
		{1234, "LM Studio", []string{"lm-studio", "LM Studio"}},
		{8096, "Jellyfin", []string{"Jellyfin"}},
	}
}

// SelfHostedAIHunter searches for exposed self-hosted AI services.
type SelfHostedAIHunter struct {
	client   *http.Client
	services []AIService
}

// NewAIHunter creates a SelfHostedAIHunter with defaults.
func NewAIHunter() *SelfHostedAIHunter {
	return &SelfHostedAIHunter{
		client:   utils.HTTPClient(10 * time.Second),
		services: DefaultAIServices(),
	}
}

// Hunt probes a target for all known self-hosted AI services.
func (h *SelfHostedAIHunter) Hunt(ctx context.Context, target string, results chan<- *index.Endpoint) {
	for _, svc := range h.services {
		url := fmt.Sprintf("http://%s:%d", target, svc.Port)

		req, err := http.NewRequestWithContext(ctx, "GET", url+"/", nil)
		if err != nil {
			continue
		}
		resp, err := h.client.Do(req)
		if err != nil {
			continue
		}
		body := utils.ReadLimitedBody(resp, 30*1024)
		resp.Body.Close()

		for _, sig := range svc.Signatures {
			if strings.Contains(body, sig) {
				ep := &index.Endpoint{
					URL:          url,
					Domain:       target,
					Port:         svc.Port,
					ToolType:     strings.ToLower(svc.Name),
					RiskScore:    9.7,
					IsWorking:    true,
					QualityScore: 9.2,
					Tags:         []string{"selfhosted-ai", strings.ToLower(svc.Name)},
					Source:       "ai-hunter",
				}
				log.WithFields(log.Fields{"url": url, "service": svc.Name}).Info("self-hosted AI detected")
				if results != nil {
					results <- ep
				}
				break
			}
		}
	}
}

// HuntFromHostPorts hunts AI services from discovered host:port pairs.
func (h *SelfHostedAIHunter) HuntFromHostPorts(ctx context.Context, hostPorts []index.HostPort, results chan<- *index.Endpoint) {
	var wg sync.WaitGroup
	sem := make(chan struct{}, 10) // Semaphore to limit concurrency
	seen := make(map[string]bool)

	for _, hp := range hostPorts {
		if seen[hp.Host] {
			continue
		}
		seen[hp.Host] = true

		wg.Add(1)
		sem <- struct{}{}
		go func(host string) {
			defer wg.Done()
			defer func() { <-sem }()
			log.WithField("host", host).Debug("Probing for AI services")
			h.Hunt(ctx, host, results)
		}(hp.Host)
	}
	wg.Wait()
}
