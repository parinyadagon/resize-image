package loader

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"github.com/parinyadagon/resize-image/internal/job"
	"strings"
)

func GenerateJobs(ctx context.Context, inputDir, outputDir string, cfg job.ResizeConfig) (<-chan job.Job, error) {
	entries, err := os.ReadDir(inputDir)
	if err != nil {
		return nil, fmt.Errorf("read dir %s: %w", inputDir, err)
	}

	allowed := map[string]bool{
		".jpg": true, ".jpeg": true, ".png": true, ".gif": true,
	}

	jobs := make(chan job.Job)
	go func() {
		defer close(jobs)
		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}
			ext := strings.ToLower(filepath.Ext(entry.Name()))
			if !allowed[ext] {
				continue
			}
			j := job.Job{
				InputPath:  filepath.Join(inputDir, entry.Name()),
				OutputPath: filepath.Join(outputDir, entry.Name()),
				Config:     cfg,
			}
			select {
			case jobs <- j:
			case <-ctx.Done():
				return
			}
		}
	}()

	return jobs, nil
}
