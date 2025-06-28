package gomcp

import (
	"log"
	"os"
)

var ShouldLog bool = false

func LogPrintf(format string, v ...interface{}) {
	if ShouldLog {
		log.Printf(format, v...)
	}
}

func InitLogging(dst string) error {
	if dst == "" {
		return ErrEmptyLogFilePath
	}
	logFile, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err == nil {
		log.SetOutput(logFile)
		ShouldLog = true
		defer logFile.Close()
	}
	return nil
}
