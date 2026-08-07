package workflow

import (
	"context"
	"fmt"
)

type Engine struct{}

func NewEngine() *Engine {
	return &Engine{}
}

func (e *Engine) Run(ctx context.Context, wf *Workflow) error {
	for _, step := range wf.Steps {
		fmt.Printf("[workflow %s] running step: %s\n", wf.ID, step.Name())
		if err := step.Run(ctx); err != nil {
			return fmt.Errorf("step %q failed: %w", step.Name(), err)
		}
	}
	return nil
}