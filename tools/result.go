package tools

import (
	"encoding/json"

	"errors"
)

type result struct {
	Result any `json:"result"`
}

func NewResult(res any) (json.RawMessage, error) {
	r := &result{
		Result: res,
	}

	b, err := json.Marshal(r)
	if err != nil {
		return nil, errors.New("error marshaling result")
	}
	return json.RawMessage(b), nil
}

func NewResultWithError(res any, err error) (json.RawMessage, error) {
	result, marshalError := NewResult(res)
	if marshalError != nil {
		return result, marshalError
	}
	return result, err
}

func NewDirectResult(res any) (json.RawMessage, error) {
	b, err := json.Marshal(res)
	if err != nil {
		return nil, errors.New("error marshaling result")
	}
	return json.RawMessage(b), nil
}
