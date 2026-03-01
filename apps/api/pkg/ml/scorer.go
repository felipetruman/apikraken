package ml

import (
	"math"

	log "github.com/sirupsen/logrus"
)

// Scorer provides risk and quality scoring for endpoints.
// Stub implementation — ONNX runtime integration planned for v2.1.
type Scorer struct {
	enabled bool
}

func NewScorer(modelPath string) *Scorer {
	if modelPath == "" {
		log.Debug("ml scorer: no model, using heuristic")
		return &Scorer{enabled: false}
	}
	// TODO: load ONNX model via onnxruntime_go when ready
	return &Scorer{enabled: false}
}

func (s *Scorer) RiskScore(statusCode int, hasAuth bool, isAPI bool, port int) float64 {
	score := 0.0

	if !hasAuth {
		score += 4.0
	}
	if isAPI {
		score += 2.0
	}
	if statusCode == 200 {
		score += 1.5
	}

	// High-risk ports (AI services, admin panels)
	highRiskPorts := map[int]float64{
		11434: 2.5, // Ollama
		8080:  1.5, // llama.cpp
		8000:  1.5, // vLLM
		7860:  1.0, // Gradio
		9090:  1.0, // Prometheus
	}
	if bonus, ok := highRiskPorts[port]; ok {
		score += bonus
	}

	return math.Min(score, 10.0)
}

func (s *Scorer) QualityScore(statusCode int, bodyLen int, hasJSON bool, hasOpenAPI bool) float64 {
	score := 0.0

	if statusCode >= 200 && statusCode < 400 {
		score += 3.0
	}
	if hasJSON {
		score += 2.0
	}
	if hasOpenAPI {
		score += 3.0
	}
	if bodyLen > 100 {
		score += 1.0
	}
	if statusCode == 200 {
		score += 1.0
	}

	return math.Min(score, 10.0)
}
