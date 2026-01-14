package runner

import (
	"fmt"
	"time"
)

// Hook represents a function that can be executed before or after a task
type Hook func(taskName string) error

// TaskHooks contains pre and post execution hooks
type TaskHooks struct {
	PreRun  []Hook
	PostRun []Hook
}

// DefaultHooks returns a set of default hooks for logging and timing
func DefaultHooks() *TaskHooks {
	return &TaskHooks{
		PreRun: []Hook{
			LogStartHook,
		},
		PostRun: []Hook{
			LogEndHook,
		},
	}
}

// LogStartHook logs when a task starts
func LogStartHook(taskName string) error {
	fmt.Printf("[*] Starting task '%s' at %s\n", taskName, time.Now().Format("15:04:05"))
	return nil
}

// LogEndHook logs when a task completes
func LogEndHook(taskName string) error {
	fmt.Printf("[OK] Completed task '%s' at %s\n", taskName, time.Now().Format("15:04:05"))
	return nil
}

// ExecuteHooks runs all hooks in sequence
func ExecuteHooks(hooks []Hook, taskName string) error {
	for _, hook := range hooks {
		if err := hook(taskName); err != nil {
			return fmt.Errorf("hook failed: %w", err)
		}
	}
	return nil
}

// RunTaskWithHooks executes a task with pre and post hooks
func RunTaskWithHooks(task Task, hooks *TaskHooks) error {
	if hooks == nil {
		return task.Run()
	}

	// Execute pre-run hooks
	if err := ExecuteHooks(hooks.PreRun, task.Name()); err != nil {
		return err
	}

	// Run the task
	if err := task.Run(); err != nil {
		return err
	}

	// Execute post-run hooks
	if err := ExecuteHooks(hooks.PostRun, task.Name()); err != nil {
		return err
	}

	return nil
}
