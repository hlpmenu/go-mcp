package env

import (
	"gopkg.hlmpn.dev/pkg/go-mcp/internal/mcplog"
	"log"
	"os"
)

func LogEnv() {
	for _, e := range os.Environ() {
		mcplog.Printf("Env: %s", e)
	}
}

var PWD = getWorkspaceDir()

func getWorkspaceDir() string {
	p := os.Getenv("WORKSPACE_FOLDER_PATHS")
	switch {
	case os.Getenv("GO_TEST") == "true":
		p = os.Getenv("PWD")

	case p == "":
		log.Fatalf("workspace is not defined")
	}
	return p
}
