package pipeline

import (
	"encoding/json"
	"fmt"
	"math"
	"os/exec"
	"sort"
	"strconv"
	"strings"
	"sync"
)

// Scene represents a detected scene change in the video.
type Scene struct {
	Start    float64 `json:"start"`
	End      float64 `json:"end"`
	Duration float64 `json:"duration"`
}

// BeatResult holds beat detection output.
type BeatResult struct {
	BPM   float64   `json:"bpm"`
	Beats []float64 `json:"beats"`
}

// Moment is a key moment in the video, combining scene + beat data.
type Moment struct {
	Time      float64
	Score     float64
	NearBeat  float64 // closest beat timestamp
	BeatDist  float64 // distance to nearest beat
}

// AnalyzeConfig controls moment detection.
type AnalyzeConfig struct {
	MinGap float64 // minimum seconds between selected moments
	MaxN   int     // maximum number of moments to return
}

// Analyze runs scene detection and beat detection in parallel,
// then merges results into ranked key moments.
func Analyze(videoPath, musicPath string, cfg AnalyzeConfig) ([]Moment, *BeatResult, error) {
	var (
		scenes []Scene
		beats  BeatResult
		scnErr error
		btErr  error
		wg     sync.WaitGroup
	)

	wg.Add(2)

	go func() {
		defer wg.Done()
		scenes, scnErr = runSceneDetect(videoPath)
	}()

	go func() {
		defer wg.Done()
		beats, btErr = runBeatDetect(musicPath)
	}()

	wg.Wait()

	if scnErr != nil {
		return nil, nil, fmt.Errorf("scene detect: %w", scnErr)
	}
	if btErr != nil {
		return nil, nil, fmt.Errorf("beat detect: %w", btErr)
	}

	moments := mergeMoments(scenes, beats.Beats)
	moments = enforceMinGap(moments, cfg.MinGap, cfg.MaxN)

	return moments, &beats, nil
}

func runSceneDetect(videoPath string) ([]Scene, error) {
	cmd := exec.Command("python3", "scripts/scene_detect.py", videoPath)
	out, err := cmd.Output()
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			return nil, fmt.Errorf("scene_detect.py failed: %s", string(ee.Stderr))
		}
		return nil, err
	}

	var scenes []Scene
	if err := json.Unmarshal(out, &scenes); err != nil {
		return nil, fmt.Errorf("parse scene JSON: %w (raw: %s)", err, string(out))
	}
	return scenes, nil
}

func runBeatDetect(musicPath string) (BeatResult, error) {
	cmd := exec.Command("python3", "scripts/beat_detect.py", musicPath)
	out, err := cmd.Output()
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			return BeatResult{}, fmt.Errorf("beat_detect.py failed: %s", string(ee.Stderr))
		}
		return BeatResult{}, err
	}

	var result BeatResult
	if err := json.Unmarshal(out, &result); err != nil {
		return BeatResult{}, fmt.Errorf("parse beat JSON: %w (raw: %s)", err, string(out))
	}
	return result, nil
}

// GetVideoDuration returns the duration of a video file in seconds.
func GetVideoDuration(path string) (float64, error) {
	cmd := exec.Command("ffprobe", "-v", "quiet",
		"-show_entries", "format=duration",
		"-of", "csv=p=0", path)
	out, err := cmd.Output()
	if err != nil {
		return 0, fmt.Errorf("ffprobe duration: %w", err)
	}
	return strconv.ParseFloat(strings.TrimSpace(string(out)), 64)
}

// mergeMoments combines scene changes with beats to produce ranked moments.
func mergeMoments(scenes []Scene, beats []float64) []Moment {
	var moments []Moment

	for _, s := range scenes {
		m := Moment{Time: s.Start, Score: 1.0}

		// Find nearest beat
		minDist := math.MaxFloat64
		nearBeat := 0.0
		for _, b := range beats {
			d := math.Abs(s.Start - b)
			if d < minDist {
				minDist = d
				nearBeat = b
			}
		}
		m.NearBeat = nearBeat
		m.BeatDist = minDist

		// Boost score if scene change is near a beat (< 0.5s)
		if minDist < 0.5 {
			m.Score = 2.0
		}

		moments = append(moments, m)
	}

	// If no scene changes detected, create moments from beats directly
	if len(moments) == 0 && len(beats) > 0 {
		for _, b := range beats {
			moments = append(moments, Moment{
				Time:     b,
				Score:    0.8,
				NearBeat: b,
				BeatDist: 0,
			})
		}
	}

	// Sort by score descending, then by time
	sort.Slice(moments, func(i, j int) bool {
		if moments[i].Score != moments[j].Score {
			return moments[i].Score > moments[j].Score
		}
		return moments[i].Time < moments[j].Time
	})

	return moments
}

// enforceMinGap filters moments to ensure minimum spacing between them.
// Picks the highest-scored moments first, then removes any too close.
func enforceMinGap(moments []Moment, minGap float64, maxN int) []Moment {
	if minGap <= 0 && maxN <= 0 {
		return moments
	}

	// moments are already sorted by score desc — pick greedily
	var selected []Moment
	for _, m := range moments {
		tooClose := false
		for _, s := range selected {
			if math.Abs(m.Time-s.Time) < minGap {
				tooClose = true
				break
			}
		}
		if !tooClose {
			selected = append(selected, m)
		}
		if maxN > 0 && len(selected) >= maxN {
			break
		}
	}

	// Re-sort by time for chronological clip order
	sort.Slice(selected, func(i, j int) bool {
		return selected[i].Time < selected[j].Time
	})

	return selected
}
