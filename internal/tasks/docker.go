package tasks

import (
	"fmt"
	"os/exec"
)

type DockerTask struct {
	TaskName string `yaml:"name"`
	Image    string `yaml:"image"`
	Action   string `yaml:"action"` // build, pull, run, stop
	Tag      string `yaml:"tag"`
}

func (d *DockerTask) Name() string {
	return d.TaskName
}

func (d *DockerTask) Run() error {
	fmt.Printf("=> Running Docker task: %s\n", d.TaskName)
	fmt.Printf("   Image: %s\n", d.Image)

	action := "pull"
	if d.Action != "" {
		action = d.Action
	}

	fmt.Printf("   Action: docker %s\n", action)

	var execCmd *exec.Cmd
	switch action {
	case "build":
		tag := d.Image
		if d.Tag != "" {
			tag = d.Tag
		}
		execCmd = exec.Command("docker", "build", "-t", tag, ".")
	case "pull":
		execCmd = exec.Command("docker", "pull", d.Image)
	case "run":
		execCmd = exec.Command("docker", "run", "-d", d.Image)
	default:
		return fmt.Errorf("unsupported docker action: %s", action)
	}

	execCmd.Stdout = nil
	execCmd.Stderr = nil

	if err := execCmd.Run(); err != nil {
		return fmt.Errorf("docker %s failed: %w", action, err)
	}

	fmt.Printf("[OK] Docker task completed: %s\n", d.TaskName)
	return nil
}
