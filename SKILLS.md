# Skills

Reusable workflows for developing and operating this project.

## Local development

- **Run locally**: set `HEY_GEN_AUTH_KEY` and a story (`STORY_TEXT` or
  `STORY_FILE`), then `make run` (or `go run main.go`).
- **Output directory**: videos are saved to `/videos` by default; override
  with `VIDEO_OUTPUT_DIR` (useful for local runs, e.g.
  `VIDEO_OUTPUT_DIR=./out`).
- **Build a binary**: `make build` produces `./heygen-cronjob`.
- **Format & lint**: `make fmt` then `make lint` before committing Go changes.
- **Test**: `make test` runs `go test -v ./...`.

## Docker

- **Build image**: `make docker-build` (set `VERSION=<tag>` to override `latest`).
- **Run container**: `make docker-run`, mounting a host directory to `/videos`
  and passing `HEY_GEN_AUTH_KEY` from the environment.

## Kubernetes deployment

- **Deploy**: `make k8s-deploy` applies ServiceAccount, Secret, PVC, and
  CronJob manifests in `k8s/`, in that order.
- **Tear down**: `make k8s-delete` removes them in reverse order.
- **Trigger a one-off run**: `make k8s-trigger` creates a manual Job from the
  CronJob (useful for testing without waiting for the schedule).
- **Tail logs**: `make k8s-logs` follows logs from the latest pod.

## Configuring video generation

Edit `createSampleVideoRequest()` in `main.go` to change:

- **Avatar** — `AvatarID` / `AvatarStyle`
- **Voice & script** — `VoiceID`, `InputText`, `Speed`
- **Dimensions** — `Width` / `Height`
- **Background** — `Type` and `URL`/color
- **Test mode** — set `Test: false` only for production runs (consumes credits)

## Troubleshooting

- **403 / auth errors**: verify `k8s/secret.yaml` contains a valid API key and
  the Secret is applied (`kubectl get secret heygen-secrets`).
- **Polling timeout**: increase `maxPollAttempts` in `main.go` or check HeyGen
  API status.
- **Storage issues**: confirm the PVC is bound (`kubectl get pvc`).
- **Permission denied in-cluster**: check the ServiceAccount/RBAC manifests and
  pod security context.

## Discovering HeyGen API resources

- List avatars: `curl -X GET "https://api.heygen.com/v2/avatars" -H "X-Api-Key: $HEY_GEN_AUTH_KEY"`
- List voices: `curl -X GET "https://api.heygen.com/v1/voices" -H "X-Api-Key: $HEY_GEN_AUTH_KEY"`
