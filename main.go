package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"clipfarmer/pipeline"
)

func main() {
	videoPath := flag.String("video", "", "Path to source video file")
	urlPath := flag.String("url", "", "YouTube URL to download (alternative to --video)")
	musicPath := flag.String("music", "", "Path to music file")
	sfxDir := flag.String("sfx", "", "Path to directory containing SFX files")
	n := flag.Int("n", 10, "Number of clips to generate")
	workers := flag.Int("workers", 4, "Number of parallel workers")
	minDur := flag.Float64("min", 15, "Minimum clip duration (seconds)")
	maxDur := flag.Float64("max", 45, "Maximum clip duration (seconds)")
	minGap := flag.Float64("gap", 30, "Minimum seconds between clips")
	outputDir := flag.String("output", "output", "Output directory")
	speedFactor := flag.Float64("speed", 1.1, "Speed multiplier (1.0 = normal)")

	flag.Parse()

	// Download from URL if provided
	if *urlPath != "" && *videoPath == "" {
		log.Println("=== DOWNLOADING video from URL ===")
		downloaded, err := pipeline.Download(*urlPath, "input")
		if err != nil {
			log.Fatalf("Download failed: %v", err)
		}
		videoPath = &downloaded
		log.Printf("Downloaded: %s", *videoPath)
	}

	if *videoPath == "" || *musicPath == "" {
		fmt.Fprintln(os.Stderr, "Usage: tiktok-pipeline --url <youtube_url> --music <path> --sfx <path>")
		fmt.Fprintln(os.Stderr, "   or: tiktok-pipeline --video <path> --music <path> --sfx <path>")
		flag.PrintDefaults()
		os.Exit(1)
	}

	// Create output directory
	if err := os.MkdirAll(*outputDir, 0755); err != nil {
		log.Fatalf("Create output dir: %v", err)
	}

	// Step 1: Analyze
	log.Println("=== ANALYZING video + music ===")
	analyzeCfg := pipeline.AnalyzeConfig{
		MinGap: *minGap,
		MaxN:   *n,
	}
	moments, beatResult, err := pipeline.Analyze(*videoPath, *musicPath, analyzeCfg)
	if err != nil {
		log.Fatalf("Analysis failed: %v", err)
	}
	log.Printf("Found %d moments, %d beats (%.1f BPM)", len(moments), len(beatResult.Beats), beatResult.BPM)

	if len(moments) == 0 {
		log.Fatal("No key moments detected. Try a longer or more dynamic video.")
	}

	// Get video duration
	videoDur, err := pipeline.GetVideoDuration(*videoPath)
	if err != nil {
		log.Fatalf("Get video duration: %v", err)
	}
	log.Printf("Video duration: %.1fs", videoDur)

	// Limit N to available moments
	clipCount := *n
	if clipCount > len(moments) {
		clipCount = len(moments)
		log.Printf("Only %d moments available, generating %d clips", len(moments), clipCount)
	}

	// Step 2+3: Build jobs
	cutCfg := pipeline.CutConfig{
		MinDuration: *minDur,
		MaxDuration: *maxDur,
		PrePad:      2.0,
	}
	enhCfg := pipeline.EnhanceConfig{
		MusicPath:   *musicPath,
		SfxDir:      *sfxDir,
		MusicVolume: 0.25,
		OrigVolume:  0.05,
		SfxVolume:   0.8,
		SpeedFactor: *speedFactor,
		AddVignette: true,
	}

	var jobs []pipeline.Job
	for i := 0; i < clipCount; i++ {
		jobs = append(jobs, pipeline.Job{
			Index:     i + 1,
			Moment:    moments[i],
			VideoPath: *videoPath,
			VideoDur:  videoDur,
			CutCfg:    cutCfg,
			EnhCfg:    enhCfg,
			Beats:     beatResult.Beats,
			OutputDir: *outputDir,
		})
	}

	// Step 4: Process in parallel
	log.Printf("=== GENERATING %d clips with %d workers ===", clipCount, *workers)
	results := pipeline.ProcessAll(jobs, *workers)

	// Report
	success := 0
	for _, r := range results {
		if r.Err != nil {
			log.Printf("FAIL clip %d: %v", r.Index, r.Err)
		} else {
			log.Printf("OK   clip %d: %s", r.Index, r.ClipPath)
			success++
		}
	}

	log.Printf("=== DONE: %d/%d clips generated in %s ===", success, clipCount, *outputDir)
}
