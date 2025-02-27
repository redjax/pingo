package utils

import (
	"fmt"
	"strings"
)

func ParsePingOutput(output []byte, platform string) (bool, error) {
	var success bool

	if platform == "windows" {
		// On Windows, successful pings contain "Reply from"
		if strings.Contains(string(output), "Reply from") {
			success = true
		}
	} else if platform == "linux" {
		// On Linux, successful pings contain "bytes from"
		if strings.Contains(string(output), "bytes from") {
			success = true
		}
	} else {
		return false, fmt.Errorf("unsupported operating system: %s", platform)
	}

	return success, nil
}
