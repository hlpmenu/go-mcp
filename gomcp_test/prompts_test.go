package gomcp_test

import (
	"bufio"
	"encoding/json"
	"log"
	"os"
	"reflect"
	"sync"
	"testing"

	gomcp "gopkg.hlmpn.dev/pkg/go-mcp"
)

func init() {
	os.Setenv("GO_TEST", "true")
	// Redirect test output to file since we're overwriting os.Stdout
	os.RemoveAll("/tmp/go-mcp-test.log")
	logFile, _ := os.OpenFile("/tmp/go-mcp-test.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	log.SetOutput(logFile)
}

func TestPrompts(t *testing.T) {
	var expectedJson map[string]any
	var expectedPromptList map[string]any
	var expectedPromptGet map[string]any
	f, err := os.Open("expected_response.json")
	if err != nil {
		log.Fatal("Failed to open expected response file:", err)
	}
	defer f.Close()
	err = json.NewDecoder(f).Decode(&expectedJson)
	if err != nil {
		log.Fatal("Failed to decode expected response file:", err)
	}
	expectedPromptGet = expectedJson["prompt_get_response"].(map[string]any)
	expectedPromptList = expectedJson["prompt_list_response"].(map[string]any)

	// Setup stdin/stdout pipes
	stdoutR, stdoutW, err := os.Pipe()
	if err != nil {
		log.Fatal("Failed to create stdout pipe:", err)
	}

	stdinR, stdinW, err := os.Pipe()
	if err != nil {
		log.Fatal("Failed to create stdin pipe:", err)
	}

	// Redirect BEFORE starting server
	os.Stdout = stdoutW
	os.Stdin = stdinR

	// WaitGroup to prevent server from running until we're ready
	var wg sync.WaitGroup
	wg.Add(1)

	// Start MCP server in goroutine - but it waits for our signal
	go func() {
		wg.Wait() // BLOCK until setup is done
		gomcp.SetServerinfo("test-server", "1.0.0")
		gomcp.RunMCP()
	}()

	// Now signal the server can start
	wg.Done()

	// Create reader for stdout
	reader := bufio.NewReader(stdoutR)

	// Write req1 -> Read response1
	promptListRequest := `{"jsonrpc": "2.0", "id": 1, "method": "prompts/list", "params": {}}` + "\n"
	stdinW.Write([]byte(promptListRequest))

	firstResponseBytes, _ := reader.ReadBytes('\n')

	// Write req2 -> Read response2
	promptGetRequest := `{"jsonrpc": "2.0", "id": 2, "method": "prompts/get", "params": {"name": "test_prompt", "arguments": {}}}` + "\n"
	stdinW.Write([]byte(promptGetRequest))

	secondResponseBytes, _ := reader.ReadBytes('\n')

	// Parse responses directly
	var actualPromptList map[string]any
	json.Unmarshal(firstResponseBytes, &actualPromptList)

	var actualPromptGet map[string]any
	json.Unmarshal(secondResponseBytes, &actualPromptGet)

	// Check prompt list response
	if !reflect.DeepEqual(expectedPromptList, actualPromptList) {
		log.Fatalf("Prompt list mismatch - Expected: %+v, Actual: %+v", expectedPromptList, actualPromptList)
	} else {
		log.Printf("Prompt list match - Expected: %+v, Actual: %+v", expectedPromptList, actualPromptList)
	}

	// Check prompt get response
	if !reflect.DeepEqual(expectedPromptGet, actualPromptGet) {
		log.Fatalf("Prompt get mismatch - Expected: %+v, Actual: %+v", expectedPromptGet, actualPromptGet)
	} else {
		log.Printf("Prompt get match - Expected: %+v, Actual: %+v", expectedPromptGet, actualPromptGet)
	}

	log.Println("Test completed successfully")
}
