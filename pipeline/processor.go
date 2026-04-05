package pipeline

import (
	"fmt"
	"log"
	"os"
	"sync"
)

// Job represents a single clip to produce.
type Job struct {
	Index     int
	Moment    Moment
	VideoPath string
	VideoDur  float64
	CutCfg    CutConfig
	EnhCfg    EnhanceConfig
	Beats     []float64
	OutputDir string
}

// Result from processing a job.
type Result struct {
	Index    int
	ClipPath string
	Err      error
}

// ProcessAll runs N clip jobs in parallel using a worker pool.
func ProcessAll(jobs []Job, workers int) []Result {
	jobCh := make(chan Job, len(jobs))
	resultCh := make(chan Result, len(jobs))

	var wg sync.WaitGroup

	// Start workers
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for job := range jobCh {
				log.Printf("[worker %d] Processing clip %d (moment: %.1fs)", id, job.Index, job.Moment.Time)

				// Step 1: Cut
				rawPath, err := CutClip(job.VideoPath, job.Moment, job.Index, job.VideoDur, job.CutCfg, job.OutputDir)
				if err != nil {
					resultCh <- Result{Index: job.Index, Err: fmt.Errorf("cut: %w", err)}
					continue
				}

				// Step 2: Enhance
				finalPath, err := EnhanceClip(rawPath, job.Beats, job.Moment.Time-job.CutCfg.PrePad, job.Index, job.EnhCfg, job.OutputDir)
				if err != nil {
					resultCh <- Result{Index: job.Index, Err: fmt.Errorf("enhance: %w", err)}
					continue
				}

				// Cleanup raw file
				os.Remove(rawPath)

				log.Printf("[worker %d] Clip %d done: %s", id, job.Index, finalPath)
				resultCh <- Result{Index: job.Index, ClipPath: finalPath}
			}
		}(w)
	}

	// Send jobs
	for _, j := range jobs {
		jobCh <- j
	}
	close(jobCh)

	// Wait and collect
	go func() {
		wg.Wait()
		close(resultCh)
	}()

	var results []Result
	for r := range resultCh {
		results = append(results, r)
	}

	return results
}
