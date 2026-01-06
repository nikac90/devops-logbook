package main

import (
	"fmt"
	"os"

	"github.com/nikac90/devops-logbook/internal/agent"
	"github.com/nikac90/devops-logbook/internal/server"
)

func main() {
	if os.Getenv("GEMINI_API_KEY") == "" {
		fmt.Println("Error: GEMINI_API_KEY environment variable is not set.")
		os.Exit(1)
	}

	// Initialize Agent
	// Note: You can change the model here if needed.
	a := agent.New("gemini-2.0-flash-exp")
	fmt.Printf("🤖 Agent initialized (%s)\n", a.Name())

	// Initialize Server
	srv := server.New(a)

	// Run
	addr := ":8080"
	fmt.Printf("🌍 Server starting at http://localhost%s\n", addr)
	if err := srv.Start(addr); err != nil {
		fmt.Printf("❌ Server error: %v\n", err)
		os.Exit(1)
	}
}
