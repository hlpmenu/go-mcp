package types

import "encoding/json"

type ToolFunc func(args json.RawMessage, workspaceDir string) (json.RawMessage, error)

type toolResponseObject struct {
	Result any `json:"result"`
}

func NewJSONToolResponse(result any) json.RawMessage {

	res := &toolResponseObject{
		Result: result,
	}

	resultJSON, err := json.Marshal(res)
	if err != nil {
		return nil
	}
	return json.RawMessage(resultJSON)
}
func AsRawJSON(input string) json.RawMessage {
	return json.RawMessage(input)
}
