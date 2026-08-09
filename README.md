# GPO — Global Platform Orchestrator

**A production-pattern Internal Developer Platform (IDP), built from scratch in Go.**
Deployment orchestration · GitOps · progressive delivery · observability ·
policy-as-code · secrets management · containerization · CI/CD · a live dashboard.

> Every integration in this repo — ArgoCD, Flagger, Linkerd, Kyverno, Vault,
> Grafana — was installed, configured, broken, debugged, and fixed by hand.
> Nothing here is a tutorial copy-paste; the [Incidents](#incidents--how-they-were-debugged)
> section documents two real production-style bugs found and fixed during development.

---

## Why this project exists

Most portfolio projects demonstrate that someone can *use* a framework. This one
was built to answer a different question: **what actually happens between
`git push` and a service running safely in production?** — GitOps sync,
canary analysis, policy admission control, service mesh traffic splitting,
metrics scraping. Each of those is usually a black box that a platform team
maintains. This project builds a minimal but *real* version of that platform,
end to end, to understand the mechanics rather than the marketing.

## What it does

A CLI (`gpo`) and control-plane API (`gpo-server`) let a developer deploy a
service with one command, while the platform underneath handles
infrastructure provisioning, GitOps synchronization, canary rollouts, policy
enforcement, and observability — backed by the same tools real platform teams
use, not simulations of them.

```bash
gpo deploy payment-service --version=v6.0 --replicas=2
```

triggers a real, multi-stage, auditable pipeline:

```
CLI → Control Plane API → Workflow Engine
  → Git commit + push (dedicated GitOps repo)
  → ArgoCD detects the change, syncs automatically
  → Flagger runs a canary rollout (10% → 20% → ... → promote, or auto-rollback)
  → Kyverno validates every pod against security policy at admission time
  → Metrics flow into Prometheus + Grafana
```

## Architecture

```
Developer
   │
   ▼
gpo-cli  ──HTTP──▶  gpo-server (control plane)
                         │
                         ▼
                  Workflow Engine
       (validate → render manifest → git push → wait for sync)
                         │
                         ▼
                gpo-gitops-repo  (separate GitHub repo — source of truth)
                         │
                         ▼
                      ArgoCD  ──sync──▶  Kubernetes (Kind cluster)
                                              │
                              ┌───────────────┼────────────────┐
                              ▼               ▼                ▼
                          Flagger        Kyverno           Linkerd
                       (canary %)   (admission policy)  (service mesh)
                              │                                │
                              └──────────┬─────────────────────┘
                                         ▼
                              Prometheus + Grafana
                                  (observability)
```

The control plane **never calls `kubectl apply` directly.** It only writes to
Git. This one architectural constraint is what makes every deployment
auditable (it's a commit history) and why the system self-heals from manual
cluster drift — ArgoCD continuously reconciles cluster state back to what Git
says it should be.

## Skills demonstrated

| Area | Where it shows up |
|---|---|
| **Backend engineering (Go)** | REST API, CLI tooling (Cobra), a step-based workflow engine with unit tests, clean package structure (`internal/` vs `pkg/`) |
| **Distributed systems concepts** | Eventual consistency (GitOps reconciliation loop), idempotent operations, separation of control plane / data plane |
| **Kubernetes internals** | Deployments, ReplicaSets, admission webhooks, CRDs (ArgoCD `Application`, Flagger `Canary`, Kyverno `ClusterPolicy`), service mesh sidecar injection |
| **CI/CD & DevOps** | Multi-stage Docker builds, GitHub Actions pipelines, GitOps as a deployment strategy |
| **SRE practices** | Canary analysis with automatic rollback, the Four Golden Signals (latency, traffic, errors, saturation) via Prometheus/Grafana, chaos testing |
| **Security engineering** | Policy-as-code admission control (reject at the API server, not after the fact), secrets management with Vault, RBAC/AuthorizationPolicy for service-to-service access |
| **Systems debugging** | Diagnosed and fixed a policy/self-healing interaction bug and a CORS/browser-tunnel bug — both documented below with root cause, not just "it works now" |
| **Full-stack integration** | A Next.js dashboard that authenticates real API calls against the Go backend over a live tunnel, with CORS correctly configured |

## Phase-by-phase build log

| Phase | What was built | Real tools used |
|---|---|---|
| **1 — Control plane core** | Go CLI + REST API + a workflow engine that runs deploys as an ordered, testable sequence of steps | Cobra, `net/http` |
| **2 — Infrastructure automation** | `gpo infra deploy/destroy` provisions and tears down a Kubernetes cluster with one command | Kind |
| **3 — GitOps** | Deploys commit real manifest changes to a dedicated Git repo; the cluster syncs automatically, never via direct `kubectl apply` | ArgoCD |
| **4 — Progressive delivery** | Canary rollouts with automatic traffic shifting and automatic rollback on failed health checks | Flagger, Linkerd, Prometheus |
| **5 — Observability** | Live dashboards for request rate, success rate, and latency per service | Prometheus, Grafana |
| **6 — Policy-as-code & secrets** | Admission-time rejection of insecure pod specs; centralized encrypted secret storage | Kyverno, HashiCorp Vault |
| **7 — Containerization, CI/CD, chaos** | Multi-stage Docker build; GitHub Actions running build/test/vet on every push; a deliberate pod-kill test that surfaced a real bug (see below) | Docker, GitHub Actions |
| **8 — Dashboard** | A Next.js web UI showing live ArgoCD/canary/policy state and triggering deploys, connected to the local control plane over a secure tunnel | Next.js, Vercel |

## Incidents — how they were debugged

Real systems fail in ways tutorials don't show. Two incidents from this build:

**1. Policy enforcement vs. Kubernetes self-healing (Phase 7c)**
A chaos test deliberately killed a running pod to verify Kubernetes would
recreate it. It didn't — the replacement pod was rejected at admission time.
*Root cause:* a Kyverno policy requiring resource limits was added *after*
the original deployment was created, so the running pod was "grandfathered
in." The moment Kubernetes tried to recreate it, the policy applied
retroactively and blocked it. *Fix:* added `resources.requests/limits` to the
deployment spec. *Lesson:* policy admission control applies to every
resource-creation event, not just the first one — a detail that matters a
lot in real incident response.

**2. Silent CORS failure over an ngrok tunnel (Phase 8)**
Connecting the dashboard to the local control plane via ngrok failed with no
visible error in the UI — a request just never resolved. *Root cause:*
diagnosed via the browser's Network tab, which showed a CORS preflight
failure: a custom header (`ngrok-skip-browser-warning`, used to bypass
ngrok's free-tier interstitial page) wasn't in the server's
`Access-Control-Allow-Headers` list, so the browser blocked the actual
request before it was ever sent. *Fix:* added the header to the CORS
middleware. *Lesson:* CORS preflight failures are invisible unless you check
the Network tab specifically — `fetch()` just rejects with a generic error.

## Design decisions & trade-offs

- **Kind over real EKS for local development** — avoids AWS costs while
  building; the CLI's `--region` flag and the workflow engine's structure
  already anticipate a real multi-region cloud backend, so the same code
  should work against EKS with minimal changes (see Future Work).
- **Two separate Git repos** (`gpo` for control-plane code, `gpo-gitops-repo`
  for manifests) — mirrors real GitOps practice, where the app repo and the
  deployment-state repo are kept separate so deployment history stays clean
  and isn't mixed with feature-branch noise.
- **Kyverno over OPA/Gatekeeper** — Kyverno policies are plain Kubernetes
  YAML rather than a separate policy language (Rego), which was the right
  trade-off for a small platform team optimizing for readability over
  policy-engine flexibility.
- **Dashboard on Vercel, not Kubernetes** — the frontend has no state and no
  reason to run inside the cluster it's observing; deploying it on a
  CDN-backed platform (the same category of service the framework's own
  vendor operates) is the standard, lower-operational-cost choice. The
  backend, which does hold cluster state, is the piece that's containerized.

## Tech stack

**Backend:** Go, Cobra CLI, `net/http`
**Infrastructure:** Kind (local Kubernetes), Docker
**GitOps / Delivery:** ArgoCD, Flagger, Linkerd (service mesh + traffic splitting)
**Observability:** Prometheus, Grafana
**Policy & Secrets:** Kyverno, HashiCorp Vault
**CI/CD:** GitHub Actions
**Frontend:** Next.js, deployed on Vercel

## Repository layout

```
THE-GLOBAL-ORCHESTRATOR/
├── gpo/                  # Go control plane: CLI, HTTP API, workflow engine
├── gpo-gitops-repo/      # Separate repo — the manifests ArgoCD watches
├── gpo-dashboard/        # Next.js web dashboard
├── policies/             # Kyverno cluster policies (policy-as-code)
└── README.md
```

## Running it locally

```bash
# 1. Start the control plane
cd gpo
go run ./cmd/gpo-server

# 2. In another terminal, deploy a service
go build -o bin/gpo-cli ./cmd/gpo-cli
./bin/gpo-cli deploy payment-service --version=v1.0 --replicas=2

# 3. Provision or tear down the local cluster
./bin/gpo-cli infra deploy --name=gpo-dev
./bin/gpo-cli infra destroy --name=gpo-dev

# 4. Run the tests
go test ./...
```

See `gpo-dashboard/README.md` for running the web dashboard.

## Future work

- **Multi-region failover** (Route53 + latency-based routing): not
  implemented — it requires a real multi-region AWS footprint that can't be
  meaningfully simulated on a single local cluster. The `--region` flag on
  every deploy request and the workflow engine's design already anticipate
  this as a next step.
- **Real EKS deployment**: the CLI and workflow engine should work against a
  real cluster with minimal changes; Kind was chosen purely to avoid cloud
  costs during development.
- **Loki + Tempo**: would complete the observability stack (logs and
  distributed tracing) alongside the existing Prometheus/Grafana metrics.
- **High-availability control plane**: `gpo-server` currently runs as a
  single instance; a production version would run multiple replicas behind
  a load balancer with leader election for the reconciler.

## Author

Built end to end — architecture, backend, infra automation, GitOps,
progressive delivery, observability, policy, secrets, CI/CD, and the
dashboard — as a deep dive into how modern platform engineering teams
actually build and operate deployment infrastructure.