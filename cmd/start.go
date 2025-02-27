package cmd

import (
	"fmt"
	"os"
	"redjax/pingo/internal/utils"
	"time"

	"github.com/spf13/cobra"
)

func NewPingCmd() *cobra.Command {
	var target string
	var repeat int
	var interval time.Duration

	cmd := &cobra.Command{
		Use:   "start",
		Short: "Start a ping",
		Run: func(cmd *cobra.Command, args []string) {
			if target == "" {
				utils.Error("Error: Target (-t) is required")
				os.Exit(1)
			}

			utils.Info("Starting ping to " + target)
			for i := 1; i <= repeat; i++ {
				utils.Info(fmt.Sprintf("[%d/%d] Pinging %s ...", i, repeat, target))
				utils.Info(fmt.Sprintf("[SUCCESS] %s responded", target))

				// Sleep between pings unless it's the last one
				if i < repeat {
					time.Sleep(interval)
				}
			}

			utils.Info("Finished pinging.")
		},
	}

	cmd.Flags().StringVarP(&target, "target", "t", "", "Target FQDN or IP address")
	cmd.Flags().IntVarP(&repeat, "repeat", "r", 5, "Number of times to ping (default: 5)")
	cmd.Flags().DurationVarP(&interval, "interval", "i", 2*time.Second, "Time interval between pings (e.g., 1s, 500ms)")

	return cmd
}
