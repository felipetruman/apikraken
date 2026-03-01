# 🐙 ApiKraken - API Security Scanner

[![CI/CD](https://img.shields.io/github/actions/workflow/status/felipetruman/apikraken/ci.yml?branch=main)](https://github.com/felipetruman/apikraken/actions)
[![Go Version](https://img.shields.io/badge/go-1.22+-00ADD8?style=flat-square&logo=go)](https://golang.org/)
[![License](https://img.shields.io/badge/license-MIT-blue?style=flat-square)](LICENSE)
[![Version](https://img.shields.io/badge/version-2.0.0-green?style=flat-square)]()
[![Docker](https://img.shields.io/badge/docker-ready-blue?style=flat-square&logo=docker)]()

> **The "Shodan of APIs" - Automated reconnaissance, AI exposure detection, and vulnerability scanning in one command**

## 🎯 What is ApiKraken?

ApiKraken is an **automated offensive security tool** that replaces 10+ separate security tools with a single CLI command. It performs complete reconnaissance, discovers exposed APIs, hunts for vulnerable AI services, and generates proof-of-concept exploits automatically.

### Key Features

- **🔍 Complete Recon Pipeline** - One command runs: subdomain enumeration, live host detection, port scanning, web crawling, brute force, secrets scanning, and vulnerability assessment
- **🤖 AI Exposure Detection** - Automatically hunts for exposed AI services (Ollama, vLLM, OpenWebUI) that could be exploited
- **✅ Smart API Validation** - Tests endpoints and scores them by quality, filtering "gold" APIs from noise
- **🎯 Automated PoC Generation** - Creates executable exploit scripts for discovered vulnerabilities
- **⚡ Speed** - What takes hours manually takes ~3 minutes with ApiKraken

### Use Cases

| Scenario                | Command                                           | Result                              |
| ----------------------- | ------------------------------------------------- | ----------------------------------- |
| **Bug Bounty**          | `kraken recon-all target.com`                     | Complete attack surface mapping     |
| **API Discovery**       | `kraken validate endpoints.txt`                   | Identify working, high-quality APIs |
| **AI Security**         | `kraken hunt-llama company.com`                   | Find exposed AI services            |
| **Penetration Testing** | Full automated pipeline with 10+ integrated tools |

### Integrated Tools

ApiKraken orchestrates industry-standard security tools:

- **Recon**: Amass, Subfinder, httpx, gau
- **Scanning**: Naabu (port scan), Katana (crawler), FFUF (brute force)
- **Security**: Gitleaks (secrets), Nuclei (vulnerabilities)

## 🚀 Quick Start (One Command!)

```bash
# Clone and install everything automatically
git clone https://github.com/felipetruman/apikraken.git && cd apikraken && bash quick-install.sh
```

That's it! The script will:

- ✅ Check dependencies
- ✅ Build the binary
- ✅ Install security tools (subfinder, httpx, nuclei, etc.)
- ✅ Create test data
- ✅ Run a validation test
- ✅ Optionally install globally

### Alternative: Manual Installation

```bash
# If you prefer manual steps:
make godtier          # Build optimized binary
make tools            # Install external tools
./kraken --version    # Test it works
```

## 🌍 Add to PATH (Optional)

After installation, add kraken to your PATH to use it from anywhere without `./`:

### Option 1: Install globally (Recommended)

```bash
make install          # Copies kraken to /usr/local/bin
kraken --version      # Now works from anywhere!
```

### Option 2: Add project directory to PATH

```bash
# Add to your shell profile (~/.bashrc, ~/.zshrc, etc.)
export PATH="$PATH:/path/to/apikraken"

# Then reload your shell
source ~/.bashrc    # or source ~/.zshrc

# Test
kraken --version
```

### Option 3: Create symlink

```bash
# Create symlink (no sudo needed if you own the directory)
ln -s /path/to/apikraken/kraken ~/.local/bin/kraken

# Or with sudo for system-wide access
sudo ln -s /path/to/apikraken/kraken /usr/local/bin/kraken

# Test
kraken --version
```

## 🎯 Usage Examples

```bash
# Validate a list of URLs
kraken validate urls.txt

# Hunt for exposed AI services
kraken hunt-llama targets.txt

# Full reconnaissance pipeline
kraken recon-all example.com

# Run Nuclei on discovered endpoints
kraken nuclei
```

## 📁 Project Structure

```
apikraken/
├── cmd/kraken/           # CLI entrypoint
├── pkg/                  # Core Go packages
│   ├── scanner/         # Security scanners (subfinder, httpx, naabu, etc.)
│   ├── validator/       # Endpoint validation
│   ├── orchestrator/    # Pipeline orchestration
│   ├── auth/            # Authentication
│   ├── cache/           # Caching layer
│   ├── crawler/         # Web crawler
│   ├── secrets/         # Secret detection
│   ├── utils/           # Utilities
│   └── ...
├── frontend/            # Next.js web application
├── mobile/              # React Native mobile app
├── docker/              # Docker configurations
├── scripts/             # Deployment scripts
├── configs/             # Configuration files
├── docs/                # Documentation
├── docker-compose.yml           # Local development
├── docker-compose.prod.yml      # Production deployment
├── go.mod               # Go module definition
└── Makefile             # Build automation
```

## 🛠️ Development

```bash
# Build the CLI
make build

# Build optimized binary (production)
make godtier

# Install globally
make install

# Run tests
make test

# Install external tools (subfinder, httpx, nuclei, etc.)
make tools

# Start development mode
make dev

# Clean build artifacts
make clean
```

## 📚 Documentation

- [Architecture Proposal](docs/ARCHITECTURE_PROPOSAL.md) - Future architecture plans
- [Safe URLs for Testing](docs/SAFE_URLS.md) - Ethical testing guidelines
- [Contributing Guidelines](CONTRIBUTING.md)
- [Security Policy](SECURITY.md)

## 🤝 Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for details.

## 📄 License

MIT License - see [LICENSE](LICENSE) for details.
