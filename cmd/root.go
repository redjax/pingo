package cmd

import (
	"fmt"
	"os"

	"redjax/pingo/internal/utils"

	"github.com/spf13/cobra"
)

var (
	debug   bool
	logFile string
)

func NewRootCmd() *cobra.Command {
	rootCmd := &cobra.Command{
		Use:   "pingo",
		Short: "Ping a target repeatedly",
		PersistentPreRun: func(cmd *cobra.Command, args []string) {
			// Initialize logging
			utils.InitLogger(debug, logFile)
		},
		Run: func(cmd *cobra.Command, args []string) {
			// If no subcommand is provided, print usage
			fmt.Println("Use 'pingo --help' for more information & available commands.")
		},
	}

	// Define global flags
	rootCmd.PersistentFlags().BoolVar(&debug, "debug", false, "Enable debug logging")
	rootCmd.PersistentFlags().StringVar(&logFile, "file-log", "", "Log output to file")

	// Add the ping subcommand
	rootCmd.AddCommand(NewPingCmd())

	return rootCmd
}

func Execute() {
	if err := NewRootCmd().Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
