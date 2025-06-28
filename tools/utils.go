package tools

import "encoding/json"

func DecodeParams[T any](input json.RawMessage) (T, error) {
	var params T
	err := json.Unmarshal(input, &params)
	if err != nil {
		return params, err
	}
	return params, nil
}
