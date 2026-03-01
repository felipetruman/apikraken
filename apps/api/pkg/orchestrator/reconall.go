package orchestrator

import (
	"context"
	"fmt"
	"time"

	"github.com/felipetruman/apikraken/apps/api/pkg/index"
	"github.com/felipetruman/apikraken/apps/api/pkg/scanner"
	"github.com/felipetruman/apikraken/packages/shared/utils"
	"github.com/felipetruman/apikraken/apps/api/pkg/validator"
	log "github.com/sirupsen/logrus"
	"golang.org/x/sync/errgroup"
)

type ReconAll struct {
	Domain    string
	OutputDir string
	Ports     string
	store     *index.Store
	dedup     *utils.BloomDedup
	tools     map[string]bool
}

func New(domain, outputDir, ports string) *ReconAll {
	return &ReconAll{
		Domain:    domain,
		OutputDir: outputDir,
		Ports:     ports,
		store:     index.NewStore(outputDir),
		dedup:     utils.NewBloomDedup(1_000_000, 0.01),
		tools:     make(map[string]bool),
	}
}

func (r *ReconAll) checkTools() {
	toolsToCheck := []string{"amass", "subfinder", "httpx", "naabu", "katana", "gau", "ffuf", "gitleaks", "nuclei"}
	missingTools := utils.CheckTools(toolsToCheck) // Returns MISSING tools

	// Start with all tools available, then mark missing ones as false.
	r.tools = make(map[string]bool)
	for _, tool := range toolsToCheck {
		r.tools[tool] = true
	}
	for _, tool := range missingTools {
		r.tools[tool] = false
	}

	for tool, found := range r.tools {
		if !found {
			log.Warnf("%s not found, steps using it will be skipped", tool)
		}
	}
}

func logStep(name string, step func()) {
	start := time.Now()
	log.Info(name)
	step()
	elapsed := time.Since(start)
	log.Infof("%s complete in %s", name, elapsed.Round(time.Second))
}

func (r *ReconAll) Run(ctx context.Context) error {
	start := time.Now()
	log.Infof("=== KRAKEN RECON-ALL: %s ===", r.Domain)

	r.checkTools()

	var subs []string
	var liveEndpoints []*index.Endpoint
	var openPorts []index.HostPort

	logStep("[1/10] Subdomain enumeration...", func() {
		subs = r.enumSubdomains(ctx)
	})

	logStep("[2/10] Live host probing...", func() {
		if r.tools["httpx"] {
			liveEndpoints = r.probeLiveHosts(ctx, subs)
		} else {
			log.Warn("httpx not found, skipping live host probing")
		}
	})

	logStep("[3/10] Port scanning...", func() {
		if r.tools["naabu"] {
			openPorts = r.scanPorts(ctx, subs)
		} else {
			log.Warn("naabu not found, skipping port scanning")
		}
	})

	logStep("[4/10] Crawling + historical URLs...", func() {
		r.crawlURLs(ctx, subs)
	})

	logStep("[5/10] Directory brute force...", func() {
		if r.tools["ffuf"] {
			r.bruteForce(ctx, liveEndpoints)
		} else {
			log.Warn("ffuf not found, skipping brute force")
		}
	})

	logStep("[6/10] Secrets scanning...", func() {
		if r.tools["gitleaks"] {
			r.scanSecrets(ctx)
		} else {
			log.Warn("gitleaks not found, skipping secrets scan")
		}
	})

	logStep("[7/10] Hunting self-hosted AI...", func() {
		if r.tools["naabu"] { // Depends on naabu for open ports
			r.huntAI(ctx, openPorts)
		} else {
			log.Warn("naabu not found, skipping AI hunt")
		}
	})

	logStep("[8/10] Validating endpoints...", func() {
		r.validateAll(ctx)
	})

	logStep("[9/10] Running Nuclei...", func() {
		if r.tools["nuclei"] {
			r.runNuclei(ctx)
		} else {
			log.Warn("nuclei not found, skipping nuclei scan")
		}
	})

	logStep("[10/10] Generating PoCs...", func() {
		r.generatePoCs()
	})

	// Export results
	_ = r.store.ExportJSON("all-endpoints.json")

	elapsed := time.Since(start)
	log.Infof("=== RECON-ALL COMPLETE === %d endpoints | %s elapsed", r.store.Count(), elapsed.Round(time.Second))
	return nil
}

