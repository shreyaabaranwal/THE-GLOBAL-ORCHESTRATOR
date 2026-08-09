 ## Global Platform Orchestrator (GPO)
The Sovereign Cloud Framework for High-Availability Platform Engineering

GPO is an industrial-grade Internal Developer Platform (IDP) designed to abstract the complexity of multi-region, production infrastructure.
Built in Golang, it automates the complete lifecycle of a service — from infrastructure bootstrapping to progressive delivery, automated rollback, and chaos validation.

Designed with SRE principles, GitOps workflows, and failure-first system design.

📽️ 5-Minute Technical Deep Dive
📄 Architecture Decision Records (ADRs)

## System Architecture Overview

GPO follows a strict Control Plane / Data Plane separation.

Control Plane (Go)
Responsible for orchestration, policy enforcement, state reconciliation, and automation logic.

Data Plane (Multi-Region Kubernetes)
Executes workloads, handles traffic, scaling, and runtime failures.
<img width="947" height="618" alt="image" src="https://github.com/user-attachments/assets/74521b75-2208-43ef-b1e2-316618e45cb3" />


## High-Level Architecture Diagram
flowchart LR
    Dev[Developer / Platform User]
    CLI[GPO CLI / TUI<br/>BubbleTea]
    CP[Control Plane<br/>Golang API + Scheduler]
    Git[Git Repositories<br/>App + Manifests]
    CI[GitHub Actions CI]
    Registry[ECR / OCI Registry]
    Argo[ArgoCD]
    Flagger[Flagger Canary Engine]
    Mesh[Linkerd Service Mesh]
    EKS1[EKS Cluster<br/>Region A]
    EKS2[EKS Cluster<br/>Region B]
    Obs[Observability Stack<br/>Prometheus / Loki / Tempo]
    Vault[Vault / Secrets]
    DNS[Route53 / Global Accelerator]

    Dev --> CLI
    CLI --> CP
    CP --> Git
    Git --> CI
    CI --> Registry
    Git --> Argo
    Argo --> Flagger
    Flagger --> Mesh
    Mesh --> EKS1
    Mesh --> EKS2
    EKS1 --> Obs
    EKS2 --> Obs
    CP --> Vault
    DNS --> EKS1
    DNS --> EKS2

🔄 Platform Workflow Lifecycle
1️⃣ Provision (Infrastructure as Code)

GPO CLI triggers multi-region VPC + EKS provisioning

Powered by Terragrunt + OpenTofu

Regions example: us-east-1, eu-west-1

gpo-cli infra deploy --regions=us-east-1,eu-west-1

2️⃣ Ship (Secure Build Pipeline)

Application code is:

Built via GitHub Actions

Scanned with Trivy

Signed using Cosign

SBOM is generated for every artifact

✔️ Only signed & verified images are allowed into the cluster

3️⃣ Deploy (GitOps + Progressive Delivery)

ArgoCD reconciles desired state from Git

Flagger executes Canary releases:

5% → 50% → 100%


Automated analysis using Prometheus metrics

Rollback is triggered automatically on SLI breach

4️⃣ Observe (SRE-First Telemetry)

OpenTelemetry instrumentation across services

Traces flow via Linkerd into Grafana Tempo

Metrics and logs aggregated centrally

Tracked Signals:

Latency (p99)

Error rate

Traffic volume

Resource saturation

5️⃣ Heal (Autonomous Recovery)

GPO continuously evaluates SLOs

On breach:

Canary rollback

Incident alert

Error budget impact recorded

🚀 Key Platform Capabilities
🌐 Multi-Region Traffic Steering

Latency-based routing using:

Route53

AWS Global Accelerator

Automated regional failover

🧬 GitOps-as-a-Service

Ephemeral environments per PR

Automatic teardown after merge

Fully declarative lifecycle

🧾 Policy-as-Code

Every manifest validated via OPA

Blocks:

Unsigned images

Privileged containers

Insecure network policies

📊 SRE-Grade Observability

Pre-built Grafana dashboards

Error Budget tracking

Incident timelines and postmortems

💰 Cost Transparency

Custom Go-based cost model

Real-time:

Cost per namespace

Cost per service

Prevents runaway cloud spend

🛠️ Technology Stack
Category	Technology
Orchestration	Kubernetes (EKS), Cluster API
Language	Golang (Control Plane, CLI, TUI)
IaC	Terraform, Terragrunt, OpenTofu
Continuous Delivery	ArgoCD, Flagger, Helm
Service Mesh	Linkerd (mTLS, Traffic Shifting)
Observability	Prometheus, Loki, Tempo, OpenTelemetry
Security	Vault, OPA, Cosign, Trivy
📦 Getting Started (Local Development)
Prerequisites

Go 1.21+

Docker

Kubernetes (Kind / Minikube)

AWS CLI configured (for cloud rollout)

1️⃣ Install GPO CLI
https://github.com/shreyaabaranwal/THE-GLOBAL-ORCHESTRATOR.git
cd gpo/platform/cli
go build -o gpo-cli
sudo mv gpo-cli /usr/local/bin/

2️⃣ Launch Terminal UI
gpo-cli dashboard


Built using BubbleTea for platform operations via terminal.

3️⃣ Bootstrap Cloud Infrastructure
gpo-cli infra deploy --regions=us-east-1,eu-west-1

📉 Failure Modes & Resiliency (SRE Section)
Failure Scenario	Mitigation	RTO
Total Regional Outage	Route53 failover + Cross-region replicas	< 4 mins
Bad Deployment	Prometheus-driven Flagger rollback	Instant
Secret Leak	Vault dynamic secrets (1h TTL)	Auto-rotate
Dependency Failure	Circuit breaker via Linkerd	ms
🔬 Chaos Engineering

Weekly chaos experiments via Chaos Mesh

Inject:

5% packet loss

Random pod termination

SLO compliance verified continuously

🔒 Security Posture
Supply Chain Security

SBOM generation

Image signing with Cosign

Admission controller blocks unsigned images

Identity & Access

GitHub Actions → AWS via OIDC

No static credentials anywhere

Network Security

Default-deny policies (Calico)

Mandatory mTLS via Linkerd

📊 Observability & SLOs

Four Golden Signals

Latency: p99 < 200ms

Traffic: RPS tracked per region

Errors: < 0.1% failure rate

Saturation: CPU / Memory vs quotas

Error Budgets drive release velocity.

🤝 Research & Foundations

This project applies concepts from:

Google SRE Book (SLOs, Error Budgets)

Dynamo Paper (Eventual Consistency)

DORA Metrics (Deployment Frequency, MTTR)

Each concept is mapped to an ADR and implemented practically.

👤 Maintainer

Shreya Baranwal
📧 shreyabaranwal517@gmail.com


Built with ❤️ for the Global DevOps & SRE Community
