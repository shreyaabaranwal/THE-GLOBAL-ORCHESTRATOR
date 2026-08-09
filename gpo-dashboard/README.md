# GPO Control Plane Dashboard

A web dashboard for the GPO (Global Platform Orchestrator) control plane —
trigger deploys, watch deployment status, and view ArgoCD/Grafana links,
all in one place. Part of the larger [GPO project](../gpo).

Built with Next.js (App Router) + Tailwind CSS.

## Run locally

```bash
npm install
npm run dev
```

Open http://localhost:3000 with your browser.

## Deploy

Deployed via Vercel — connected to this repository, auto-deploys on every
push to `main`.
