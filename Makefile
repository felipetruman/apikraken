BINARY=kraken
PKG=./apps/cli/cmd/kraken
OUTPUT_DIR=./output

.PHONY: all build test clean godtier install tools

all: build

build:
	go build -o $(BINARY) $(PKG)

godtier:
	CGO_ENABLED=0 go build -ldflags="-s -w" -o $(BINARY) $(PKG)
	@echo "Binary: $(BINARY) ($$(du -h $(BINARY) | cut -f1))"

dev:
	go run $(PKG) --verbose

test:
	go test ./...

clean:
	rm -f $(BINARY)
	rm -rf $(OUTPUT_DIR) nuclei-results

install: godtier
	cp $(BINARY) /usr/local/bin/$(BINARY)

deps:
	go mod tidy
	go mod download

lint:
	golangci-lint run ./...

tools:
	go install -v github.com/projectdiscovery/subfinder/v2/cmd/subfinder@latest
	go install -v github.com/projectdiscovery/httpx/cmd/httpx@latest
	go install -v github.com/projectdiscovery/naabu/v2/cmd/naabu@latest
	go install -v github.com/projectdiscovery/katana/cmd/katana@latest
	go install -v github.com/projectdiscovery/nuclei/v3/cmd/nuclei@latest
	go install -v github.com/owasp-amass/amass/v4/cmd/amass@latest
	go install -v github.com/ffuf/ffuf/v2@latest
	go install -v github.com/zricethezav/gitleaks/v8@latest
