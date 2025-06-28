package main

import "errors"

// Logging errors
var (
	ErrEmptyLogFilePath = errors.New("empty log file path")
)
