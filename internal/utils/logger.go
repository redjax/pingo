package utils

import (
	"io"
	"log"
	"os"
)

var logFileHandle *os.File

// InitLogger configures logging based on debug mode and optional log file.
func InitLogger(debug bool, logFile string) {
	var logOutput io.Writer = os.Stdout // Default to stdout

	// If a log file is specified, open it
	if logFile != "" {
		f, err := os.OpenFile(logFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
		if err != nil {
			log.Fatalf("Failed to open log file: %v", err)
		}
		logFileHandle = f
		logOutput = io.MultiWriter(os.Stdout, f) // Log to both stdout and file
	}

	// Set the log output and format
	log.SetOutput(logOutput)
	log.SetFlags(log.Ldate | log.Ltime | log.Lshortfile) // Format: [DATE TIME FILE:LINE]

	// Print startup message
	log.Println("Logger initialized - Debug mode:", debug)

	// Debug mode adds filename + line number details
	if debug {
		log.SetFlags(log.Ldate | log.Ltime | log.Lshortfile | log.Lmicroseconds)
	}
}

// CloseLogger cleans up the log file handle
func CloseLogger() {
	if logFileHandle != nil {
		logFileHandle.Close()
	}
}
