# Contributing to Infra CLI

## Adding New Task Types

To add a new task type to Infra CLI:

### 1. Create the Task Implementation

Create a new file in `internal/tasks/` (e.g., `kubernetes.go`):

```go
package tasks

import (
    "fmt"
    "os/exec"
)

type KubernetesTask struct {
    TaskName  string `yaml:"name"`
    Manifest  string `yaml:"manifest"`
    Action    string `yaml:"action"` // apply, delete, etc.
}

func (k *KubernetesTask) Name() string {
    return k.TaskName
}

func (k *KubernetesTask) Run() error {
    fmt.Printf("=> Running Kubernetes task: %s\\n", k.TaskName)

    action := "apply"
    if k.Action != "" {
        action = k.Action
    }

    execCmd := exec.Command("kubectl", action, "-f", k.Manifest)

    if err := execCmd.Run(); err != nil {
        return fmt.Errorf("kubectl %s failed: %w", action, err)
    }

    fmt.Printf("[OK] Kubernetes task completed: %s\\n", k.TaskName)
    return nil
}
```

### 2. Register the Task Type

Add a case in `internal/runner/project.go` in the `createTask()` function:

```go
case "kubernetes":
    var task tasks.KubernetesTask
    if err := yaml.Unmarshal(data, &task); err != nil {
        return nil, err
    }
    return &task, nil
```

### 3. Update Documentation

Add the new task type to the README.md:

```markdown
### Kubernetes

- **manifest**: Path to Kubernetes manifest file
- **action**: kubectl action (apply, delete, etc.)
```

### 4. Create an Example

Add an example configuration in `examples/`:

```yaml
tasks:
  - type: kubernetes
    name: deploy-app
    manifest: ./k8s/deployment.yaml
    action: apply
```

## Code Style

- Follow standard Go formatting (`make fmt`)
- Run `make vet` before committing
- Keep functions focused and single-purpose
- Add comments for exported functions and types

## Testing

Test your changes:

```bash
# Build
make build

# Test listing
make list

# Test with example configs
./infra-cli --config examples/simple-example.yaml
```

## Simple Improvement Ideas

1. **Add retry logic**: Implement automatic retries for failed tasks
2. **Parallel execution**: Add support for running independent tasks concurrently
3. **Dry-run mode**: Add `--dry-run` flag to show what would be executed
4. **Task filtering**: Add ability to run specific tasks by name
5. **Environment variables**: Support for variable substitution in configs
6. **Logging levels**: Add verbose/quiet modes
7. **Task dependencies**: Define task execution order based on dependencies
8. **Timeout support**: Add configurable timeouts per task
9. **Output capture**: Save task outputs to files
10. **Status reporting**: JSON output format for CI/CD integration
