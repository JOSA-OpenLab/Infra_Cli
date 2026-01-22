package runner

import (
	"fmt"
	"infra-cli/internal/tasks"
	"os"

	"gopkg.in/yaml.v3"
)

type Project struct {
	Tasks []Task
}

type TaskConfig struct {
	Type string                 `yaml:"type"`
	Data map[string]interface{} `yaml:",inline"`
}

type ProjectYAML struct {
	Tasks []TaskConfig `yaml:"tasks"`
}

func LoadProject(configPath string) (*Project, error) {
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config: %w", err)
	}

	var config ProjectYAML
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse YAML: %w", err)
	}

	project := &Project{
		Tasks: make([]Task, 0, len(config.Tasks)),
	}

	for _, taskConfig := range config.Tasks {
		task, err := createTask(taskConfig)
		if err != nil {
			return nil, fmt.Errorf("failed to create task: %w", err)
		}
		project.Tasks = append(project.Tasks, task)
	}

	return project, nil
}

func createTask(config TaskConfig) (Task, error) {
	// Re-marshal and unmarshal to get proper struct
	data, err := yaml.Marshal(config.Data)
	if err != nil {
		return nil, err
	}

	switch config.Type {
	case "terraform":
		var task tasks.TerraformTask
		if err := yaml.Unmarshal(data, &task); err != nil {
			return nil, err
		}
		return &task, nil
	case "docker":
		var task tasks.DockerTask
		if err := yaml.Unmarshal(data, &task); err != nil {
			return nil, err
		}
		return &task, nil
	case "python":
		var task tasks.PythonTask
		if err := yaml.Unmarshal(data, &task); err != nil {
			return nil, err
		}
		return &task, nil
	default:
		return nil, fmt.Errorf("unknown task type: %s", config.Type)
	}
}

func (p *Project) Run() error {
	fmt.Printf("\n=> Starting Infra CLI - Running %d tasks\n\n", len(p.Tasks))

	for i, task := range p.Tasks {
		fmt.Printf("--- Task %d/%d ---\n", i+1, len(p.Tasks))

		if err := task.Run(); err != nil {
			return fmt.Errorf("task '%s' failed: %w", task.Name(), err)
		}

		fmt.Println()
	}

	fmt.Println("=> All tasks completed successfully!")
	return nil
}
