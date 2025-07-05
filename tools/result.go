package tools

import "encoding/json"

type result struct {
	Result any `json:"result"`
}

func NewResult(res any) (json.RawMessage, error) {
	r := &result{
		Result: res,
	}

	return json.Marshal(r)
}

func NewResultWithError(res any, err error) (json.RawMessage, error) {
	result, marshalError := NewResult(res)
	if marshalError != nil {
		return result, marshalError
	}
	return result, err
}

func NewDirectResult(res any) (json.RawMessage, error) {
	return json.Marshal(res)
}
