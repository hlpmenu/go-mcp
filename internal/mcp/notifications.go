package mcp

import (
	"encoding/json"
	"errors"
	"strings"

	jsonrpc "gopkg.hlmpn.dev/pkg/go-mcp/internal/json_rpc"
	"gopkg.hlmpn.dev/pkg/go-mcp/internal/mcplog"
	"gopkg.hlmpn.dev/pkg/go-mcp/internal/stdio"
)

// Notification parameter types
type CancelledParams struct {
	RequestID string `json:"requestId"`
	Reason    string `json:"reason,omitempty"`
}

type ProgressParams struct {
	ProgressToken string `json:"progressToken"`
	Progress      int    `json:"progress"`
	Total         int    `json:"total,omitempty"`
}

func handleNotification(params json.RawMessage, method string) error {
	method = strings.TrimPrefix(method, "notifications/")
	switch method {
	case "initialized":
		err := handleNotificationInitialized(params)
		if err != nil {
			mcplog.Printf("Error handling initialized notification: %v", err)
		}
	case "cancelled":
		err := handleNotificationCancelled(params)
		if err != nil {
			mcplog.Printf("Error handling cancelled notification: %v", err)
		}
	case "progress":
		err := handleNotificationProgress(params)
		if err != nil {
			mcplog.Printf("Error handling progress notification: %v", err)
		}
	default:
		mcplog.Printf("Unknown notification method requested: %s", method)
		return errors.New("unknown notification method requested: " + method)
	}
	return nil

}

func handleNotificationInitialized(_ json.RawMessage) error {
	mcplog.Printf("Client initialized notification received")
	return nil
}

func handleNotificationCancelled(params json.RawMessage) error {
	var cancelledParams CancelledParams
	if err := json.Unmarshal(params, &cancelledParams); err != nil {
		return errors.New("failed to unmarshal cancelled notification params Error: " + err.Error())
	}
	mcplog.Printf("Received cancellation for request %s: %s", cancelledParams.RequestID, cancelledParams.Reason)
	// TODO: Implement actual cancellation logic here
	return nil
}

func handleNotificationProgress(params json.RawMessage) error {
	var progressParams ProgressParams
	if err := json.Unmarshal(params, &progressParams); err != nil {
		return errors.New("failed to unmarshal progress notification params Error: " + err.Error())
	}
	mcplog.Printf("Received progress update: %d/%d for token %s", progressParams.Progress, progressParams.Total, progressParams.ProgressToken)
	return nil
}

// SendToolsListChangedNotification sends tools/list_changed notification
func SendToolsListChangedNotification() error {
	notification := jsonrpc.NewJSONRPCNotification("notifications/tools/list_changed", nil)
	if err := stdio.Encode(notification); err != nil {
		return errors.New("failed to send tools/list_changed notification Error: " + err.Error())
	}
	return nil
}

// SendPromptsListChangedNotification sends prompts/list_changed notification
func SendPromptsListChangedNotification() error {
	notification := jsonrpc.NewJSONRPCNotification("notifications/prompts/list_changed", nil)
	err := stdio.Encode(notification)
	if err != nil {
		return errors.New("failed to send prompts/list_changed notification Error: " + err.Error())
	}
	return nil
}
