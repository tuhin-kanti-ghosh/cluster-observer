# Cluster Observer

**Kubernetes cluster observability platform — cost, health, logs, and root-cause analysis in a single self-hosted service.**

> **Status: Under active development.** Core components are implemented and tested, but the project is not yet production-ready. APIs may change, and several planned features are not yet implemented. See [Future Scope](#future-scope) for the roadmap.

---

## Overview

Cluster Observer aggregates telemetry from your Kubernetes cluster — metrics (Prometheus), logs (Loki), and cost allocation (OpenCost) — into a unified API and dashboard. It provides:

- **Cost visibility** — Query OpenCost allocation APIs by window (1h/24h/7d/30d) and aggregate (namespace, service, cluster, node, controller)
- **Health monitoring** — Prometheus-backed health checks with configurable rules
- **Log correlation** — Loki integration for structured log queries tied to incidents
- **Root-cause analysis** — Automated signal correlation and incident fingerprinting
- **Incident lifecycle** — Persistent incident store with status tracking, resolution, and root-cause attachment
- **Alerting** — Slack, Microsoft Teams, and email notifications (pluggable)

---

## Architecture

```
cluster-observer/
├── cmd/observer            # Main service entry point (HTTP server, graceful shutdown)
├── internal/
│   ├── alerting            # Notification dispatch (Slack, Teams, SMTP) — stub
│   ├── api                 # REST handlers (to be implemented)
│   ├── config              # Environment-based configuration loader
│   ├── cost                # OpenCost allocation client with validation
│   ├── health              # Prometheus health rule evaluation — stub
│   ├── rca                 # Root-cause analysis engine — stub
│   ├── store               # JSON-file incident store (atomic writes, fingerprints)
│   └── telemetry           # Prometheus/Loki HTTP client (timeouts, size limits, sanitized errors)
├── deploy/
│   ├── compose.yaml        # Local stack: observer + Prometheus + Loki + Alertmanager + Grafana
│   ├── helm/               # Helm values for kube-prometheus-stack, OpenCost, Alloy
│   ├── prometheus/         # Prometheus config, rules, alerts, alertmanager.yml
│   ├── loki/               # Loki config
│   └── grafana/            # Grafana provisioning (datasources, dashboards)
├── web/                    # Static assets + templates (dashboard UI — placeholder)
├── Dockerfile              # Multi-stage static binary build
└── go.mod                  # Go 1.27
```

### Data Flow

1. **Ingest** — Observer polls Prometheus (metrics), Loki (logs), and OpenCost (cost) on configurable intervals
2. **Evaluate** — Health rules and RCA engine correlate signals across sources
3. **Persist** — Incidents written to JSON file store with atomic updates and fingerprint deduplication
4. **Expose** — REST API serves incidents, cost allocations, health status, and log queries
5. **Alert** — Notifications dispatched via Slack/Teams/Email on incident creation/escalation

---

## Quick Start (Docker Compose)

```bash
# Clone
git clone https://github.com/tuhin-kanti-ghosh/cluster-observer.git
cd cluster-observer

# Required: generate an API token
export API_TOKEN=$(openssl rand -hex 32)
export API_TOKEN_FILE=$(mktemp) && echo "$API_TOKEN" > "$API_TOKEN_FILE"

# Optional: enable Grafana profile with admin credentials
export GRAFANA_ADMIN_USER=admin
export GRAFANA_ADMIN_PASSWORD=$(openssl rand -hex 16)

# Start stack (includes Prometheus, Loki, Grafana)
docker compose -f deploy/compose.yaml --profile grafana up --build
```

**Services:**

| Service | Port | Description |
|---------|------|-------------|
| Observer API | 127.0.0.1:8080 | Main REST API |
| Prometheus | 127.0.0.1:9090 | Metrics & alerting |
| Alertmanager | 127.0.0.1:9093 | Alert routing (profile: alerts) |
| Loki | 127.0.0.1:3100 | Log aggregation |
| Grafana | 127.0.0.1:3000 | Dashboards (profile: grafana) |

---

## Configuration

All configuration via environment variables (see `internal/config/config.go`).

| Variable | Default | Description |
|----------|---------|-------------|
| `OPENCOST_URL` | `http://host.docker.internal:9003` | OpenCost allocation API endpoint |
| `PROMETHEUS_URL` | `http://prometheus:9090` | Prometheus query endpoint |
| `LOKI_URL` | `http://loki:3100` | Loki query endpoint |
| `DATA_FILE` | `/tmp/observer-state.json` | Incident store file path |
| `API_ADDR` | `:8080` | HTTP listen address |
| `ROOT_PATH` | `` | API path prefix (e.g., `/observer`) |
| `API_TOKEN` | *(required)* | Bearer token for API authentication |
| `SLACK_WEBHOOK_URL` | | Slack incoming webhook for alerts |
| `TEAMS_WEBHOOK_URL` | | Microsoft Teams webhook for alerts |
| `SMTP_HOST` | | SMTP server for email alerts |
| `SMTP_PORT` | `587` | SMTP port |
| `SMTP_FROM` | | Sender email address |
| `SMTP_TO` | | Recipient email address(es) |
| `SMTP_USER` | | SMTP username |
| `SMTP_PASSWORD` | | SMTP password |

---

## API (Planned)

The HTTP API will expose:

| Endpoint | Method | Description |
|----------|--------|-------------|
| `/healthz` | GET | Liveness probe (implemented) |
| `/api/v1/incidents` | GET | List incidents (filter by status, service, cluster) |
| `/api/v1/incidents` | POST | Create incident manually |
| `/api/v1/incidents/{id}` | GET | Get incident details + root cause |
| `/api/v1/incidents/{id}` | PATCH | Update status, add annotations |
| `/api/v1/cost/allocation` | GET | Cost allocation (window, aggregate) |
| `/api/v1/health` | GET | Cluster/service health status |
| `/api/v1/logs/query` | GET | Loki log queries with label filters |
| `/api/v1/rca/{fingerprint}` | GET | Root-cause analysis for incident |

Authentication: `Authorization: Bearer <API_TOKEN>`

---

## Deployment

### Docker Compose (Local / Single-node)

```bash
docker compose -f deploy/compose.yaml up -d
```

### Kubernetes (Helm)

The `deploy/helm/` directory contains values files for:

- **kube-prometheus-stack** — Prometheus, Alertmanager, Grafana, node-exporter, kube-state-metrics
- **OpenCost** — Cost allocation engine
- **Alloy** — Grafana Alloy for metrics/logs collection

```bash
# Example: install kube-prometheus-stack with observer-compatible values
helm repo add prometheus-community https://prometheus-community.github.io/helm-charts
helm upgrade --install monitoring prometheus-community/kube-prometheus-stack \
  -f deploy/helm/kube-prometheus-stack-values.yaml \
  --namespace monitoring --create-namespace
```

Observer itself can be deployed as a Deployment with the Docker image, mounting a PVC for `DATA_FILE`.

---

## Development

### Prerequisites

- Go 1.27+
- Docker (for compose stack)

### Build

```bash
go build -o observer ./cmd/observer
```

### Test

```bash
go test ./...
# With race detector
go test -race ./...
```

### Run Locally (with compose dependencies)

```bash
# Start dependencies only
docker compose -f deploy/compose.yaml up -d prometheus loki

# Run observer against them
export OPENCOST_URL=http://localhost:9003
export PROMETHEUS_URL=http://localhost:9090
export LOKI_URL=http://localhost:3100
export DATA_FILE=/tmp/observer-state.json
export API_TOKEN=dev-token
go run ./cmd/observer
```

---

## Project Status

| Component | Status | Notes |
|-----------|--------|-------|
| Config loader | ✅ Complete | Environment-based with defaults |
| Telemetry client | ✅ Complete | Prometheus/Loki, timeouts, size limits, sanitized errors |
| Cost client | ✅ Complete | OpenCost allocation with window/aggregate validation |
| Incident store | ✅ Complete | JSON file, atomic writes, fingerprint dedup, status filtering |
| Health evaluation | 🟡 Stub | Package exists, rules engine not implemented |
| Root-cause analysis | 🟡 Stub | Package exists, correlation logic not implemented |
| Alerting | 🟡 Stub | Config structs defined, dispatchers not implemented |
| REST API | 🟡 Partial | Only `/healthz` implemented |
| Web UI | 🟡 Placeholder | Static/templates directories exist, no implementation |
| Docker Compose stack | ✅ Complete | Full local stack with profiles |
| Helm values | ✅ Complete | For kube-prometheus-stack, OpenCost, Alloy |

---

## Future Scope

The following features are planned for upcoming releases:

### Core Platform
- **Complete REST API** — Full CRUD for incidents, cost queries, health, logs, RCA
- **Authentication & RBAC** — API tokens, role-based access, OIDC integration
- **High availability** — Leader election, shared store backend (PostgreSQL/etcd), horizontal scaling
- **Multi-cluster support** — Federated API across clusters with unified view

### Observability
- **Health rule engine** — PromQL-based rules with severity, annotations, runbook links
- **RCA engine** — Automated correlation: metric anomalies → log patterns → deployment changes → cost spikes
- **Log-based anomaly detection** — Loki queries for error rates, latency p99, panic stacks
- **SLO/SLI dashboard** — Service-level objectives with burn-rate alerting

### Cost Intelligence
- **Budget tracking** — Per-team/project budgets with forecast alerts
- **Rightsizing recommendations** — CPU/memory request vs. usage analysis
- **Idle resource detection** — Unused PVCs, LoadBalancers, aged snapshots
- **Chargeback reports** — Cost allocation by label/annotation with CSV export

### Incident Management
- **Incident timeline** — Automated event aggregation (deployments, alerts, config changes)
- **Runbook integration** — Markdown runbooks linked to alert rules
- **Postmortem generation** — Template-driven postmortem from incident data
- **On-call rotation** — PagerDuty/Opsgenie integration with escalation policies

### Alerting & Notification
- **Multi-channel routing** — Slack, Teams, Email, PagerDuty, Opsgenie, Webhook
- **Notification templates** — Go templates with incident context
- **Deduplication & grouping** — Alertmanager-style inhibition and grouping
- **Silence management** — API and UI for scheduled/maintenance silences

### Web UI (Dashboard)
- **Incident timeline view** — Filterable, searchable, real-time updates
- **Cost explorer** — Interactive breakdown by namespace/service/node with trends
- **Health topology** — Service map with status, latency, error rates
- **Log explorer** — Loki-powered log search with field extraction
- **RCA panel** — Visual root-cause graph with evidence links

### Operations
- **CLI tool** — `cluster-observer` CLI for incident management, cost queries, health checks
- **Backup/restore** — Incident store export/import, config migration
- **Upgrade automation** — Schema migrations, version compatibility matrix
- **Telemetry self-monitoring** — Observer exports its own metrics to Prometheus

### Security
- **mTLS** — Service-to-service encryption
- **Network policies** — Kubernetes NetworkPolicy manifests
- **Secrets management** — Vault/SealedSecrets integration
- **Audit logging** — All API mutations logged with user/context

---

## License

**MIT License** — see [LICENSE](LICENSE) for details.

Copyright (c) 2026 Tuhin Kanti Ghosh

---

## Contributing

This project is in early development. Issues and PRs welcome for:

- Completing stubbed packages (`health`, `rca`, `alerting`, `api`)
- Adding tests (unit + integration)
- Improving Docker/Helm deployment configs
- Dashboard UI implementation
- Documentation

Please open an issue before starting significant work to align on design.

---

<p align="center">
  <sub>Cluster Observer — Unified observability for Kubernetes.</sub>
</p>