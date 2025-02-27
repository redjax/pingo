package utils

import (
	"fmt"
	"log"
	"os/exec"
	"time"
)

func Ping(target string, sleep int, repeat int) error {
	platform := GetOS()

	var cmd *exec.Cmd

	if platform == "windows" {
		cmd = exec.Command("ping", target, "-n", "1")
	} else if platform == "linux" {
		cmd = exec.Command("ping", "-c", "1", target)
	} else {
		return fmt.Errorf("unsupported operating system: %s", platform)
	}

	// Inform user if it's an infinite ping
	if repeat == 0 {
		log.Println("Pinging indefinitely. Press CTRL+C to stop.")
	}

	// Run ping command specified number of times, or indefinitely
	for i := 0; repeat == 0 || i < repeat; i++ {
		// Recreate the command each loop
		cmd = exec.Command(cmd.Path, cmd.Args[1:]...)

		if repeat > 0 {
			log.Printf("[%d/%d] Pinging %s ... \n", i+1, repeat, target)
		} else {
			log.Printf("Pinging %s ...\n", target)
		}

		// Get output and error from running ping command
		output, err := cmd.CombinedOutput()

		// Analyze the output
		if err != nil {
			return fmt.Errorf("error pinging %s: %v", target, err)
		}

		// Parse output using the helper function
		success, parseErr := ParsePingOutput(output, platform)
		if parseErr != nil {
			return fmt.Errorf("error parsing ping output: %v", parseErr)
		}

		if success {
			log.Printf("[SUCCESS] %s responded\n", target)
		} else {
			log.Printf("[FAILURE] %s did not respond\n", target)
		}

		// Sleep between pings
		if sleep > 0 {
			time.Sleep(time.Duration(sleep) * time.Second)
		}
	}

	// Block indefinitely if repeat is 0
	if repeat == 0 {
		select {}
	}

	return nil
}
