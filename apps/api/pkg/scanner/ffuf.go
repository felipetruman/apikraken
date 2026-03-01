package scanner

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/felipetruman/apikraken/packages/shared/utils"
	log "github.com/sirupsen/logrus"
)

type FfufIntegrator struct {
	Wordlist string
}

type ffufOutput struct {
	Results []ffufResult `json:"results"`
}

type ffufResult struct {
	Input  map[string]string `json:"input"`
	URL    string            `json:"url"`
	Status int               `json:"status"`
	Length int               `json:"length"`
}

func NewFfuf() *FfufIntegrator {
	return &FfufIntegrator{
		Wordlist: "/usr/share/wordlists/seclists/Discovery/Web-Content/api-endpoints.txt",
	}
}

func (f *FfufIntegrator) BruteForce(ctx context.Context, target string) ([]string, error) {
	args := []string{
		"-u", fmt.Sprintf("%s/FUZZ", target),
		"-w", f.Wordlist,
		"-mc", "200,201,301,302,401,403",
		"-t", "80",
		"-timeout", "10",
		"-json",
		"-silent",
	}

	output, err := utils.RunCmd(ctx, "ffuf", args, 2*time.Minute)
	if err != nil {
		return nil, err
	}

	var result ffufOutput
	if json.Unmarshal([]byte(output), &result) != nil {
		return nil, fmt.Errorf("parse ffuf output")
	}

	var urls []string
	for _, r := range result.Results {
		urls = append(urls, r.URL)
	}

	log.Infof("ffuf: %d endpoints found on %s", len(urls), target)
	return urls, nil
}
