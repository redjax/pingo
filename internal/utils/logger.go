package utils

import (
	"io"
	"log"
	"os"
)

var Logger = log.New(os.Stdout, "", log.LstdFlags)

func InitLogger(debug bool, logFile string) {
	if debug {
		// Add a timestamp and file:lineno to log messages
		Logger.SetFlags(log.LstdFlags | log.Lshortfile)
	} else {
		Logger.SetFlags(log.LstdFlags)
	}

	var writers []io.Writer
	writers = append(writers, os.Stdout)

	// If logFile is provided, redirect logs to a file
	if logFile != "" {
		file, err := os.OpenFile(logFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
		if err != nil {
			log.Fatalf("Failed to open log file: %v", err)
		}

		// Add file logging
		writers = append(writers, file)
	}

	// Log to both stdout and file if file logging is enabled
	multiWriter := io.MultiWriter(writers...)
	Logger.SetOutput(multiWriter)
}
