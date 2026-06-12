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
	"path/filepath"
	"time"
)

const (
	heyGenAPIBaseURL = "https://api.heygen.com"
	pollInterval     = 10 * time.Second
	maxPollAttempts  = 180 // 30 minutes max (180 * 10 seconds)
)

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
	Type        string `json:"type"`
	AvatarID    string `json:"avatar_id"`
	AvatarStyle string `json:"avatar_style,omitempty"`
}

// Voice defines the voice and script
type Voice struct {
	Type      string  `json:"type"`
	VoiceID   string  `json:"voice_id"`
	InputText string  `json:"input_text"`
	Speed     float64 `json:"speed,omitempty"`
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
	Code int `json:"code"`
	Data struct {
		VideoID string `json:"video_id"`
	} `json:"data"`
	Message string `json:"message,omitempty"`
}

// VideoStatusResponse represents the video status check response
type VideoStatusResponse struct {
	Code int `json:"code"`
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
