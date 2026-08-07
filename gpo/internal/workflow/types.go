package workflow

import "context"

type Step interface {
	Name() string
	Run(ctx context.Context) error
}

type Workflow struct {
	ID    string
	Steps []Step
}