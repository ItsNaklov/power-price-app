# Roadmap

Goal: build the platform first (the road), then ship the app on it.

## Phases

| Days | Phase | Done when |
|---|---|---|
| 1 | Plan: diagram, repos, README | Repo on GitHub with the diagram showing |
| 2-4 | CI: Go `/health`, Dockerfile, GitHub Actions, Trivy, gitleaks, GHCR | A push produces a scanned image in GHCR |
| 5-8 | Cluster: K3s, kubectl over Tailscale, Terraform, Helm | `/health` answers inside the cluster |
| 9-11 | GitOps: ArgoCD | A pushed change goes live with no manual commands |
| 12-14 | Observability: Prometheus, Grafana, alerts | Dashboard works, alert fires when the app is killed |
| 15-21 | Real features: prices, Postgres, API, GUI, backups | Everything ships through Git |

## Daily loop (about 2 hours)

1. 10 min: redraw the diagram from memory
2. 15 min: explain yesterday's work out loud
3. 75 min: build one piece by hand, from the docs
4. 15 min: break it on purpose, then fix it
5. 5 min: three lines in docs/log.md

## Rules

- After every step the app still works end to end.
- No secrets, IPs or kubeconfig files in Git (the repo is public).
- Free tools only.
