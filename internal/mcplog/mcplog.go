package mcplog

import "log"

var ShouldLog bool = false

func Printf(format string, v ...interface{}) {
	if ShouldLog {
		log.Printf(format, v...)
	}
}

func EnableLogging() {
	ShouldLog = true
}
