package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var (
	Debug   bool
	LogFile string
)

func NewRootCmd() *cobra.Command {
	rootCmd := &cobra.Command{
		Use:   "pingo",
		Short: "Ping a target repeatedly",
		PersistentPreRun: func(cmd *cobra.Command, args []string) {
			fmt.Println("PersistentPreRun: Initializing logger...") // Debugging
		},
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Println("Use 'pingo --help' for more information & available commands.")
		},
	}

	// Define global flags (applies to all commands)
	rootCmd.PersistentFlags().BoolVar(&Debug, "debug", false, "Enable debug logging")
	rootCmd.PersistentFlags().StringVar(&LogFile, "file-log", "", "Log output to file")

	// Add the ping subcommand
	rootCmd.AddCommand(NewPingCmd())

	return rootCmd
}
