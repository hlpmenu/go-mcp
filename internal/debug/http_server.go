package debug

import (
	"gopkg.hlmpn.dev/pkg/go-mcp/types"
	"net/http"

	"gopkg.hlmpn.dev/pkg/go-mcp/constants"
	"gopkg.hlmpn.dev/pkg/go-mcp/tools"

	"gopkg.hlmpn.dev/pkg/go-logger"
	"gopkg.hlmpn.dev/pkg/jsonres"
)

func RunHttpServer() {
	mux := http.NewServeMux()
	mux.HandleFunc("/list-tools", listTools)

	go func() {
		err := http.ListenAndServe(constants.DefaultDebugHTTPPort, mux)
		if err != nil {
			logger.LogErrorf("Error starting HTTP server: %v", err)
		}
	}()

	select {}
}

func listTools(w http.ResponseWriter, r *http.Request) {

	tools := tools.GetMCPTools()

	response := types.ToolList{
		Tools: tools,
	}

	jsonres.MarshalAndServe(response, 200, w)

}
