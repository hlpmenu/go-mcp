package gomcp_test

import (
	"bufio"
	"bytes"
	"encoding/json"
	"io"
	"log"
	"maps"
	"os"
	"strings"
	"testing"
	"time"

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
	var stdoutBuf bytes.Buffer
	stdoutR, stdoutW, err := os.Pipe()
	if err != nil {
		log.Fatal("Failed to create stdout pipe:", err)
	}
	os.Stdout = stdoutW

	stdinR, stdinW, err := os.Pipe()
	if err != nil {
		log.Fatal("Failed to create stdin pipe:", err)
	}
	os.Stdin = stdinR

	// Start MCP server in goroutine
	go func() {
		gomcp.SetServerinfo("test-server", "1.0.0")
		gomcp.RunMCP()
	}()

	// Capture stdout in goroutine
	outputDone := make(chan bool)
	go func() {
		io.Copy(&stdoutBuf, stdoutR)
		outputDone <- true
	}()

	// Give server time to start
	time.Sleep(100 * time.Millisecond)

	// Test 1: prompts/list
	promptListRequest := `{"jsonrpc": "2.0", "id": 1, "method": "prompts/list", "params": {}}` + "\n"
	stdinW.Write([]byte(promptListRequest))
	time.Sleep(300 * time.Millisecond) // Wait for response

	// Capture first response
	firstResponseBytes := make([]byte, stdoutBuf.Len())
	copy(firstResponseBytes, stdoutBuf.Bytes())
	stdoutBuf.Reset()

	// Test 2: prompts/get
	promptGetRequest := `{"jsonrpc": "2.0", "id": 2, "method": "prompts/get", "params": {"name": "code_review", "arguments": {"code": "def hello():\n    print('world')"}}}` + "\n"
	stdinW.Write([]byte(promptGetRequest))
	time.Sleep(300 * time.Millisecond) // Wait for response

	// Capture second response
	secondResponseBytes := make([]byte, stdoutBuf.Len())
	copy(secondResponseBytes, stdoutBuf.Bytes())

	// Close pipes
	stdinW.Close()
	stdoutW.Close()

	// Parse first response
	var actualPromptList map[string]any
	scanner1 := bufio.NewScanner(strings.NewReader(string(firstResponseBytes)))
	for scanner1.Scan() {
		line := scanner1.Text()
		if line != "" {
			if err := json.Unmarshal([]byte(line), &actualPromptList); err == nil {
				break
			}
		}
	}

	// Parse second response
	var actualPromptGet map[string]any
	scanner2 := bufio.NewScanner(strings.NewReader(string(secondResponseBytes)))
	for scanner2.Scan() {
		line := scanner2.Text()
		if line != "" {
			if err := json.Unmarshal([]byte(line), &actualPromptGet); err == nil {
				break
			}
		}
	}

	// Compare using maps.Equal
	if !maps.Equal(expectedPromptList, actualPromptList) {
		log.Printf("Expected: %+v", expectedPromptList)
		log.Printf("Actual: %+v", actualPromptList)
		t.Errorf("Prompt list response mismatch")
	}

	if !maps.Equal(expectedPromptGet, actualPromptGet) {
		log.Printf("Expected: %+v", expectedPromptGet)
		log.Printf("Actual: %+v", actualPromptGet)
		t.Errorf("Prompt get response mismatch")
	}

	log.Println("Test completed successfully")
}
