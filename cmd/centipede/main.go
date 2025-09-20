package main

import (
	"fmt"
	"os"

	"github.com/Cabritto-Corps/centipede/cmd/centipede/cmd"
	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load()

	if err := cmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error executing CLI: %s\n", err)
		os.Exit(1)
	}
}
