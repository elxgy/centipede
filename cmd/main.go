package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/joho/godotenv"
)

func main() {
	loadEnvFromExecutableDir()

	if err := Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error executing CLI: %s\n", err)
		os.Exit(1)
	}
}

func loadEnvFromExecutableDir() {
	executable, err := os.Executable()
	if err != nil {
		godotenv.Load()
		return
	}

	realExecutable, err := filepath.EvalSymlinks(executable)
	if err != nil {
		godotenv.Load()
		return
	}

	execDir := filepath.Dir(realExecutable)

	envPaths := []string{
		filepath.Join(execDir, ".env"),
		filepath.Join(execDir, "..", ".env"),
		filepath.Join(execDir, "..", "..", ".env"),
	}

	loaded := false
	for _, envPath := range envPaths {
		err = godotenv.Load(envPath)
		if err == nil {
			loaded = true
			break
		}
	}

	if !loaded {
		godotenv.Load()
	}
}
