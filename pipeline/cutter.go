package pipeline

import (
	"fmt"
	"math"
	"os/exec"
	"path/filepath"
)

// CutConfig controls clip extraction.
type CutConfig struct {
	MinDuration float64 // minimum clip length in seconds
	MaxDuration float64 // maximum clip length in seconds
	PrePad      float64 // seconds before the moment to include
}

// CutClip extracts a single clip from the video around a moment.
// Returns the path to the raw clip file.
func CutClip(videoPath string, moment Moment, idx int, videoDur float64, cfg CutConfig, outputDir string) (string, error) {
	start := math.Max(0, moment.Time-cfg.PrePad)
	duration := cfg.MinDuration + (cfg.MaxDuration-cfg.MinDuration)*0.5 // mid-range default

	// Don't exceed video duration
	if start+duration > videoDur {
		duration = videoDur - start
	}
	if duration < cfg.MinDuration {
		// Try shifting start earlier
		start = math.Max(0, videoDur-cfg.MinDuration)
		duration = videoDur - start
	}

	outPath := filepath.Join(outputDir, fmt.Sprintf("clip_raw_%03d.mp4", idx))

	// FFmpeg: extract clip + crop to 9:16 (1080x1920)
	cmd := exec.Command("ffmpeg", "-y",
		"-ss", fmt.Sprintf("%.3f", start),
		"-i", videoPath,
		"-t", fmt.Sprintf("%.3f", duration),
		"-vf", "scale=1080:1920:force_original_aspect_ratio=increase,crop=1080:1920",
		"-c:v", "libx264", "-preset", "fast", "-crf", "23",
		"-c:a", "aac", "-b:a", "128k",
		"-movflags", "+faststart",
		outPath,
	)

	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("ffmpeg cut failed: %w\noutput: %s", err, string(output))
	}

	return outPath, nil
}
