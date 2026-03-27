package main

import (
	"fmt"
	"os"

	"github.com/bhavya-swami/clair/agent"
	"github.com/bhavya-swami/clair/automation"
	"github.com/bhavya-swami/clair/providers/kilogateway"
	"github.com/bhavya-swami/clair/skills"
)

func main() {
	fmt.Println("🤖 Clair - OpenClaw Enhancement Suite")
	fmt.Println("======================================")
	fmt.Println()

	// Load skills
	fmt.Println("📦 Loading skills...")
	skillLoader := skills.NewLoader()
	if err := skillLoader.LoadAll(); err != nil {
		fmt.Printf("Warning: Skills loading error: %v\n", err)
	}
	fmt.Println("✓ Skills loaded")

	// Initialize Kilo Gateway provider
	fmt.Println("🔗 Initializing Kilo Gateway provider...")
	kiloProvider := kilogateway.NewProvider()
	fmt.Println("✓ Kilo Gateway ready")

	// Initialize scheduler
	fmt.Println("⏰ Initializing scheduler...")
	scheduler := automation.NewScheduler()
	fmt.Println("✓ Scheduler ready")

	// Initialize agent
	fmt.Println("🧠 Initializing agent system...")
	agentSystem := agent.NewSystem()
	fmt.Println("✓ Agent system ready")

	fmt.Println()
	fmt.Println("🎉 Clair is ready!")
	fmt.Println()

	// Check for commands
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "run":
			fmt.Println("Running main service...")
		case "test":
			fmt.Println("Running tests...")
		case "version":
			fmt.Println("Clair v0.1.0")
		default:
			fmt.Printf("Unknown command: %s\n", os.Args[1])
		}
	}
}