package meta

import (
	"gopkg.hlmpn.dev/pkg/go-mcp/internal/mcplog"
	"gopkg.hlmpn.dev/pkg/go-mcp/internal/prompts"
	"gopkg.hlmpn.dev/pkg/go-mcp/types"
)

type PromptMeta struct {
	types.Prompt
	Handler types.PromptFunc
}

func (meta *PromptMeta) Register() {
	switch {
	case meta.Handler == nil:
		mcplog.Printf("Error registering prompt %s: no handler provided", meta.Name)
		return
	case meta.Name == "":
		mcplog.Printf("Error registering prompt %s: no name provided", meta.Name)
		return
	}

	prompts.AddHandler(meta.Name, meta.Handler)
	prompts.AppendDefintion(&meta.Prompt)

}
