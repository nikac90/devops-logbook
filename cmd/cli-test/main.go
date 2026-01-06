package main

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/markonikolic/devops-logbook/internal/agent"
)

func main() {
	if os.Getenv("GEMINI_API_KEY") == "" {
		fmt.Println("Error: GEMINI_API_KEY environment variable is not set.")
		os.Exit(1)
	}

	// Initialize Agent
	a := agent.New("gemini-flash-latest")

	fmt.Printf("🤖 Agent initialized (%s). Type 'exit' to quit.\n", a.Name())
	fmt.Println("---------------------------------------------------------")

	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Print("User: ")
		text, _ := reader.ReadString('\n')
		text = strings.TrimSpace(text)

		if text == "exit" {
			break
		}
		if text == "" {
			continue
		}

		// Run agent
		resp, err := a.Run(context.Background(), text)
		if err != nil {
			fmt.Printf("❌ Error: %v\n", err)
			continue
		}

		fmt.Printf("Agent: %s\n", resp)
		fmt.Println("---------------------------------------------------------")
	}
}
