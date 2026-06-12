package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/google/uuid"
)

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
