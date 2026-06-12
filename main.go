package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/google/uuid"
)

const (
	heyGenAPIBaseURL      = "https://api.heygen.com"
	defaultVideoOutputDir = "/videos"
	pollInterval          = 10 * time.Second
	maxPollAttempts       = 180 // 30 minutes max (180 * 10 seconds)
)

// getVideoOutputDir returns the directory videos are saved to, overridable
// via VIDEO_OUTPUT_DIR.
func getVideoOutputDir() string {
	if dir := os.Getenv("VIDEO_OUTPUT_DIR"); dir != "" {
		return dir
	}
	return defaultVideoOutputDir
}

// HeyGenClient handles interactions with HeyGen API
type HeyGenClient struct {
	apiKey     string
	httpClient *http.Client
	logger     *log.Logger
}

// VideoGenerateRequest represents the request to create a video
type VideoGenerateRequest struct {
	VideoInputs []VideoInput `json:"video_inputs"`
	Dimension   *Dimension   `json:"dimension,omitempty"`
	Test        bool         `json:"test,omitempty"`
	Caption     bool         `json:"caption,omitempty"`
}

// VideoInput represents a single video scene
type VideoInput struct {
	Character  Character  `json:"character"`
	Voice      Voice      `json:"voice"`
	Background Background `json:"background"`
}

// Character defines the avatar for the video
type Character struct {
	Type      string `json:"type"`
	AvatarID  string `json:"avatar_id"`
	AvatarStyle string `json:"avatar_style,omitempty"`
}

// Voice defines the voice and script
type Voice struct {
	Type         string  `json:"type"`
	VoiceID      string  `json:"voice_id"`
	InputText    string  `json:"input_text"`
	Speed        float64 `json:"speed,omitempty"`
}

// Background defines the video background
type Background struct {
	Type string `json:"type"`
	URL  string `json:"url,omitempty"`
}

// Dimension defines video dimensions
type Dimension struct {
	Width  int `json:"width"`
	Height int `json:"height"`
}

// VideoGenerateResponse represents the API response for video generation
type VideoGenerateResponse struct {
	Code int    `json:"code"`
	Data struct {
		VideoID string `json:"video_id"`
	} `json:"data"`
	Message string `json:"message,omitempty"`
}

// VideoStatusResponse represents the video status check response
type VideoStatusResponse struct {
	Code int    `json:"code"`
	Data struct {
		VideoID   string  `json:"video_id"`
		Status    string  `json:"status"`
		VideoURL  string  `json:"video_url,omitempty"`
		Thumbnail string  `json:"thumbnail_url,omitempty"`
		Duration  float64 `json:"duration,omitempty"`
		Error     *struct {
			Code    string `json:"code"`
			Message string `json:"message"`
			Detail  string `json:"detail"`
		} `json:"error,omitempty"`
	} `json:"data"`
	Message string `json:"message,omitempty"`
}

// NewHeyGenClient creates a new HeyGen API client
func NewHeyGenClient(apiKey string, logger *log.Logger) *HeyGenClient {
	return &HeyGenClient{
		apiKey: apiKey,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		logger: logger,
	}
}

// GenerateVideo creates a new video generation request
func (c *HeyGenClient) GenerateVideo(ctx context.Context, req VideoGenerateRequest) (string, error) {
	url := fmt.Sprintf("%s/v2/video/generate", heyGenAPIBaseURL)

	jsonData, err := json.Marshal(req)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("X-Api-Key", c.apiKey)

	c.logger.Printf("Sending video generation request to HeyGen API")

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return "", fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("API returned status %d: %s", resp.StatusCode, string(body))
	}

	var videoResp VideoGenerateResponse
	if err := json.Unmarshal(body, &videoResp); err != nil {
		return "", fmt.Errorf("failed to unmarshal response: %w", err)
	}

	if videoResp.Code != 100 {
		return "", fmt.Errorf("API error (code %d): %s", videoResp.Code, videoResp.Message)
	}

	c.logger.Printf("Video generation initiated successfully, video_id: %s", videoResp.Data.VideoID)
	return videoResp.Data.VideoID, nil
}

// GetVideoStatus checks the status of a video generation
func (c *HeyGenClient) GetVideoStatus(ctx context.Context, videoID string) (*VideoStatusResponse, error) {
	url := fmt.Sprintf("%s/v1/video_status.get?video_id=%s", heyGenAPIBaseURL, videoID)

	httpReq, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	httpReq.Header.Set("X-Api-Key", c.apiKey)

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status %d: %s", resp.StatusCode, string(body))
	}

	var statusResp VideoStatusResponse
	if err := json.Unmarshal(body, &statusResp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return &statusResp, nil
}

// WaitForVideoCompletion polls the API until video is ready
func (c *HeyGenClient) WaitForVideoCompletion(ctx context.Context, videoID string) (*VideoStatusResponse, error) {
	c.logger.Printf("Waiting for video %s to complete", videoID)

	for attempt := 0; attempt < maxPollAttempts; attempt++ {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}

		status, err := c.GetVideoStatus(ctx, videoID)
		if err != nil {
			c.logger.Printf("Error checking video status (attempt %d/%d): %v", attempt+1, maxPollAttempts, err)
			time.Sleep(pollInterval)
			continue
		}

		c.logger.Printf("Video status: %s (attempt %d/%d)", status.Data.Status, attempt+1, maxPollAttempts)

		switch status.Data.Status {
		case "completed":
			c.logger.Printf("Video completed successfully!")
			return status, nil
		case "failed":
			errMsg := "video generation failed"
			if status.Data.Error != nil {
				errMsg = fmt.Sprintf("%s: %s - %s", errMsg, status.Data.Error.Message, status.Data.Error.Detail)
			}
			return nil, fmt.Errorf(errMsg)
		case "processing", "pending":
			// Continue polling
			time.Sleep(pollInterval)
		default:
			c.logger.Printf("Unknown status: %s", status.Data.Status)
			time.Sleep(pollInterval)
		}
	}

	return nil, fmt.Errorf("video generation timed out after %d attempts", maxPollAttempts)
}

