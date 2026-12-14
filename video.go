package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"os/exec"
)

func processVideoForFastStart(filePath string) (string, error) {
	outputFilePath := filePath + ".processing"
	cmd := exec.Command("ffmpeg", "-i", filePath, "-c", "copy", "-movflags", "faststart", "-f", "mp4", outputFilePath)
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("run ffmpeg: %w", err)
	}

	return outputFilePath, nil
}

func getVideoAspectRatio(filePath string) (string, error) {
	cmd := exec.Command("ffprobe", "-v", "error", "-print_format", "json", "-show_streams", filePath)
	var stdout bytes.Buffer
	cmd.Stdout = &stdout
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("run ffprobe: %w", err)
	}

	var probeOutput struct {
		Streams []struct {
			CodecType string `json:"codec_type"`
			Width     int    `json:"width"`
			Height    int    `json:"height"`
		} `json:"streams"`
	}
	if err := json.Unmarshal(stdout.Bytes(), &probeOutput); err != nil {
		return "", fmt.Errorf("parse ffprobe output: %w", err)
	}

	for _, stream := range probeOutput.Streams {
		if stream.CodecType != "video" {
			continue
		}
		if stream.Width <= 0 || stream.Height <= 0 {
			return "", fmt.Errorf("ffprobe returned invalid video dimensions: %dx%d", stream.Width, stream.Height)
		}

		ratio := float64(stream.Width) / float64(stream.Height)
		switch {
		case math.Abs(ratio-16.0/9.0) <= 0.01:
			return "16:9", nil
		case math.Abs(ratio-9.0/16.0) <= 0.01:
			return "9:16", nil
		default:
			return "other", nil
		}
	}

	return "", fmt.Errorf("ffprobe output contains no video stream")
}
