package tools

import (
	"encoding/json"
	"errors"
)

func DecodeParams[T any](input json.RawMessage) (T, error) {
	var params T
	err := json.Unmarshal(input, &params)
	if err != nil {
		return params, errors.New("error decoding params")
	}
	return params, nil
}
