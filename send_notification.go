package gomcp

import (
	"encoding/json"
	"errors"
	"os"

	"gopkg.hlmpn.dev/pkg/go-mcp/internal/mcp"
)

func SendToolsListChangedNotification() error {
	enc := json.NewEncoder(os.Stdout)
	err := mcp.SendToolsListChangedNotification(enc)
	if err != nil {
		return errors.Join(err, errors.New("failed to send tools/list_changed notification"))
	}
	return nil
}
