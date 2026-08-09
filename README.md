<div align="center">

# GPO — Global Platform Orchestrator

**A production-pattern Internal Developer Platform, built from scratch in Go.**
Deployment orchestration · GitOps · progressive delivery · observability · policy-as-code

[![Go](https://img.shields.io/badge/Go-1.21-00ADD8?logo=go&logoColor=white)](https://go.dev)
[![Kubernetes](https://img.shields.io/badge/Kubernetes-Kind-326CE5?logo=kubernetes&logoColor=white)](https://kind.sigs.k8s.io)
[![ArgoCD](https://img.shields.io/badge/GitOps-ArgoCD-EF7B4D?logo=argo&logoColor=white)](https://argoproj.github.io/cd)
[![Flagger](https://img.shields.io/badge/Progressive%20Delivery-Flagger-0080FF)](https://flagger.app)
[![Linkerd](https://img.shields.io/badge/Service%20Mesh-Linkerd-2BEDA7?logo=linkerd&logoColor=white)](https://linkerd.io)
[![Kyverno](https://img.shields.io/badge/Policy--as--Code-Kyverno-blueviolet)](https://kyverno.io)
[![Grafana](https://img.shields.io/badge/Observability-Grafana-F46800?logo=grafana&logoColor=white)](https://grafana.com)
[![Next.js](https://img.shields.io/badge/Dashboard-Next.js-black?logo=nextdotjs&logoColor=white)](https://nextjs.org)
[![Vercel](https://img.shields.io/badge/Deployed%20on-Vercel-black?logo=vercel&logoColor=white)](https://vercel.com)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

</div>

> Every integration in this repo — ArgoCD, Flagger, Linkerd, Kyverno, Vault,
> Grafana — was installed, configured, broken, debugged, and fixed by hand.
> The [Incidents](#-incidents--how-they-were-debugged) section documents two
> real bugs found and fixed during development, with root cause and fix.

---

---

##  Table of contents

- [Why this project exists](#-why-this-project-exists)
- [What it does](#-what-it-does)
- [Architecture](#-architecture)
- [Screenshots](#-screenshots)
- [Skills demonstrated](#-skills-demonstrated)
- [Phase-by-phase build log](#-phase-by-phase-build-log)
- [Incidents — how they were debugged](#-incidents--how-they-were-debugged)
- [Design decisions & trade-offs](#-design-decisions--trade-offs)
- [Tech stack](#-tech-stack)
- [Repository layout](#-repository-layout)
- [Running it locally](#-running-it-locally)
- [Future work](#-future-work)

---

##  Why this project exists

Most portfolio projects demonstrate that someone can *use* a framework. This
one was built to answer a different question: **what actually happens
between `git push` and a service running safely in production?** — GitOps
sync, canary analysis, policy admission control, service mesh traffic
splitting, metrics scraping. Each of those is usually a black box a platform
team maintains. This project builds a minimal but *real* version of that
platform, end to end, to understand the mechanics rather than the marketing.

##  What it does

A CLI (`gpo`) and control-plane API (`gpo-server`) let a developer deploy a
service with one command, while the platform underneath handles
infrastructure provisioning, GitOps synchronization, canary rollouts, policy
enforcement, and observability — backed by the same tools real platform
teams use, not simulations of them.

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

##  Architecture
<img width="1536" height="1024" alt="image" src="https://github.com/user-attachments/assets/ca3f847f-e4a2-4923-802b-3830b22c567e" />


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



##  Skills demonstrated

| Area | Where it shows up |
|---|---|
| **Backend engineering (Go)** | REST API, CLI tooling (Cobra), a step-based workflow engine with unit tests, clean package structure (`internal/` vs `pkg/`) |
| **Distributed systems concepts** | Eventual consistency (GitOps reconciliation loop), idempotent operations, separation of control plane / data plane |
| **Kubernetes internals** | Deployments, ReplicaSets, admission webhooks, CRDs (ArgoCD `Application`, Flagger `Canary`, Kyverno `ClusterPolicy`), service mesh sidecar injection |
| **CI/CD & DevOps** | Multi-stage Docker builds, GitHub Actions pipelines, GitOps as a deployment strategy |
| **SRE practices** | Canary analysis with automatic rollback, the Four Golden Signals via Prometheus/Grafana, chaos testing |
| **Security engineering** | Policy-as-code admission control, secrets management with Vault, service-to-service authorization |
| **Systems debugging** | Two real bugs diagnosed and fixed — documented below with root cause, not just "it works now" |
| **Full-stack integration** | A Next.js dashboard authenticating real API calls against the Go backend over a live tunnel, with CORS correctly configured |

##  Phase-by-phase build log

| Phase | What was built | Real tools used |
|---|---|---|
| **1 — Control plane core** | Go CLI + REST API + a workflow engine that runs deploys as an ordered, testable sequence of steps | Cobra, `net/http` |
| **2 — Infrastructure automation** | `gpo infra deploy/destroy` provisions and tears down a Kubernetes cluster with one command | Kind |
| **3 — GitOps** | Deploys commit real manifest changes to a dedicated Git repo; the cluster syncs automatically | ArgoCD |
| **4 — Progressive delivery** | Canary rollouts with automatic traffic shifting and rollback on failed health checks | Flagger, Linkerd, Prometheus |
| **5 — Observability** | Live dashboards for request rate, success rate, and latency per service | Prometheus, Grafana |
| **6 — Policy-as-code & secrets** | Admission-time rejection of insecure pod specs; centralized encrypted secret storage | Kyverno, HashiCorp Vault |
| **7 — Containerization, CI/CD, chaos** | Multi-stage Docker build; GitHub Actions running build/test/vet on every push; a deliberate pod-kill test that surfaced a real bug | Docker, GitHub Actions |
| **8 — Dashboard** | A Next.js web UI showing live ArgoCD/canary/policy state and triggering deploys | Next.js, Vercel |

##  Incidents — how they were debugged

<details>
<summary><strong>1. Policy enforcement vs. Kubernetes self-healing (Phase 7c)</strong></summary>
<br>

A chaos test deliberately killed a running pod to verify Kubernetes would
recreate it. It didn't — the replacement pod was rejected at admission time.

**Root cause:** a Kyverno policy requiring resource limits was added *after*
the original deployment was created, so the running pod was "grandfathered
in." The moment Kubernetes tried to recreate it, the policy applied
retroactively and blocked it.

**Fix:** added `resources.requests/limits` to the deployment spec.

**Lesson:** policy admission control applies to every resource-creation
event, not just the first one — a detail that matters a lot in real incident
response.

</details>

<details>
<summary><strong>2. Silent CORS failure over an ngrok tunnel (Phase 8)</strong></summary>
<br>

Connecting the dashboard to the local control plane via ngrok failed with no
visible error in the UI — a request just never resolved.

**Root cause:** diagnosed via the browser's Network tab, which showed a CORS
preflight failure: a custom header (`ngrok-skip-browser-warning`, used to
bypass ngrok's free-tier interstitial page) wasn't in the server's
`Access-Control-Allow-Headers` list, so the browser blocked the actual
request before it was ever sent.

**Fix:** added the header to the CORS middleware.

**Lesson:** CORS preflight failures are invisible unless you check the
Network tab specifically — `fetch()` just rejects with a generic error.

</details>

##  Design decisions & trade-offs

- **Kind over real EKS for local development** — avoids AWS costs while
  building; the CLI's `--region` flag and the workflow engine's structure
  already anticipate a real multi-region cloud backend.
- **Two separate Git repos** (`gpo` for control-plane code, `gpo-gitops-repo`
  for manifests) — mirrors real GitOps practice, keeping deployment history
  clean and separate from feature-branch noise.
- **Kyverno over OPA/Gatekeeper** — plain Kubernetes YAML rather than a
  separate policy language (Rego); the right trade-off for a small platform
  team optimizing for readability over policy-engine flexibility.
- **Dashboard on Vercel, not Kubernetes** — the frontend has no state and no
  reason to run inside the cluster it's observing; the backend, which does
  hold cluster state, is the piece that's containerized.

##  Tech stack

**Backend:** Go, Cobra CLI, `net/http`
**Infrastructure:** Kind (local Kubernetes), Docker
**GitOps / Delivery:** ArgoCD, Flagger, Linkerd
**Observability:** Prometheus, Grafana
**Policy & Secrets:** Kyverno, HashiCorp Vault
**CI/CD:** GitHub Actions
**Frontend:** Next.js, deployed on Vercel

##  Repository layout

```
THE-GLOBAL-ORCHESTRATOR/
├── gpo/                  # Go control plane: CLI, HTTP API, workflow engine
├── gpo-gitops-repo/      # Separate repo — the manifests ArgoCD watches
├── gpo-dashboard/        # Next.js web dashboard
├── policies/             # Kyverno cluster policies (policy-as-code)
└── README.md
```

##  Running it locally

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

##  Future work

- **Multi-region failover** (Route53 + latency-based routing) — needs a real
  multi-region AWS footprint; the `--region` field already anticipates this.
- **Real EKS deployment** — the CLI/workflow engine should work with minimal
  changes; Kind was chosen purely to avoid cloud costs during development.
- **Loki + Tempo** — would complete the observability stack with logs and
  distributed tracing.
- **High-availability control plane** — multiple `gpo-server` replicas with
  leader election for the reconciler.

---

<div align="center">

Built end to end — architecture, backend, infra automation, GitOps,
progressive delivery, observability, policy, secrets, CI/CD, and the
dashboard — as a deep dive into how platform engineering teams actually
build and operate deployment infrastructure.

</div>
