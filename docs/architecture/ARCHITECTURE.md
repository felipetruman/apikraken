# ApiKraken Architecture

> Enterprise-grade API Security Scanner - "Shodan of APIs"

## System Overview

```mermaid
graph TB
    subgraph Clients
        CLI[CLI Tool]
        WEB[Web Dashboard]
        MOBILE[Mobile App]
    end

    subgraph API Gateway
        API[REST API Server]
        AUTH[Auth Middleware]
        RATE[Rate Limiter]
    end

    subgraph Core Services
        ORCH[Orchestrator]
        SCAN[Scanner Engine]
        VAL[Validator]
        CRAWL[Crawler]
    end

    subgraph External Tools
        SUBF[Subfinder]
        HTTPX[HTTPX]
        NUCLEI[Nuclei]
        KATANA[Katana]
        FFUF[FFUF]
    end

    subgraph Data Layer
        ES[Elasticsearch]
        REDIS[Redis Cache]
        DB[(SQLite/Postgres)]
    end

    subgraph AI/ML
        OLLAMA[Ollama/vLLM]
        SCORER[ML Scorer]
    end

    CLI --> API
    WEB --> API
    MOBILE --> API

    API --> AUTH
    AUTH --> RATE
    RATE --> ORCH

    ORCH --> SCAN
    ORCH --> VAL
    ORCH --> CRAWL

    SCAN --> SUBF
    SCAN --> HTTPX
    SCAN --> NUCLEI
    SCAN --> KATANA
    SCAN --> FFUF

    SCAN --> ES
    VAL --> REDIS
    ORCH --> DB

    VAL --> OLLAMA
    OLLAMA --> SCORER
```

## Data Flow

```mermaid
sequenceDiagram
    participant User
    participant CLI
    participant Orchestrator
    participant Scanner
    participant Validator
    participant AI
    participant Storage

    User->>CLI: kraken scan target.com
    CLI->>Orchestrator: Create scan job
    Orchestrator->>Scanner: Start reconnaissance

    Scanner->>Scanner: Subdomain discovery
    Scanner->>Scanner: Port scanning
    Scanner->>Scanner: Technology fingerprinting

    Scanner->>Validator: Send endpoints
    Validator->>AI: Analyze exposure risk
    AI-->>Validator: Risk score + recommendations

    Validator->>Storage: Store results
    Validator-->>CLI: Stream results
    CLI-->>User: Display findings
```

## Component Architecture

### Apps

| App | Technology | Purpose |
|-----|------------|---------|
| `apps/cli` | Go | Command-line interface for scanning operations |
| `apps/api` | Go | REST API server for web/mobile clients |
| `apps/worker` | Go | Background job processing |
| `apps/web` | Next.js 14 | Web dashboard for scan management |
| `apps/mobile` | React Native | Mobile app for on-the-go monitoring |

### Packages

| Package | Purpose |
|---------|---------|
| `packages/shared/utils` | Shared Go utilities (logging, validation, helpers) |
| `packages/sdk/go` | Go SDK for programmatic access |
| `packages/sdk/javascript` | JavaScript/TypeScript SDK |
| `packages/sdk/python` | Python SDK |

### Core Services

| Service | Description |
|---------|-------------|
| `scanner` | Orchestrates 10+ security tools (subfinder, httpx, nuclei, etc.) |
| `validator` | Smart API endpoint validation with scoring |
| `orchestrator` | Coordinates scan pipeline |
| `ai-hunter` | AI-powered exposure detection |
| `notifier` | Multi-channel notifications (Slack, Discord, Email) |
| `ml` | Machine learning scoring engine |

## Technology Stack

| Layer | Technology |
|-------|------------|
| **Language** | Go 1.24, TypeScript |
| **Frontend** | Next.js 14, React 19, Tailwind CSS |
| **Mobile** | React Native, Expo |
| **Database** | SQLite (dev), PostgreSQL (prod) |
| **Cache** | Redis |
| **Search** | Elasticsearch |
| **AI/ML** | Ollama, vLLM, OpenWebUI |
| **Container** | Docker, Docker Compose |
| **Orchestration** | Kubernetes (optional) |
| **CI/CD** | GitHub Actions |

## Architecture Decision Records

### ADR-001: Monorepo Structure

**Status:** Accepted

**Context:** Need to manage multiple apps (CLI, API, Web, Mobile) and shared packages efficiently.

**Decision:** Adopt monorepo structure with clear separation:
- `apps/` for deployable applications
- `packages/` for shared libraries
- `services/` for microservices
- `infra/` for infrastructure code

**Consequences:**
- (+) Unified versioning and dependency management
- (+) Easier code sharing between apps
- (-) Larger repository size
- (-) More complex CI/CD

### ADR-002: Go for Backend Services

**Status:** Accepted

**Context:** Need high-performance backend for security scanning with good concurrency support.

**Decision:** Use Go for all backend services (CLI, API, Worker).

**Consequences:**
- (+) Excellent concurrency with goroutines
- (+) Single binary deployment
- (+) Rich security tooling ecosystem
- (-) Stricter type system than Python

### ADR-003: Worker Pattern for Async Scanning

**Status:** Accepted

**Context:** Security scans can take minutes to hours. Need non-blocking execution.

**Decision:** Implement worker pattern with Redis queue for async job processing.

**Consequences:**
- (+) Non-blocking API responses
- (+) Horizontal scaling of workers
- (+) Job persistence and retry logic
- (-) Additional Redis dependency
- (-) More complex debugging

## Deployment Architecture

```mermaid
graph LR
    subgraph Development
        DEV[Local Docker Compose]
    end

    subgraph Production
        LB[Load Balancer]
        API1[API Pod 1]
        API2[API Pod 2]
        WORKER1[Worker Pod 1]
        WORKER2[Worker Pod 2]
    end

    subgraph Data
        PG[PostgreSQL]
        REDIS[Redis Cluster]
        ES[Elasticsearch Cluster]
    end

    DEV --> PG
    DEV --> REDIS

    LB --> API1
    LB --> API2
    API1 --> PG
    API2 --> PG
    WORKER1 --> REDIS
    WORKER2 --> REDIS
    WORKER1 --> ES
    WORKER2 --> ES
```

## Security Architecture

- **Authentication:** JWT-based with configurable expiry
- **Authorization:** Role-based access control (RBAC)
- **API Keys:** Scoped keys for programmatic access
- **Rate Limiting:** Per-endpoint configurable limits
- **Input Validation:** Strict input sanitization
- **Secrets:** Environment variables, never committed

## Monitoring & Observability

- **Metrics:** Prometheus + Grafana dashboards
- **Logging:** Structured JSON logs with levels
- **Tracing:** OpenTelemetry compatible
- **Alerting:** Configurable thresholds with notifications
