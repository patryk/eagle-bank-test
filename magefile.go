//go:build mage

package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/exec"
	"time"
)

// Default target used by `mage` with no arguments.
var Default = Test

// Test runs unit tests (does not require docker-compose running).
func Test() error {
	fmt.Println("Running unit tests...")
	return sh("go", "test", "./internal/...", "-count=1", "-v")
}

// TestIntegration runs integration tests against a real PostgreSQL database.
// It requires docker-compose to be running first (`mage up`).
func TestIntegration() error {
	fmt.Println("Running integration tests...")
	return sh("go", "test", "./internal/...", "-tags=integration", "-count=1", "-v")
}

// Up starts the full service: docker-compose (postgres), waits for it,
// runs migrations, and starts the Go application.
func Up() error {
	fmt.Println("Starting PostgreSQL via docker-compose...")
	if err := sh("docker-compose", "up", "-d"); err != nil {
		return err
	}

	fmt.Println("Waiting for PostgreSQL to be ready...")
	for i := 0; i < 30; i++ {
		err := sh("docker-compose", "exec", "-T", "postgres", "pg_isready", "-U", "eagle", "-d", "eaglebank")
		if err == nil {
			break
		}
		time.Sleep(1 * time.Second)
	}

	fmt.Println("Running database migrations...")
	if err := sh("go", "run", "cmd/main/main.go"); err != nil {
		return err
	}

	fmt.Println("Service is running on http://localhost:8080")
	return nil
}

// Down stops docker-compose services.
func Down() error {
	fmt.Println("Stopping docker-compose services...")
	return sh("docker-compose", "down")
}

// Clean stops docker-compose and removes volumes, then cleans build artifacts.
func Clean() error {
	fmt.Println("Cleaning up...")
	if err := sh("docker-compose", "down", "-v"); err != nil {
		log.Println("docker-compose down error:", err)
	}
	if err := os.RemoveAll("./tmp"); err != nil {
		log.Println("cleanup error:", err)
	}
	fmt.Println("Cleanup complete.")
	return nil
}

// sh runs a command and forwards stdout/stderr.
func sh(name string, args ...string) error {
	cmd := exec.CommandContext(context.Background(), name, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
