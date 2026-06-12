package main

import (
	"fmt"
	"os"
	"strings"
)

const defaultVideoOutputDir = "/videos"

// getVideoOutputDir returns the directory videos are saved to, overridable
// via VIDEO_OUTPUT_DIR.
func getVideoOutputDir() string {
	if dir := os.Getenv("VIDEO_OUTPUT_DIR"); dir != "" {
		return dir
	}
	return defaultVideoOutputDir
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
