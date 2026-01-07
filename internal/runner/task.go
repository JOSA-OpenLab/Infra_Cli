package runner

import (
    // "infra-cli/internal/tasks"
    // "log"
)

type Task interface {
    Name() string
    Run() error
}
