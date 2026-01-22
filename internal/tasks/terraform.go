package tasks

import (
	"fmt"
	"os/exec"
)

type TerraformTask struct {
	TaskName string `yaml:"name"`
	Path     string `yaml:"path"`
	Command  string `yaml:"command"` // init, plan, apply, destroy
}

func (t *TerraformTask) Name() string {
	return t.TaskName
}

func (t *TerraformTask) Run() error {
	fmt.Printf("=> Running Terraform task: %s\n", t.TaskName)
	fmt.Printf("   Path: %s\n", t.Path)

	cmd := "plan"
	if t.Command != "" {
		cmd = t.Command
	}

	fmt.Printf("   Command: terraform %s\n", cmd)

	execCmd := exec.Command("terraform", cmd, "-chdir="+t.Path)
	execCmd.Stdout = nil
	execCmd.Stderr = nil

	if err := execCmd.Run(); err != nil {
		return fmt.Errorf("terraform %s failed: %w", cmd, err)
	}

	fmt.Printf("[OK] Terraform task completed: %s\n", t.TaskName)
	return nil
}
