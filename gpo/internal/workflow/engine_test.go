package workflow

import (
	"context"
	"errors"
	"testing"
)

// fakeStep is a test double — a Step we control completely, so we
// can check exactly what the engine does with it.
type fakeStep struct {
	name    string
	failErr error
	ran     bool
}

func (f *fakeStep) Name() string { return f.name }
func (f *fakeStep) Run(ctx context.Context) error {
	f.ran = true
	return f.failErr
}

func TestEngine_RunsStepsInOrder(t *testing.T) {
	step1 := &fakeStep{name: "step1"}
	step2 := &fakeStep{name: "step2"}

	wf := &Workflow{
		ID:    "test-workflow",
		Steps: []Step{step1, step2},
	}

	engine := NewEngine()
	err := engine.Run(context.Background(), wf)

	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if !step1.ran {
		t.Error("expected step1 to run, but it didn't")
	}
	if !step2.ran {
		t.Error("expected step2 to run, but it didn't")
	}
}

func TestEngine_StopsOnFirstError(t *testing.T) {
	step1 := &fakeStep{name: "step1", failErr: errors.New("boom")}
	step2 := &fakeStep{name: "step2"}

	wf := &Workflow{
		ID:    "test-workflow",
		Steps: []Step{step1, step2},
	}

	engine := NewEngine()
	err := engine.Run(context.Background(), wf)

	if err == nil {
		t.Fatal("expected an error, got nil")
	}
	if !step1.ran {
		t.Error("expected step1 to run")
	}
	if step2.ran {
		t.Error("step2 should NOT have run after step1 failed, but it did")
	}
}