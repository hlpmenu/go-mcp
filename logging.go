package gomcp

import (
	"go-mcp/internal/mcplog"
	"log"
	"os"
)

var ShouldLog bool = false

func LogPrintf(format string, v ...interface{}) {
	if ShouldLog {
		mcplog.Printf(format, v...)
	}
}

func InitLogging(dst string) error {
	if dst == "" {
		return ErrEmptyLogFilePath
	}
	logFile, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err == nil {
		log.SetOutput(logFile)
		mcplog.EnableLogging()
		defer logFile.Close()
	}
	return nil
}
