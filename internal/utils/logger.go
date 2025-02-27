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

	// Ensure stdLogger and fileLogger are always initialized
	if debugMode {
		stdLogger = log.New(os.Stdout, "", log.LstdFlags|log.Lshortfile)
	} else {
		stdLogger = log.New(os.Stdout, "", log.LstdFlags)
	}

	if logFile != nil {
		fileLogger = log.New(logFile, "", log.LstdFlags|log.Lshortfile)
	}
}

// Safe log function to avoid nil dereference
func logMessage(logger *log.Logger, level, msg string) {
	if logger != nil {
		logger.Println(level, msg)
	}
}

// Info logs an informational message
func Info(msg string) {
	logMessage(stdLogger, "[INFO]", msg)
	logMessage(fileLogger, "[INFO]", msg)
}

// Debug logs a debug message only if debug mode is enabled
func Debug(msg string) {
	if debugMode {
		logMessage(stdLogger, "[DEBUG]", msg)
	}
	logMessage(fileLogger, "[DEBUG]", msg)
}

// Error logs an error message
func Error(msg string) {
	logMessage(stdLogger, "[ERROR]", msg)
	logMessage(fileLogger, "[ERROR]", msg)
}
