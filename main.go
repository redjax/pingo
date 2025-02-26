package main

import (
	"os"
	"redjax/pingo/cmd"
)

func main() {
	// Initialize root command
	rootCmd := cmd.NewRootCmd()

	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
