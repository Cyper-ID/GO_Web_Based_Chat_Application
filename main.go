package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run main.go [gui|console]")
		fmt.Println("  gui     - Run with web GUI (recommended)")
		fmt.Println("  console - Run in console mode (server only)")
		os.Exit(1)
	}

	command := strings.ToLower(os.Args[1])

	switch command {
	case "gui":
		server := NewWebServer()
		server.Run(":8080")
	case "console":
		runConsoleServer()
	default:
		fmt.Printf("Unknown command: %s\n", command)
		os.Exit(1)
	}
}

func runConsoleServer() {
	log.Println("Chat server running (console mode)")
	log.Println("Connect via browser: http://localhost:8080")
	log.Println("Press Ctrl+C to stop")

	select {} // Keep running
}
