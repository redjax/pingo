package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

func NewRootCmd() *cobra.Command {
	rootCmd := &cobra.Command{
		Use:   "pingo",
		Short: "Ping a target repeatedly",
		Run: func(cmd *cobra.Command, args []string) {
			// If no subcommand is provided, print usage
			fmt.Println("Use 'pingo --help' for more information & available commands.")
		},
	}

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
