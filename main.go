package main

import (
	"log"
	"redjax/pingo/cmd"
	"redjax/pingo/internal/utils"

	"github.com/spf13/cobra"
)

func main() {
	// Define the root command
	rootCmd := cmd.NewRootCmd()

	// Initialize logging before executing commands
	cobra.OnInitialize(func() {
		utils.InitLogger(cmd.Debug, cmd.LogFile)
	})

	// Execute the root command
	if err := rootCmd.Execute(); err != nil {
		log.Fatalf("Application exited with error: %v", err)
	}

	// Ensure logs are properly flushed before exiting
	utils.CloseLogger()
}
