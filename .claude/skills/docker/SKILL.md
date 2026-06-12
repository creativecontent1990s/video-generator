---
name: docker
description: Build and run the heygen-cronjob Docker image. Use when the user wants to containerize, build a Docker image, or run the cronjob in a container.
---

# Docker

## Build the image

```bash
docker build -t heygen-video-generator:latest .
# or: make docker-build (set VERSION=<tag> to override "latest")
```

The Dockerfile is a multi-stage build: compiles a static Go binary, then
copies it into a minimal Alpine image, runs as non-root user `appuser`
(UID/GID 1000), with output written under `/videos`.

## Run the container

```bash
docker run -e HEY_GEN_AUTH_KEY="your-api-key" \
  -e STORY_TEXT="यह एक परीक्षण कहानी है।" \
  -v /local/output/dir:/videos \
  heygen-video-generator:latest
```

Or: `make docker-run` (reads `HEY_GEN_AUTH_KEY` from the shell env and mounts
a local directory to `/videos`).

## Notes

- The container's default output directory is `/videos`; mount a host
  directory there to retrieve generated videos.
- A story (`STORY_TEXT` or `STORY_FILE`) must be supplied or the container
  exits immediately with a fatal error.
