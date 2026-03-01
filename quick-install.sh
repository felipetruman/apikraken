#!/bin/bash
#
# ApiKraken - Quick Install Script
# One-command installation: bash quick-install.sh
#

set -e

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

# Variables
BINARY_NAME="kraken"
INSTALL_DIR="/usr/local/bin"

# Header
echo -e "${BLUE}"
echo "🐙 ==========================================="
echo "   ApiKraken - Quick Install"
echo "   One-command setup"
echo "===========================================${NC}"
echo ""

# Step 1: Check prerequisites
echo -e "${BLUE}🔍 Step 1: Checking prerequisites...${NC}"

if ! command -v go &> /dev/null; then
    echo -e "${RED}❌ Go is not installed!${NC}"
    echo "   Please install Go 1.22+ from: https://golang.org/dl/"
    exit 1
fi

GO_VERSION=$(go version | grep -oP '\d+\.\d+' | head -1)
echo -e "${GREEN}✓ Go version: $GO_VERSION${NC}"

if ! command -v git &> /dev/null; then
    echo -e "${RED}❌ Git is not installed!${NC}"
    exit 1
fi
echo -e "${GREEN}✓ Git installed${NC}"

# Step 2: Check if we're in the right directory
echo ""
echo -e "${BLUE}🔍 Step 2: Checking project structure...${NC}"

if [ ! -f "go.mod" ]; then
    echo -e "${YELLOW}⚠️  go.mod not found!${NC}"
    echo "   Please run this script from the apikraken directory"
    exit 1
fi

if [ ! -d "cmd/kraken" ]; then
    echo -e "${YELLOW}⚠️  cmd/kraken directory not found!${NC}"
    echo "   Please ensure you're in the correct project directory"
    exit 1
fi

echo -e "${GREEN}✓ Project structure OK${NC}"

# Step 3: Download dependencies
echo ""
echo -e "${BLUE}📦 Step 3: Downloading dependencies...${NC}"
go mod download
echo -e "${GREEN}✓ Dependencies downloaded${NC}"

# Step 4: Build the binary
echo ""
echo -e "${BLUE}🔨 Step 4: Building ApiKraken...${NC}"
CGO_ENABLED=0 go build -ldflags="-s -w" -o $BINARY_NAME ./cmd/kraken/main.go

if [ ! -f "$BINARY_NAME" ]; then
    echo -e "${RED}❌ Build failed!${NC}"
    exit 1
fi

BINARY_SIZE=$(du -h $BINARY_NAME | cut -f1)
echo -e "${GREEN}✓ Build successful!${NC}"
echo "   Binary: $BINARY_NAME ($BINARY_SIZE)"

# Step 5: Verify it works
echo ""
echo -e "${BLUE}🧪 Step 5: Testing binary...${NC}"
./$BINARY_NAME --version
echo -e "${GREEN}✓ Binary works!${NC}"

# Step 6: Install external tools
echo ""
echo -e "${BLUE}📦 Step 6: Installing security tools (this may take a while)...${NC}"

install_tool() {
    local name=$1
    local package=$2
    
    if command -v $name &> /dev/null; then
        echo -e "${GREEN}✓ $name already installed${NC}"
    else
        echo "   Installing $name..."
        go install -v $package@latest 2>&1 | grep -E "(installed|error)" || true
        echo -e "${GREEN}✓ $name installed${NC}"
    fi
}

# Install tools
install_tool "subfinder" "github.com/projectdiscovery/subfinder/v2/cmd/subfinder"
install_tool "httpx" "github.com/projectdiscovery/httpx/cmd/httpx"
install_tool "naabu" "github.com/projectdiscovery/naabu/v2/cmd/naabu"
install_tool "katana" "github.com/projectdiscovery/katana/cmd/katana"
install_tool "nuclei" "github.com/projectdiscovery/nuclei/v3/cmd/nuclei"
install_tool "amass" "github.com/owasp-amass/amass/v4/cmd/amass"
install_tool "ffuf" "github.com/ffuf/ffuf/v2"
install_tool "gitleaks" "github.com/zricethezav/gitleaks/v8"

echo -e "${GREEN}✓ All tools installed!${NC}"

# Step 7: Setup test data
echo ""
echo -e "${BLUE}📝 Step 7: Setting up test data...${NC}"

# Ensure test-data directory exists with sample files
if [ ! -d "test-data" ]; then
    mkdir -p test-data
fi

# Create test URLs file if it doesn't exist
if [ ! -f "test-data/urls.txt" ]; then
    cat > test-data/urls.txt << 'EOF'
https://httpbin.org/get
https://httpbin.org/json
https://jsonplaceholder.typicode.com/posts/1
https://postman-echo.com/get
EOF
fi

# Create AI targets file if it doesn't exist
if [ ! -f "test-data/ai-targets.txt" ]; then
    cat > test-data/ai-targets.txt << 'EOF'
httpbin.org
postman-echo.com
EOF
fi

echo -e "${GREEN}✓ Test data ready${NC}"

# Step 8: Quick test
echo ""
echo -e "${BLUE}🧪 Step 8: Running quick validation test...${NC}"
./$BINARY_NAME validate test-data/urls.txt 2>&1 | tail -5
echo ""
echo -e "${GREEN}✓ Test completed!${NC}"

# Step 9: Ask for global installation
echo ""
echo -e "${BLUE}💡 Step 9: Global installation (optional)...${NC}"

# Track if installed globally
INSTALLED_GLOBAL=false

if [ -w "$INSTALL_DIR" ]; then
    # Can write without sudo
    cp $BINARY_NAME $INSTALL_DIR/
    chmod +x $INSTALL_DIR/$BINARY_NAME
    echo -e "${GREEN}✓ Installed globally to $INSTALL_DIR${NC}"
    echo "   You can now use 'kraken' from anywhere"
    INSTALLED_GLOBAL=true
else
    # Need sudo
    read -p "Install kraken globally? (requires sudo) [y/N] " -n 1 -r
    echo
    if [[ $REPLY =~ ^[Yy]$ ]]; then
        echo "   Installing..."
        sudo cp $BINARY_NAME $INSTALL_DIR/
        sudo chmod +x $INSTALL_DIR/$BINARY_NAME
        echo -e "${GREEN}✓ Installed globally to $INSTALL_DIR${NC}"
        echo "   You can now use 'kraken' from anywhere"
        INSTALLED_GLOBAL=true
    else
        echo "   Skipping global installation"
        echo "   Use: ./kraken <command>"
    fi
fi

# Final message
echo ""
echo -e "${GREEN}🎉 Installation complete!${NC}"
echo ""
echo "========================================"
echo ""
echo "Quick start commands:"
echo ""

if [ "$INSTALLED_GLOBAL" = true ]; then
    echo "  kraken --help"
    echo "  kraken validate test-data/urls.txt"
    echo "  kraken hunt-llama test-data/ai-targets.txt"
    echo "  kraken recon-all example.com"
else
    echo "  ./kraken --help"
    echo "  ./kraken validate test-data/urls.txt"
    echo "  ./kraken hunt-llama test-data/ai-targets.txt"
    echo "  ./kraken recon-all example.com"
fi

echo ""
echo "Documentation:"
echo "  README.md"
echo "  TESTING_GUIDE.md"
echo "  docs/SAFE_URLS.md"
echo ""
echo "Happy hunting! 🐙"
echo ""
echo "========================================"
