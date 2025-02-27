package utils

import (
	"fmt"
	"log"
	"os"
)

var (
	debugMode  bool
	logFile    *os.File
	stdLogger  *log.Logger
	fileLogger *log.Logger
)

// InitLogger initializes separate loggers for stdout and file
func InitLogger(debug bool, logFilePath string) {
	debugMode = debug

	// Close any previously opened log file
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

	// Create a file logger (always includes file:line details)
	if logFile != nil {
		fileLogger = log.New(logFile, "", log.LstdFlags|log.Lshortfile)
	}

	// Create a standard output logger (no file:line unless debug)
	if debugMode {
		stdLogger = log.New(os.Stdout, "", log.LstdFlags|log.Lshortfile)
	} else {
		stdLogger = log.New(os.Stdout, "", log.LstdFlags)
	}

	stdLogger.Println("Logger initialized - Debug mode:", debugMode)
}

// Info logs an informational message
func Info(msg string) {
	stdLogger.Println("[INFO]", msg)
	if logFile != nil {
		fileLogger.Println("[INFO]", msg)
	}
}

// Debug logs a debug message only if debug mode is enabled
func Debug(msg string) {
	if debugMode {
		stdLogger.Println("[DEBUG]", msg)
	}
	if logFile != nil {
		fileLogger.Println("[DEBUG]", msg)
	}
}

// Error logs an error message
func Error(msg string) {
	stdLogger.Println("[ERROR]", msg)
	if logFile != nil {
		fileLogger.Println("[ERROR]", msg)
	}
}
