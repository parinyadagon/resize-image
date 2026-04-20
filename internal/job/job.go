package job

import "github.com/disintegration/imaging"

type ResizeConfig struct {
	Width  int
	Height int
	Filter imaging.ResampleFilter
	Force  bool
}

type Job struct {
	InputPath  string
	OutputPath string
	Config     ResizeConfig
}

type Result struct {
	Job Job
	Err error
}
