package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"runtime"
	"syscall"

	"github.com/disintegration/imaging"

	"github.com/parinyadagon/resize-image/internal/job"
	"github.com/parinyadagon/resize-image/internal/loader"
	"github.com/parinyadagon/resize-image/internal/pipeline"
)

func main() {

	inputDir := flag.String("input", "./images", "input directory")
	outputDir := flag.String("output", "./output", "output directory")
	width := flag.Int("width", 300, "resize width (0 = auto)")
	height := flag.Int("height", 0, "resize height (0 = auto)")
	workers := flag.Int("workers", runtime.NumCPU(), "number of workers")
	force := flag.Bool("force", false, "re-process images that already exist in output directory")

	flag.Parse()

	if *width <= 0 && *height <= 0 {
		slog.Error("width or height must be greater than 0")
		os.Exit(1)
	}

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	cfg := job.ResizeConfig{Width: *width, Height: *height, Filter: imaging.Lanczos, Force: *force}

	jobs, err := loader.GenerateJobs(ctx, *inputDir, *outputDir, cfg)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	results := pipeline.Process(ctx, jobs, *workers)

	var success, failed int
	for res := range results {
		if res.Err != nil {
			slog.Error("job failed", "input", res.Job.InputPath, "error", res.Err)
			failed++
			continue
		}
		slog.Info("job done", "input", res.Job.InputPath, "output", res.Job.OutputPath)
		success++
	}

	slog.Info("finished", "success", success, "failed", failed)
	if failed > 0 {
		os.Exit(1) // บอก CI/CD ว่ามี error
	}
}
