package utils

import (
	"fmt"
	"io"
	"log"
	"os"
)

var (
	debugMode bool
	logFile   *os.File
	logger    *log.Logger
)

// InitLogger initializes the logger
func InitLogger(debug bool, logFilePath string) {
	debugMode = debug

	// Close the previous log file if it exists
	if logFile != nil {
		logFile.Close()
	}

	var err error
	if logFilePath != "" {
		logFile, err = os.OpenFile(logFilePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
		if err != nil {
			fmt.Println("Error opening log file:", err)
			os.Exit(1)
		}
	}

	// Default output: only stdout
	outputs := []io.Writer{os.Stdout}

	// If logging to a file, append it to outputs
	if logFilePath != "" {
		outputs = append(outputs, logFile)
	}

	// Combine outputs and apply only **one** log writer
	multiWriter := io.MultiWriter(outputs...)
	logger = log.New(multiWriter, "", log.LstdFlags|log.Lshortfile)

	logger.Println("Logger initialized - Debug mode:", debugMode)
}

// Info logs an informational message
func Info(msg string) {
	logger.Println("[INFO]", msg)
}

// Debug logs a debug message if debug mode is enabled
func Debug(msg string) {
	if debugMode {
		logger.Println("[DEBUG]", msg)
	}
}

// Error logs an error message
func Error(msg string) {
	logger.Println("[ERROR]", msg)
}
