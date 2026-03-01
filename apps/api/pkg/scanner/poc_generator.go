package scanner

import (
	"fmt"
	"os"
	"strings"

	"github.com/felipetruman/apikraken/apps/api/pkg/index"
	"github.com/felipetruman/apikraken/packages/shared/utils"
	log "github.com/sirupsen/logrus"
)

type PoCGenerator struct {
	OutputDir string
}

func NewPoCGenerator() *PoCGenerator {
	return &PoCGenerator{OutputDir: "pocs"}
}

func (p *PoCGenerator) Generate(ep *index.Endpoint) error {
	_ = utils.EnsureDir(p.OutputDir)

	var script string
	switch {
	case strings.Contains(ep.ToolType, "ollama"):
		script = p.ollamaPoC(ep)
	case strings.Contains(ep.ToolType, "llama"):
		script = p.llamaPoC(ep)
	case strings.Contains(ep.ToolType, "vllm"):
		script = p.vllmPoC(ep)
	case strings.Contains(ep.ToolType, "openwebui"):
		script = p.openwebuiPoC(ep)
	default:
		script = p.genericPoC(ep)
	}

	safeName := strings.NewReplacer("/", "_", ":", "_", ".", "_").Replace(ep.URL)
	filename := fmt.Sprintf("%s/poc-%s.sh", p.OutputDir, safeName)

	if err := os.WriteFile(filename, []byte(script), 0755); err != nil {
		return fmt.Errorf("write poc: %w", err)
	}

	log.WithField("file", filename).Info("PoC generated")
	return nil
}

func (p *PoCGenerator) GenerateAll(endpoints []*index.Endpoint) int {
	count := 0
	for _, ep := range endpoints {
		if ep.QualityScore >= 7.0 {
			if err := p.Generate(ep); err == nil {
				count++
			}
		}
	}
	log.Infof("generated %d PoCs", count)
	return count
}

func (p *PoCGenerator) ollamaPoC(ep *index.Endpoint) string {
	return fmt.Sprintf(`#!/bin/bash
# PoC: Ollama API Exposed — %s
# Risk: 9.7/10 — Full model access without auth

echo "[*] Target: %s"
echo "[*] Listing models..."
curl -s %s/api/tags | jq '.models[].name'

echo "[*] Testing chat endpoint..."
curl -s %s/api/chat -d '{"model":"llama2","messages":[{"role":"user","content":"Hello"}]}' | jq .

echo "[*] Pulling model (model theft PoC)..."
echo "curl %s/api/pull -d '{\"name\":\"llama2\"}'"

echo "[!] IMPACT: Full unauthenticated access to AI models"
`, ep.URL, ep.URL, ep.URL, ep.URL, ep.URL)
}

func (p *PoCGenerator) llamaPoC(ep *index.Endpoint) string {
	return fmt.Sprintf(`#!/bin/bash
# PoC: llama.cpp Server Exposed — %s
echo "[*] Target: %s"
curl -s %s/v1/models | jq .
curl -s %s/completion -d '{"prompt":"Hello","n_predict":50}' | jq .
`, ep.URL, ep.URL, ep.URL, ep.URL)
}

func (p *PoCGenerator) vllmPoC(ep *index.Endpoint) string {
	return fmt.Sprintf(`#!/bin/bash
# PoC: vLLM Server Exposed — %s
echo "[*] Target: %s"
curl -s %s/v1/models | jq .
curl -s %s/v1/completions -d '{"model":"default","prompt":"Hello","max_tokens":50}' | jq .
`, ep.URL, ep.URL, ep.URL, ep.URL)
}

func (p *PoCGenerator) openwebuiPoC(ep *index.Endpoint) string {
	return fmt.Sprintf(`#!/bin/bash
# PoC: Open WebUI Exposed — %s
echo "[*] Target: %s"
curl -sI %s | head -20
curl -s %s/api/v1/auths/signin -d '{"email":"admin@example.com","password":"admin"}' | jq .
`, ep.URL, ep.URL, ep.URL, ep.URL)
}

func (p *PoCGenerator) genericPoC(ep *index.Endpoint) string {
	return fmt.Sprintf(`#!/bin/bash
# PoC: API Endpoint Exposed — %s
# Quality: %.1f | Risk: %.1f
echo "[*] Target: %s"
curl -sI %s | head -20
curl -s %s | head -100
`, ep.URL, ep.QualityScore, ep.RiskScore, ep.URL, ep.URL, ep.URL)
}
