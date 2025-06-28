package debug

type TestToolParams struct {
	ValidationString string `json:"validation_string" description:"A string to validate the tool call. To trigger a error set it to anything, to trigger success set to 'test'"`
}
