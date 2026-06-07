# CLAUDE.md

Guidance for Claude Code when working in this repository.

## Project

A Go-based Kubernetes CronJob (`heygen-cronjob`) that generates videos via the
HeyGen API, polls for completion, and downloads the result to local/persistent
storage. See `README.md` for full setup, deployment, and configuration docs.

## Layout

- `main.go` — application entry point, HeyGen API client, request/response types
- `Makefile` — build/run/test/docker/k8s shortcuts (run `make help` to list)
- `Dockerfile` — container image build
- `k8s/` — Kubernetes manifests (CronJob, Secret, PVC, ServiceAccount/RBAC)

## Common commands

- `make build` — build the binary
- `make run` — run locally (requires `HEY_GEN_AUTH_KEY` env var)
- `make test` — run Go tests
- `make fmt` / `make lint` — format / lint Go code
- `make docker-build` / `make docker-run` — build and run the container
- `make k8s-deploy` / `make k8s-delete` — apply/remove Kubernetes manifests

## Conventions

- The HeyGen API key is read from the `HEY_GEN_AUTH_KEY` environment variable
  and never committed to source or manifests in plaintext — it is injected via
  a Kubernetes Secret (`k8s/secret.yaml`).
- Video generation parameters (avatar, voice, dimensions, background, test
  mode) are set in `createSampleVideoRequest()` in `main.go`.
- Keep `Test: true` during development to avoid consuming HeyGen credits.
