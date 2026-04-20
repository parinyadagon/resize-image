package resizer

import (
	"fmt"
	"os"
	"path/filepath"
	"github.com/parinyadagon/resize-image/internal/job"

	"github.com/disintegration/imaging"
)

func Resize(j job.Job) error {
	if !j.Config.Force {
		if _, err := os.Stat(j.OutputPath); err == nil {
			return nil
		}
	}

	src, err := imaging.Open(j.InputPath, imaging.AutoOrientation(true))
	if err != nil {
		return fmt.Errorf("open %s: %w", j.InputPath, err)
	}

	if err := os.MkdirAll(filepath.Dir(j.OutputPath), 0755); err != nil {
		return fmt.Errorf("mkdir %s: %w", j.OutputPath, err)
	}

	resized := imaging.Resize(src, j.Config.Width, j.Config.Height, j.Config.Filter)
	if err := imaging.Save(resized, j.OutputPath); err != nil {
		return fmt.Errorf("save %s: %w", j.OutputPath, err)
	}

	return nil
}
