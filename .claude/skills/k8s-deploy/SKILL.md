---
name: k8s-deploy
description: Deploy, manage, or troubleshoot the heygen-cronjob Kubernetes CronJob (manifests in k8s/). Use when the user wants to deploy to Kubernetes, trigger a run, check logs, or modify the schedule/resources.
---

# Kubernetes Deployment

All manifests live in `k8s/` and target the `heygen` namespace.

## One-time setup

1. Create the namespace:
   ```bash
   kubectl create namespace heygen
   ```
2. Edit `k8s/secret.yaml` and replace `YOUR_HEYGEN_API_KEY_HERE` with a real
   HeyGen API key. Never commit a real key.
3. Edit `STORY_TEXT` (or switch to `STORY_FILE` + a mounted ConfigMap) in
   `k8s/cronjob.yaml`. Follow `VIDEO_BLUEPRINT.md` for content criteria
   (Hindi script, 10-30s, Indian history/culture theme).

## Deploy

```bash
make k8s-deploy
```

Applies, in order: `k8s/serviceaccount.yaml`, `k8s/secret.yaml`,
`k8s/pvc.yaml`, `k8s/cronjob.yaml`.

## Operate

```bash
make k8s-trigger   # manually create a one-off Job from the CronJob
make k8s-logs      # follow logs from the latest pod
kubectl get cronjobs
kubectl get jobs
kubectl describe cronjob heygen-video-generator -n heygen
```

## Configuration knobs (`k8s/cronjob.yaml`)

- `spec.schedule` — cron schedule (default `0 2 * * *`, daily at 2 AM)
- `env.STORY_TEXT` / `env.VIDEO_OUTPUT_DIR` — story script and output path
  (defaults to `/videos`, backed by the PVC from `k8s/pvc.yaml`)
- `resources.requests` / `resources.limits` — CPU/memory limits
- Security context is hardened: non-root UID 1000, read-only root
  filesystem, all capabilities dropped, seccomp `RuntimeDefault`.

## Storage (`k8s/pvc.yaml`)

10Gi `ReadWriteOnce` PVC mounted at `/videos`. Adjust
`spec.resources.requests.storage` as needed.

## Tear down

```bash
make k8s-delete   # removes cronjob, pvc, secret, serviceaccount (reverse order)
```

## Troubleshooting

- **401/403 from HeyGen**: verify `kubectl get secret heygen-secrets -n heygen`
  contains a valid key.
- **Polling timeout**: increase `maxPollAttempts` in `main.go`.
- **PVC not bound**: `kubectl get pvc -n heygen`.
- **CronJob never runs / no story**: confirm `STORY_TEXT`/`STORY_FILE` is set
  in `k8s/cronjob.yaml` — the program exits fatally without one.
