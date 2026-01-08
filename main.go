package main

import (
	"log"

	"ubersnaptest/cmd"
)

func main() {
	if err := cmd.Execute(); err != nil {
		log.Fatalf("Failed to start application: %v", err)
	}
}
