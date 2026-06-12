---
name: run-local
description: Run or build the HeyGen video-generator cronjob locally for development/testing. Use when the user wants to run main.go, test changes, or build the binary.
---

# Run Locally

This project is a Go CronJob that generates a video via the HeyGen API,
polls for completion, and downloads it.

## Prerequisites

- Go 1.21+ must be installed and on PATH (`go version`).
- `HEY_GEN_AUTH_KEY` — a HeyGen API key (a placeholder like `xyz` works to
  exercise the flow up to the API call, which will return 401).
- A story script via `STORY_TEXT` (inline Hindi text) or `STORY_FILE` (path
  to a file containing the story). One of these is required or the program
  exits fatally.
- Optional: `VIDEO_OUTPUT_DIR` to override the default `/videos` output
  directory (e.g. `./out` for local runs).

## Run

```powershell
$env:HEY_GEN_AUTH_KEY="your-api-key"
$env:STORY_TEXT="यह एक परीक्षण कहानी है।"
$env:VIDEO_OUTPUT_DIR="./out"
go run main.go
```

Or via Makefile (`make run`, requires the env vars above already set).

## Build

```bash
go build -o heygen-cronjob .
# or: make build
```

## Test / Format / Lint

```bash
go test -v ./...   # or: make test
go fmt ./...        # or: make fmt
golangci-lint run   # or: make lint
```

## Expected output on success

Logs each stage: story loaded, video generation started (`video_id`),
polling status until `completed`, then download path, duration, and
thumbnail URL, ending with "Cronjob completed successfully".
