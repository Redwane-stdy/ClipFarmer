package pipeline

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
)

// Download fetches a video from a URL using yt-dlp.
// Returns the path to the downloaded file.
func Download(url, outputDir string) (string, error) {
	outTemplate := filepath.Join(outputDir, "dl_%(title).30s.%(ext)s")

	cmd := exec.Command("yt-dlp",
		"-f", "best[height<=1080]",
		"--no-playlist",
		"-o", outTemplate,
		"--print", "after_move:filepath",
		url,
	)

	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("yt-dlp failed: %w\noutput: %s", err, string(out))
	}

	// The last non-empty line is the filepath
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	if len(lines) == 0 {
		return "", fmt.Errorf("yt-dlp produced no output")
	}
	filePath := strings.TrimSpace(lines[len(lines)-1])

	return filePath, nil
}
