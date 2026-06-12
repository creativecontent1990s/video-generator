# HeyGen Video Generator CronJob

A Go-based Kubernetes CronJob that automatically generates videos using the HeyGen AI platform and stores them locally.

## Table of Contents

- [Features](#features)
- [Architecture](#architecture)
- [Project Flow](#project-flow)
- [Prerequisites](#prerequisites)
- [Project Structure](#project-structure)
- [Local Development](#local-development)
- [Docker](#docker)
- [Kubernetes Deployment](#kubernetes-deployment)
- [Configuration](#configuration)
- [Monitoring](#monitoring)
- [Troubleshooting](#troubleshooting)
- [HeyGen API Reference](#heygen-api-reference)
- [Security Best Practices](#security-best-practices)
- [Cost Considerations](#cost-considerations)
- [Cleanup](#cleanup)
- [License](#license)
- [Support](#support)

## Features

- Automated video generation using HeyGen API
- Polls video status until completion
- Downloads and stores videos with unique filenames
- Graceful shutdown handling
- Comprehensive error handling and logging
- Kubernetes-native deployment
- Secure credential management via Kubernetes Secrets
- Resource-limited and security-hardened

## Architecture

The cronjob performs the following workflow:

1. Reads HeyGen API key from environment variable
2. Creates a video generation request
3. Polls the HeyGen API for video completion status
4. Downloads the completed video
5. Saves the video with a timestamped filename

## Project Flow

This section walks through exactly what happens during a single run of the
cronjob, from container start to exit, as implemented in `main.go`.

### 1. Startup

- `main()` starts and logs `Starting HeyGen video generation cronjob`.
- The `HEY_GEN_AUTH_KEY` environment variable is read. If it is missing or
  empty, the process logs a fatal error and exits immediately (non-zero exit
  code), which Kubernetes records as a failed Job.
- A cancellable `context.Context` is created, and a signal handler is
  registered for `SIGINT`/`SIGTERM`. If the pod receives one of these signals
  (e.g. during a Job timeout or `kubectl delete`), the context is cancelled so
  any in-flight HTTP calls and the polling loop can exit gracefully.

### 2. Load the story script

- `loadStoryText()` determines what the avatar will say:
  - If `STORY_TEXT` is set and non-empty, that text is used directly.
  - Otherwise, if `STORY_FILE` points to a readable, non-empty file, its
    contents are used.
  - If neither is provided, the program logs a fatal error and exits — a
    story is required for every run.

### 3. Build the video generation request

- `createVideoRequest(storyText)` assembles a `VideoGenerateRequest`:
  - `Test: true` (avoids consuming HeyGen credits — only change this for
    production runs)
  - A single `VideoInput` combining:
    - **Character**: a HeyGen avatar (`AvatarID`/`AvatarStyle`)
    - **Voice**: a HeyGen voice (`VoiceID`), the loaded story as
      `InputText`, and a speech `Speed`
    - **Background**: a solid color background
  - A `Dimension` of 1280x720.

### 4. Submit the video generation job

- `HeyGenClient.GenerateVideo()` POSTs the request to
  `POST /v2/video/generate` with the `X-Api-Key` header set to the API key.
- On success, HeyGen responds with a `video_id`, which is logged and used for
  all subsequent steps. Any non-200 response, JSON error, or API error code
  (anything other than `100`) causes a fatal error and the run ends.

### 5. Poll until the video is ready

- `HeyGenClient.WaitForVideoCompletion()` repeatedly calls
  `GET /v1/video_status.get?video_id=<id>` every `pollInterval` (10 seconds),
  up to `maxPollAttempts` (180 attempts, i.e. ~30 minutes total).
- For each poll, the returned status is logged:
  - `completed` — stop polling and proceed to download.
  - `failed` — log the HeyGen error details and exit with a fatal error.
  - `processing` / `pending` — wait `pollInterval` and poll again.
  - any other value — treated as transient; wait and poll again.
  - If the context is cancelled (e.g. via `SIGTERM`) or `maxPollAttempts` is
    exhausted, the run ends with an error.

### 6. Download and save the video

- Once the status is `completed`, the response includes a `video_url`. If it
  is empty, the run fails fatally (nothing to download).
- A unique output filename is generated:
  `heygen_video_<YYYYMMDD_HHMMSS>_<8-char-uuid>.mp4`.
- `HeyGenClient.DownloadVideo()` streams the video from `video_url` to
  `<VIDEO_OUTPUT_DIR>/<filename>` (default `/videos`, overridable via the
  `VIDEO_OUTPUT_DIR` env var), creating the output directory if needed.

### 7. Finish

- The program logs the saved file path, the video duration, and the
  thumbnail URL (if provided), then logs
  `Cronjob completed successfully` and exits with code 0.
- In Kubernetes, this completed Job is retained per
  `successfulJobsHistoryLimit` / `failedJobsHistoryLimit`, and the video
  remains on the PVC for later retrieval.

### End-to-end summary

```
Pod starts
  -> validate HEY_GEN_AUTH_KEY (exit on missing)
  -> load story from STORY_TEXT or STORY_FILE (exit on missing)
  -> build VideoGenerateRequest
  -> POST /v2/video/generate -> video_id
  -> loop: GET /v1/video_status.get until completed/failed/timeout
  -> download video_url -> /videos/heygen_video_<timestamp>_<uuid>.mp4
  -> log summary, exit 0
```

## Prerequisites

- Go 1.21 or higher (for local development)
- Docker (for containerization)
- Kubernetes cluster (for deployment)
- HeyGen API key

## Project Structure

```
video-generator/
├── main.go                     # Main application code
├── go.mod                      # Go module definition
├── go.sum                      # Go dependencies
├── Dockerfile                  # Docker image definition
├── README.md                   # This file
└── k8s/                        # Kubernetes manifests
    ├── cronjob.yaml            # CronJob definition
    ├── secret.yaml             # Secret for API key
    ├── pvc.yaml                # PersistentVolumeClaim for storage
    └── serviceaccount.yaml     # ServiceAccount and RBAC
```

## Local Development

## 

### Setup

1. Install dependencies:
```bash
go mod download
```

2. Set the API key environment variable:
```bash
export HEY_GEN_AUTH_KEY="your-api-key-here"
```

3. Run locally:
```bash
go run main.go
```

### Build

```bash
go build -o heygen-cronjob .
```

### Test

```bash
go test ./...
```

## Docker

### Build Docker Image

```bash
docker build -t heygen-video-generator:latest .
```

### Run with Docker

```bash
docker run -e HEY_GEN_AUTH_KEY="your-api-key" \
  -v /Users/ashishkumar/aivideo:/videos \
  heygen-video-generator:latest
```

## Kubernetes Deployment

### 1. Create Namespace (Optional)

```bash
kubectl create namespace heygen
```

### 2. Configure Secret

Edit `k8s/secret.yaml` and replace `YOUR_HEYGEN_API_KEY_HERE` with your actual API key:

```yaml
stringData:
  auth-key: "your-actual-api-key"
```

Apply the secret:
```bash
kubectl apply -f k8s/secret.yaml
```

### 3. Create Storage

```bash
kubectl apply -f k8s/pvc.yaml
```

### 4. Create ServiceAccount and RBAC

```bash
kubectl apply -f k8s/serviceaccount.yaml
```

### 5. Deploy CronJob

```bash
kubectl apply -f k8s/cronjob.yaml
```

## Configuration

### CronJob Schedule

The default schedule is `0 2 * * *` (daily at 2 AM). Modify in `k8s/cronjob.yaml`:

```yaml
spec:
  schedule: "0 2 * * *"  # Change as needed
```

Common schedules:
- `0 */6 * * *` - Every 6 hours
- `0 0 * * 0` - Weekly on Sunday at midnight
- `*/30 * * * *` - Every 30 minutes

### Video Configuration

Edit the `createSampleVideoRequest()` function in `main.go` to customize:

- **Avatar**: Change `AvatarID` to use different avatars
- **Voice**: Change `VoiceID` and `InputText` for different voices and scripts
- **Dimensions**: Modify width/height for different resolutions
- **Background**: Change background type and color/image
- **Test Mode**: Set `Test: false` for production videos

Example customization:

```go
func createSampleVideoRequest() VideoGenerateRequest {
    return VideoGenerateRequest{
        Test:    false,  // Production mode
        Caption: true,   // Enable captions
        Dimension: &Dimension{
            Width:  1920,
            Height: 1080,
        },
        VideoInputs: []VideoInput{
            {
                Character: Character{
                    Type:        "avatar",
                    AvatarID:    "your-avatar-id",
                    AvatarStyle: "normal",
                },
                Voice: Voice{
                    Type:      "text",
                    VoiceID:   "your-voice-id",
                    InputText: "Your custom script here",
                    Speed:     1.0,
                },
                Background: Background{
                    Type: "image",
                    URL:  "https://your-background-image.jpg",
                },
            },
        },
    }
}
```

### Resource Limits

Adjust in `k8s/cronjob.yaml`:

```yaml
resources:
  requests:
    memory: "128Mi"
    cpu: "100m"
  limits:
    memory: "512Mi"
    cpu: "500m"
```

### Storage Size

Modify in `k8s/pvc.yaml`:

```yaml
resources:
  requests:
    storage: 10Gi  # Adjust as needed
```

## Monitoring

### View CronJob Status

```bash
kubectl get cronjobs
```

### View Job History

```bash
kubectl get jobs
```

### View Pod Logs

```bash
# List pods
kubectl get pods

# View logs
kubectl logs <pod-name>

# Follow logs
kubectl logs -f <pod-name>
```

### Manually Trigger Job

```bash
kubectl create job --from=cronjob/heygen-video-generator manual-run-1
```

## Troubleshooting

### Check CronJob Events

```bash
kubectl describe cronjob heygen-video-generator
```

### Check Pod Status

```bash
kubectl describe pod <pod-name>
```

### Common Issues

1. **API Key Invalid**
   - Verify secret is created: `kubectl get secret heygen-secrets`
   - Check secret contents: `kubectl get secret heygen-secrets -o yaml`

2. **Video Generation Timeout**
   - Increase `maxPollAttempts` in `main.go`
   - Check HeyGen API status

3. **Storage Issues**
   - Verify PVC is bound: `kubectl get pvc`
   - Check available storage

4. **Permission Denied**
   - Verify ServiceAccount and RBAC are configured
   - Check security context settings

## HeyGen API Reference

### Available Avatars

To get available avatars:
```bash
curl -X GET "https://api.heygen.com/v2/avatars" \
  -H "X-Api-Key: YOUR_API_KEY"
```

### Available Voices

To get available voices:
```bash
curl -X GET "https://api.heygen.com/v1/voices" \
  -H "X-Api-Key: YOUR_API_KEY"
```

## Security Best Practices

- ✅ API keys stored in Kubernetes Secrets
- ✅ Runs as non-root user (UID 1000)
- ✅ Read-only root filesystem where possible
- ✅ Drops all capabilities
- ✅ RBAC with minimal permissions
- ✅ Resource limits configured
- ✅ Seccomp profile applied

## Cost Considerations

- Set `Test: true` in development to avoid consuming credits
- Monitor video generation frequency
- Consider storage costs for accumulated videos
- Implement cleanup jobs for old videos

## Cleanup

### Delete CronJob

```bash
kubectl delete cronjob heygen-video-generator
```

### Delete All Resources

```bash
kubectl delete -f k8s/
```

## License

MIT

## Support

For issues related to:
- **HeyGen API**: https://docs.heygen.com
- **This CronJob**: Create an issue in the repository