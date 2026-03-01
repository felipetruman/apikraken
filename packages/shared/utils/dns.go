package utils

import (
	"context"
	"net"
	"sync"
	"time"
)

// DNSResult represents the result of a DNS lookup.
type DNSResult struct {
	Domain   string
	IPs      []string
	Error    error
	Duration time.Duration
	Cached   bool
}

// DNSResolver provides parallel DNS resolution with caching.
type DNSResolver struct {
	resolver *net.Resolver
	cache    *sync.Map
	timeout  time.Duration
}

// NewDNSResolver creates a new DNS resolver with caching.
func NewDNSResolver(timeout time.Duration) *DNSResolver {
	if timeout == 0 {
		timeout = 5 * time.Second
	}
	return &DNSResolver{
		resolver: &net.Resolver{
			PreferGo: true,
			Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
				d := net.Dialer{Timeout: timeout}
				return d.DialContext(ctx, network, address)
			},
		},
		cache:   &sync.Map{},
		timeout: timeout,
	}
}

// Resolve performs a DNS lookup for a single domain.
func (d *DNSResolver) Resolve(ctx context.Context, domain string) DNSResult {
	// Check cache first
	if cached, ok := d.cache.Load(domain); ok {
		return cached.(DNSResult)
	}

	start := time.Now()
	ctx, cancel := context.WithTimeout(ctx, d.timeout)
	defer cancel()

	ips, err := d.resolver.LookupHost(ctx, domain)
	duration := time.Since(start)

	result := DNSResult{
		Domain:   domain,
		IPs:      ips,
		Error:    err,
		Duration: duration,
		Cached:   false,
	}

	// Store in cache if successful
	if err == nil && len(ips) > 0 {
		d.cache.Store(domain, result)
	}

	return result
}

// ResolveDomains performs parallel DNS resolution for multiple domains.
func (d *DNSResolver) ResolveDomains(ctx context.Context, domains []string, concurrency int) []DNSResult {
	if concurrency <= 0 {
		concurrency = 50
	}

	results := make([]DNSResult, len(domains))
	var wg sync.WaitGroup
	semaphore := make(chan struct{}, concurrency)

	for i, domain := range domains {
		wg.Add(1)
		semaphore <- struct{}{}

		go func(idx int, dom string) {
			defer wg.Done()
			defer func() { <-semaphore }()

			results[idx] = d.Resolve(ctx, dom)
		}(i, domain)
	}

	wg.Wait()
	return results
}

// ClearCache clears the DNS cache.
func (d *DNSResolver) ClearCache() {
	d.cache = &sync.Map{}
}
