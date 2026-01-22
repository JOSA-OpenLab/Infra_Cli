package tasks

import (
	"fmt"
	"os/exec"
)

type PythonTask struct {
	TaskName string   `yaml:"name"`
	Script   string   `yaml:"script"`
	Args     []string `yaml:"args"`
}

func (p *PythonTask) Name() string {
	return p.TaskName
}

func (p *PythonTask) Run() error {
	fmt.Printf("=> Running Python task: %s\n", p.TaskName)
	fmt.Printf("   Script: %s\n", p.Script)

	cmdArgs := []string{p.Script}
	if len(p.Args) > 0 {
		cmdArgs = append(cmdArgs, p.Args...)
		fmt.Printf("   Args: %v\n", p.Args)
	}

	execCmd := exec.Command("python3", cmdArgs...)
	execCmd.Stdout = nil
	execCmd.Stderr = nil

	if err := execCmd.Run(); err != nil {
		return fmt.Errorf("python script failed: %w", err)
	}

	fmt.Printf("[OK] Python task completed: %s\n", p.TaskName)
	return nil
}
