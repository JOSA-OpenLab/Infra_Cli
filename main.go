package main

import (
	"flag"
	"fmt"
	"infra-cli/internal/runner"
	"os"
)

const version = "1.0.0"

func main() {
	configPath := flag.String("config", "project.yaml", "Path to project configuration file")
	listTasks := flag.Bool("list", false, "List all tasks without running them")
	showVersion := flag.Bool("version", false, "Show version information")
	flag.Parse()

	// Show version if requested
	if *showVersion {
		fmt.Printf("Infra CLI v%s\n", version)
		return
	}

	// Load project configuration
	project, err := runner.LoadProject(*configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading project: %v\n", err)
		os.Exit(1)
	}

	// List tasks if requested
	if *listTasks {
		fmt.Println("Available tasks:")
		for i, task := range project.Tasks {
			fmt.Printf("  %d. %s\n", i+1, task.Name())
		}
		return
	}

	// Run all tasks
	if err := project.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "\n[ERROR] %v\n", err)
		os.Exit(1)
	}
}
