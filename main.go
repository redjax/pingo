package main

import (
	"fmt"
	"os"
	"redjax/pingo/cmd"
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
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Println("Use 'pingo --help' for more information & available commands.")
		},
	}

	// Define global flags
	rootCmd.PersistentFlags().BoolVar(&debug, "debug", false, "Enable debug logging")
	rootCmd.PersistentFlags().StringVar(&logFile, "file-log", "", "Log output to file")

	// Add the ping subcommand
	rootCmd.AddCommand(cmd.NewPingCmd())

	return rootCmd
}

func main() {
	// Initialize logging
	utils.InitLogger(debug, logFile)

	rootCmd := NewRootCmd()
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	os.Exit(0)
}
