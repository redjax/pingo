package cmd

import (
	"log"
	"os"
	"redjax/pingo/internal/utils"

	"github.com/spf13/cobra"
)

func NewPingCmd() *cobra.Command {
	var target string
	var sleep int
	var repeat int

	cmd := &cobra.Command{
		Use:   "start",
		Short: "Start a ping",
		Run: func(cmd *cobra.Command, args []string) {
			// Check if a target is provided
			if target == "" {
				log.Println("Error: Target (-t) is required")
				os.Exit(1)
			}

			// Call internal ping function
			err := utils.Ping(target, sleep, repeat)
			if err != nil {
				log.Printf("Error: %v\n", err)
				os.Exit(1)
			}
		},
	}

	// Define flags
	cmd.Flags().StringVarP(&target, "target", "t", "", "Target FQDN or IP address")
	cmd.Flags().IntVarP(&sleep, "sleep", "s", 3, "Time in seconds to wait between pings")
	cmd.Flags().IntVarP(&repeat, "repeat", "r", 0, "Number of times to ping (0 for infinite)")

	return cmd
}
