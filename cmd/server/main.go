package main

import (
	"fmt"
	"log"
	"os"

	"github.com/benrowe/storyblok-go-htmx/internal/config"
)

func main() {
	fmt.Println("Starting Storyblok Go HTMX Server...")
	
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}
	
	fmt.Printf("Environment: %s\n", cfg.Env)
	fmt.Printf("Port: %s\n", cfg.Port)
	fmt.Printf("Debug: %t\n", cfg.Debug)
	fmt.Printf("Storyblok Space ID: %s\n", cfg.Storyblok.SpaceID)
	
	// Placeholder for server initialization
	// This will be expanded in later stages
	
	log.Println("Configuration loaded successfully")
	log.Println("Server initialization placeholder")
	
	// Exit for now - will be replaced with actual server startup
	os.Exit(0)
}