// DownloadVideo downloads the video from the provided URL
func (c *HeyGenClient) DownloadVideo(ctx context.Context, videoURL, outputPath string) error {
	c.logger.Printf("Downloading video from %s to %s", videoURL, outputPath)

	httpReq, err := http.NewRequestWithContext(ctx, "GET", videoURL, nil)
	if err != nil {
		return fmt.Errorf("failed to create download request: %w", err)
	}

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return fmt.Errorf("failed to download video: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download failed with status: %d", resp.StatusCode)
	}

	// Ensure output directory exists
	if err := os.MkdirAll(filepath.Dir(outputPath), 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	// Create output file
	outFile, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("failed to create output file: %w", err)
	}
	defer outFile.Close()

	// Copy video content to file
	written, err := io.Copy(outFile, resp.Body)
	if err != nil {
		return fmt.Errorf("failed to write video to file: %w", err)
	}

	c.logger.Printf("Successfully downloaded video (%d bytes)", written)
	return nil
}

// loadStoryText returns the story script that drives video generation.
// It reads the story directly from STORY_TEXT, or from the file referenced
// by STORY_FILE, in that order of precedence.
func loadStoryText() (string, error) {
	if text := os.Getenv("STORY_TEXT"); strings.TrimSpace(text) != "" {
		return strings.TrimSpace(text), nil
	}

	if path := os.Getenv("STORY_FILE"); path != "" {
		data, err := os.ReadFile(path)
		if err != nil {
			return "", fmt.Errorf("failed to read story file %q: %w", path, err)
		}
		story := strings.TrimSpace(string(data))
		if story == "" {
			return "", fmt.Errorf("story file %q is empty", path)
		}
		return story, nil
	}

	return "", fmt.Errorf("no story provided: set STORY_TEXT or STORY_FILE")
}

// createVideoRequest builds a video generation request that narrates the
// given story text.
func createVideoRequest(storyText string) VideoGenerateRequest {
	return VideoGenerateRequest{
		Test:    true, // Use test mode to avoid consuming credits during development
		Caption: false,
		Dimension: &Dimension{
			Width:  1280,
			Height: 720,
		},
		VideoInputs: []VideoInput{
			{
				Character: Character{
					Type:        "avatar",
					AvatarID:    "Kristin_public_3_20240108",
					AvatarStyle: "normal",
				},
				Voice: Voice{
					Type:      "text",
					VoiceID:   "1bd001e7e50f421d891986aad5158bc8",
					InputText: storyText,
					Speed:     1.0,
				},
				Background: Background{
					Type: "color",
					URL:  "#FFFFFF",
				},
			},
		},
	}
}

func main() {
	logger := log.New(os.Stdout, "[HeyGen Cronjob] ", log.LstdFlags|log.Lshortfile)
	logger.Println("Starting HeyGen video generation cronjob")

	// Get API key from environment
	apiKey := os.Getenv("HEY_GEN_AUTH_KEY")
	if apiKey == "" {
		logger.Fatal("HEY_GEN_AUTH_KEY environment variable is required")
	}

	// Setup graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		sig := <-sigChan
		logger.Printf("Received signal %v, initiating graceful shutdown", sig)
		cancel()
	}()

	// Load the story that will be narrated in the video
	storyText, err := loadStoryText()
	if err != nil {
		logger.Fatalf("Failed to load story: %v", err)
	}
	logger.Printf("Loaded story (%d characters)", len(storyText))

	// Create HeyGen client
	client := NewHeyGenClient(apiKey, logger)

	// Create video generation request
	videoReq := createVideoRequest(storyText)

	// Generate video
	videoID, err := client.GenerateVideo(ctx, videoReq)
	if err != nil {
		logger.Fatalf("Failed to generate video: %v", err)
	}

	logger.Printf("Video generation started with ID: %s", videoID)

	// Wait for video completion
	status, err := client.WaitForVideoCompletion(ctx, videoID)
	if err != nil {
		logger.Fatalf("Failed to complete video generation: %v", err)
	}

	if status.Data.VideoURL == "" {
		logger.Fatal("Video completed but no video URL provided")
	}

	// Generate unique filename
	timestamp := time.Now().Format("20060102_150405")
	filename := fmt.Sprintf("heygen_video_%s_%s.mp4", timestamp, uuid.New().String()[:8])
	outputPath := filepath.Join(getVideoOutputDir(), filename)

	// Download video
	if err := client.DownloadVideo(ctx, status.Data.VideoURL, outputPath); err != nil {
		logger.Fatalf("Failed to download video: %v", err)
	}

	logger.Printf("Video successfully saved to: %s", outputPath)
	logger.Printf("Video duration: %.2f seconds", status.Data.Duration)
	if status.Data.Thumbnail != "" {
		logger.Printf("Thumbnail URL: %s", status.Data.Thumbnail)
	}

	logger.Println("Cronjob completed successfully")
}