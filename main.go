package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"time"
)

func ping(target string, sleep int, repeat int) {
	var cmd *exec.Cmd
	var err error

	// Determine the operating system and set up the ping command accordingly
	if runtime.GOOS == "windows" {
		// Windows: ping <target> -n 1
		cmd = exec.Command("ping", target, "-n", "1")
	} else if runtime.GOOS == "linux" {
		// Linux: ping -c 1 <target>
		cmd = exec.Command("ping", "-c", "1", target)
	} else {
		fmt.Println("Unsupported operating system")
		return
	}

	// Run the ping command the specified number of times
	for i := 0; repeat == 0 || i < repeat; i++ {
		// Recreate the command in each loop iteration to avoid issues
		cmd = exec.Command(cmd.Path, cmd.Args[1:]...) // Recreate the command each time

		// Conditionally print the attempt number only if repeat > 0
		if repeat > 0 {
			fmt.Printf("Pinging %s... (Attempt %d)\n", target, i+1)
		} else {
			// Print a simpler message for infinite pings
			fmt.Printf("Pinging %s...\n", target)
		}

		err = cmd.Run()
		if err != nil {
			fmt.Printf("Error pinging %s: %v\n", target, err)
			return
		}

		// Sleep before the next ping
		if sleep > 0 {
			time.Sleep(time.Duration(sleep) * time.Second)
		}
	}

	// Inform the user if it's an infinite ping
	if repeat == 0 {
		fmt.Println("Pinging indefinitely. Press Ctrl+C to stop.")
		select {} // Block forever
	}
}

func main() {
	// Define flags
	target := flag.String("t", "", "Target FQDN or IP address")
	sleep := flag.Int("s", 1, "Time in seconds to wait between pings")
	repeat := flag.Int("r", 0, "Number of times to ping (0 for infinite)")

	// Parse the flags
	flag.Parse()

	// Check that the target is provided
	if *target == "" {
		fmt.Println("Usage: pingo -t <target> [-s <sleep>] [-r <repeat>]")
		os.Exit(1)
	}

	// Call the ping function
	ping(*target, *sleep, *repeat)
}
