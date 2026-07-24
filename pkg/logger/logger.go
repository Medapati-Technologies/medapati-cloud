// Package logger provides a shared logging utility
package logger

import (
	"log"
	"os"
)

// logger is the shared logger instance.
// It writes logs to standard output with date and time.
var logger = log.New(
	os.Stdout,
	"",
	log.Ldate|log.Ltime,
)

// Info logs informational messages.
func Info(v ...any) {
	logger.SetPrefix("[INFO] ")
	logger.Println(v...)
}

// Warn logs warning messages.
func Warn(v ...any) {
	logger.SetPrefix("[WARN] ")
	logger.Println(v...)
}

// Error logs error messages.
func Error(v ...any) {
	logger.SetPrefix("[ERROR] ")
	logger.Println(v...)
}

// Fatal logs a fatal error and terminates the application.
func Fatal(v ...any) {
	logger.SetPrefix("[FATAL] ")
	logger.Fatal(v...)
}
