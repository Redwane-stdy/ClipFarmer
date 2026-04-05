package pipeline

import (
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// EnhanceConfig controls clip enhancement.
type EnhanceConfig struct {
	MusicPath    string
	SfxDir       string
	MusicVolume  float64 // 0.0-1.0, default 0.25
	OrigVolume   float64 // 0.0-1.0, default 0.05
	SfxVolume    float64 // 0.0-1.0, default 1.0
	SpeedFactor  float64 // e.g. 1.1 for 10% speedup
	AddVignette  bool
}

// EnhanceClip adds music, SFX, and visual effects to a raw clip.
func EnhanceClip(rawClipPath string, beats []float64, clipStart float64, idx int, cfg EnhanceConfig, outputDir string) (string, error) {
	outPath := filepath.Join(outputDir, fmt.Sprintf("clip_%03d.mp4", idx))

	clipDur, err := GetVideoDuration(rawClipPath)
	if err != nil {
		return "", fmt.Errorf("get clip duration: %w", err)
	}

	// Collect SFX files
	sfxFiles := listSfxFiles(cfg.SfxDir)

	// Build FFmpeg command
	args := []string{"-y"}

	// Inputs
	args = append(args, "-i", rawClipPath)       // [0] video
	args = append(args, "-i", cfg.MusicPath)      // [1] music
	args = append(args, "-i", "assets/skull.png") // [2] skull overlay
	sfxInputIdx := 3

	// Find beats that fall within this clip's timeframe
	var clipBeats []float64
	for _, b := range beats {
		relTime := b - clipStart
		if relTime > 1.0 && relTime < clipDur-1.0 {
			clipBeats = append(clipBeats, relTime)
		}
	}

	// Add SFX inputs for each beat (randomly chosen)
	type sfxPlacement struct {
		inputIdx int
		time     float64
	}
	var sfxPlacements []sfxPlacement

	if len(sfxFiles) > 0 && len(clipBeats) > 0 {
		// Place SFX at up to 4 beats
		maxSfx := 4
		if len(clipBeats) < maxSfx {
			maxSfx = len(clipBeats)
		}
		for i := 0; i < maxSfx; i++ {
			sfxFile := sfxFiles[rand.Intn(len(sfxFiles))]
			args = append(args, "-i", sfxFile)
			sfxPlacements = append(sfxPlacements, sfxPlacement{
				inputIdx: sfxInputIdx,
				time:     clipBeats[i],
			})
			sfxInputIdx++
		}
	}

	// Build filter_complex
	var filters []string

	// Video filters: base processing
	vFilters := []string{}
	if cfg.SpeedFactor > 0 && cfg.SpeedFactor != 1.0 {
		vFilters = append(vFilters, fmt.Sprintf("setpts=%.4f*PTS", 1.0/cfg.SpeedFactor))
	}
	if cfg.AddVignette {
		vFilters = append(vFilters, "vignette=PI/5")
	}

	// Greyscale effect at each SFX timestamp
	effectDuration := 0.4
	for _, sp := range sfxPlacements {
		t := sp.time
		vFilters = append(vFilters,
			fmt.Sprintf("hue=s=0:enable='between(t,%.3f,%.3f)'", t, t+effectDuration))
	}

	if len(vFilters) > 0 {
		filters = append(filters, fmt.Sprintf("[0:v]%s[v_base]", strings.Join(vFilters, ",")))
	} else {
		filters = append(filters, "[0:v]null[v_base]")
	}

	// Skull overlay: scale skull PNG + overlay at each SFX timestamp
	if len(sfxPlacements) > 0 {
		// Build enable condition: show skull during any SFX window
		var enableParts []string
		for _, sp := range sfxPlacements {
			enableParts = append(enableParts, fmt.Sprintf("between(t\\,%.3f\\,%.3f)", sp.time, sp.time+effectDuration))
		}
		enableExpr := strings.Join(enableParts, "+")

		filters = append(filters, "[2:v]scale=300:300[skull]")
		filters = append(filters, fmt.Sprintf(
			"[v_base][skull]overlay=x=(W-w)/2:y=(H-h)/2:enable='%s'[vout]",
			enableExpr))
	} else {
		filters = append(filters, "[v_base]null[vout]")
	}

	// Audio: original video audio (lowered)
	origVol := cfg.OrigVolume
	if origVol == 0 {
		origVol = 0.05
	}
	filters = append(filters, fmt.Sprintf("[0:a]volume=%.2f[a_orig]", origVol))

	// Audio: music (looped to clip duration, lowered)
	musicVol := cfg.MusicVolume
	if musicVol == 0 {
		musicVol = 0.25
	}
	filters = append(filters, fmt.Sprintf("[1:a]aloop=loop=-1:size=2e+09,atrim=0:%.3f,volume=%.2f[a_music]", clipDur, musicVol))

	// Audio: speed adjustment for audio tracks
	aTempoFilter := ""
	if cfg.SpeedFactor > 0 && cfg.SpeedFactor != 1.0 {
		aTempoFilter = fmt.Sprintf(",atempo=%.4f", cfg.SpeedFactor)
	}

	// Mix SFX with delays
	sfxLabels := []string{}
	for i, sp := range sfxPlacements {
		label := fmt.Sprintf("a_sfx%d", i)
		delayMs := int(sp.time * 1000)
		sfxVol := cfg.SfxVolume
		if sfxVol == 0 {
			sfxVol = 1.0
		}
		filters = append(filters, fmt.Sprintf("[%d:a]adelay=%d|%d,volume=%.2f[%s]",
			sp.inputIdx, delayMs, delayMs, sfxVol, label))
		sfxLabels = append(sfxLabels, fmt.Sprintf("[%s]", label))
	}

	// Final audio mix
	audioInputs := "[a_orig][a_music]" + strings.Join(sfxLabels, "")
	mixInputCount := 2 + len(sfxLabels)
	filters = append(filters, fmt.Sprintf("%samix=inputs=%d:dropout_transition=99%s[aout]",
		audioInputs, mixInputCount, aTempoFilter))

	filterComplex := strings.Join(filters, ";")

	args = append(args,
		"-filter_complex", filterComplex,
		"-map", "[vout]", "-map", "[aout]",
		"-c:v", "libx264", "-preset", "fast", "-crf", "23",
		"-c:a", "aac", "-b:a", "192k",
		"-movflags", "+faststart",
		"-shortest",
		outPath,
	)

	cmd := exec.Command("ffmpeg", args...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("ffmpeg enhance failed: %w\noutput: %s", err, string(output))
	}

	return outPath, nil
}

func listSfxFiles(dir string) []string {
	if dir == "" {
		return nil
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var files []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		ext := strings.ToLower(filepath.Ext(e.Name()))
		if ext == ".mp3" || ext == ".wav" || ext == ".ogg" || ext == ".aac" {
			files = append(files, filepath.Join(dir, e.Name()))
		}
	}
	return files
}