func (r *ReconAll) enumSubdomains(ctx context.Context) []string {
	var allSubs []string
	subChan := make(chan string)

	g, ctx := errgroup.WithContext(ctx)

	// Amass
	if r.tools["amass"] {
		g.Go(func() error {
			amass := &scanner.AmassIntegrator{}
			subs, err := amass.EnumSubdomains(ctx, r.Domain, false)
			if err != nil {
				return fmt.Errorf("amass failed: %w", err)
			}
			for _, s := range subs {
				subChan <- s
			}
			return nil
		})
	}

	// Subfinder
	if r.tools["subfinder"] {
		g.Go(func() error {
			subfinder := &scanner.SubfinderIntegrator{}
			subs, err := subfinder.EnumSubdomains(ctx, r.Domain)
			if err != nil {
				return fmt.Errorf("subfinder failed: %w", err)
			}
			for _, s := range subs {
				subChan <- s
			}
			return nil
		})
	}

	go func() {
		if err := g.Wait(); err != nil {
			log.Warnf("subdomain enumeration error: %v", err)
		}
		close(subChan)
	}()

	for s := range subChan {
		allSubs = append(allSubs, s)
	}

	// Dedup
	var unique []string
	for _, s := range allSubs {
		if !r.dedup.SeenOrAdd(s) {
			unique = append(unique, s)
		}
	}

	log.Infof("subdomains: %d unique (from %d total)", len(unique), len(allSubs))
	return unique
}

func (r *ReconAll) probeLiveHosts(ctx context.Context, subs []string) []*index.Endpoint {
	httpx := &scanner.HttpxIntegrator{}
	eps, err := httpx.ProbeLiveHosts(ctx, subs)
	if err != nil {
		log.Warnf("httpx: %v", err)
		return nil
	}
	for _, ep := range eps {
		r.store.IndexEndpoint(ep)
	}
	return eps
}

func (r *ReconAll) scanPorts(ctx context.Context, targets []string) []index.HostPort {
	naabu := &scanner.NaabuIntegrator{}
	ports, err := naabu.Scan(ctx, targets, r.Ports)
	if err != nil {
		log.Warnf("naabu: %v", err)
		return nil
	}
	return ports
}

func (r *ReconAll) crawlURLs(ctx context.Context, targets []string) {
	katana := &scanner.KatanaIntegrator{}
	urls, _ := katana.Crawl(ctx, targets)
	for _, u := range urls {
		if !r.dedup.SeenOrAdd(u) {
			r.store.IndexEndpoint(&index.Endpoint{URL: u, Source: "katana"})
		}
	}

	gau := &scanner.GauIntegrator{}
	historical, _ := gau.FetchHistorical(ctx, r.Domain)
	for _, u := range historical {
		if !r.dedup.SeenOrAdd(u) {
			r.store.IndexEndpoint(&index.Endpoint{URL: u, Source: "gau"})
		}
	}
}

func (r *ReconAll) bruteForce(ctx context.Context, endpoints []*index.Endpoint) {
	ffuf := scanner.NewFfuf()
	for _, ep := range endpoints {
		if !ep.IsWorking {
			continue
		}
		urls, err := ffuf.BruteForce(ctx, ep.URL)
		if err != nil {
			continue
		}
		for _, u := range urls {
			if !r.dedup.SeenOrAdd(u) {
				r.store.IndexEndpoint(&index.Endpoint{URL: u, Source: "ffuf", Domain: ep.Domain})
			}
		}
	}
}

func (r *ReconAll) scanSecrets(ctx context.Context) {
	gl := &scanner.GitleaksIntegrator{}
	secrets, err := gl.ScanDirectory(ctx, ".")
	if err != nil {
		log.Warnf("gitleaks: %v", err)
		return
	}
	for _, s := range secrets {
		log.WithFields(log.Fields{"file": s.File, "rule": s.Rule}).Warn("secret found")
	}
}

func (r *ReconAll) huntAI(ctx context.Context, openPorts []index.HostPort) {
	hunter := scanner.NewAIHunter()
	results := make(chan *index.Endpoint, 100)

	go func() {
		hunter.HuntFromHostPorts(ctx, openPorts, results)
		close(results)
	}()

	for ep := range results {
		r.store.IndexEndpoint(ep)
	}
}

func (r *ReconAll) validateAll(ctx context.Context) {
	svc := validator.New(7.0)
	results := make(chan *index.Endpoint, 100)

	go func() {
		for _, ep := range r.store.GetAll() {
			svc.TestEndpoint(ctx, ep, results)
		}
		close(results)
	}()

	for ep := range results {
		r.store.IndexEndpoint(ep)
	}
}

func (r *ReconAll) runNuclei(ctx context.Context) {
	nuclei := scanner.NewNuclei()
	nuclei.ResultsDir = fmt.Sprintf("%s/nuclei-results", r.OutputDir)
	if err := nuclei.RunOnGoldEndpoints(ctx, r.store); err != nil {
		log.Warnf("nuclei: %v", err)
	}
}

func (r *ReconAll) generatePoCs() {
	poc := scanner.NewPoCGenerator()
	poc.OutputDir = fmt.Sprintf("%s/pocs", r.OutputDir)
	poc.GenerateAll(r.store.GetGoldEndpoints(7.0))
}
