package gomcp

import (
	"errors"

	"gopkg.hlmpn.dev/pkg/go-mcp/internal/mcp"
)

func SendToolsListChangedNotification() error {
	err := mcp.SendToolsListChangedNotification()
	if err != nil {
		return errors.Join(err, errors.New("failed to send tools/list_changed notification"))
	}
	return nil
}

func SendPromptsListChangedNotification() error {
	err := mcp.SendPromptsListChangedNotification()
	if err != nil {
		return errors.Join(err, errors.New("failed to send prompts/list_changed notification"))
	}
	return nil
}
