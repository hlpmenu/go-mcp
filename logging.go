package main

import (
	"log"
	"os"
)

func InitLogging(dst string) error {
	if dst == "" {
		return ErrEmptyLogFilePath
	}
	logFile, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err == nil {
		log.SetOutput(logFile)
		defer logFile.Close()
	}
	return nil
}
