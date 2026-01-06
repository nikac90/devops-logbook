package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"

	"github.com/mark3labs/mcp-go/client"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/markonikolic/devops-logbook/internal/mcpclient"
	"github.com/tmc/langchaingo/agents"
	"github.com/tmc/langchaingo/llms/googleai"
	"github.com/tmc/langchaingo/tools"
)

type Agent struct {
	modelName string
}

func New(modelName string) *Agent {
	return &Agent{
		modelName: modelName,
	}
}

func (a *Agent) Name() string {
	return "LangChain Agent"
}

// Run executes the agent loop.
func (a *Agent) Run(ctx context.Context, prompt string) (string, error) {
	llm, err := googleai.New(ctx, googleai.WithAPIKey(os.Getenv("GEMINI_API_KEY")), googleai.WithDefaultModel(a.modelName))
	if err != nil {
		return "", fmt.Errorf("failed to create googleai llm: %w", err)
	}

	// 1. Task MCP (Go)
	// Check if we are in Prod (binary exists) or Dev (use go run)
	taskBin := "./task-mcp"
	var taskCmd string
	var taskArgs []string

	if _, err := os.Stat(taskBin); err == nil {
		// Binary exists -> Prod Mode
		taskCmd = taskBin
		taskArgs = []string{}
		fmt.Println("🚀 Agent starting in PROD mode (using compiled binary)")
	} else {
		// Binary missing -> Dev Mode
		taskCmd = "go"
		taskArgs = []string{"run", "cmd/task-mcp/main.go"}
		fmt.Println("🛠️ Agent starting in DEV mode (using go run)")
	}

	taskClient, taskCleanup, err := mcpclient.StdIOClient(ctx, taskCmd, taskArgs...)
	if err != nil {
		return "", fmt.Errorf("failed to create Task MCP client: %w", err)
	}
	defer taskCleanup()

	// Initialize Task MCP
	initReq := mcp.InitializeRequest{}
	initReq.Params.ProtocolVersion = mcp.LATEST_PROTOCOL_VERSION
	initReq.Params.ClientInfo = mcp.Implementation{
		Name:    "devops-logbook-client",
		Version: "1.0.0",
	}

	_, err = taskClient.Initialize(ctx, initReq)
	if err != nil {
		return "", fmt.Errorf("failed to initialize Task MCP client: %w", err)
	}

	// 2. Filesystem MCP (Node.js)
	var fsClient *client.Client
	var fsCleanup func()

	// Try to connect to FS MCP
	fsClient, fsCleanup, err = mcpclient.StdIOClient(ctx, "npx", "-y", "@modelcontextprotocol/server-filesystem", "/")
	if err != nil {
		log.Printf("Filesystem MCP not available: %v", err)
	} else {
		defer fsCleanup()
		// Initialize FS MCP
		_, err = fsClient.Initialize(ctx, initReq)
		if err != nil {
			log.Printf("Failed to initialize Filesystem MCP: %v", err)
			fsClient = nil
		} else {
			fmt.Println("✅ Connected to Filesystem MCP")
		}
	}

	// 3. Discover Tools
	var agentTools []tools.Tool

	// Task Tools
	if taskToolsResp, err := taskClient.ListTools(ctx, mcp.ListToolsRequest{}); err == nil {
		// Assuming ListTools returns *mcp.ListToolsResult which has Tools field directly?
		// Or maybe it is Result.Tools but Result is typed.
		// Let's try direct access first based on error.
		for _, tool := range taskToolsResp.Tools {
			agentTools = append(agentTools, &MCPTool{client: taskClient, tool: tool})
		}
	} else {
		log.Printf("Failed to list Task tools: %v", err)
	}

	// Filesystem Tools
	if fsClient != nil {
		if fsToolsResp, err := fsClient.ListTools(ctx, mcp.ListToolsRequest{}); err == nil {
			for _, tool := range fsToolsResp.Tools {
				agentTools = append(agentTools, &MCPTool{client: fsClient, tool: tool})
			}
		} else {
			log.Printf("Failed to list Filesystem tools: %v", err)
		}
	}

	// 4. Create Agent
	// Use OneShotAgent which includes an executor loop usually?
	// The constructor returns *Option.
	agent := agents.NewOneShotAgent(llm, agentTools, agents.WithMaxIterations(5))

	// 5. Create Executor
	executor := agents.NewExecutor(agent)

	// 6. Run
	// Executor.Call for single input
	result, err := executor.Call(ctx, map[string]interface{}{
		"input": prompt,
	})
	if err != nil {
		return "", err
	}

	if output, ok := result["output"].(string); ok {
		return output, nil
	}
	return "Agent completed action but returned no output.", nil
}

// MCPTool implements tools.Tool interface
type MCPTool struct {
	client *client.Client
	tool   mcp.Tool
}

func (t *MCPTool) Name() string {
	return t.tool.Name
}

func (t *MCPTool) Description() string {
	return t.tool.Description
}

func (t *MCPTool) Call(ctx context.Context, input string) (string, error) {
	// Parse input
	var args map[string]interface{}
	if err := json.Unmarshal([]byte(input), &args); err != nil {
		// Handle non-JSON input (some models send raw string)
		// For now simple error
		return "", fmt.Errorf("invalid json input: %w", err)
	}

	// Call MCP Tool
	req := mcp.CallToolRequest{}
	req.Params.Name = t.tool.Name
	req.Params.Arguments = args

	res, err := t.client.CallTool(ctx, req)
	if err != nil {
		return "", fmt.Errorf("mcp tool call failed: %w", err)
	}

	// Return output
	// Check Content field directly based on assumption
	for _, content := range res.Content {
		if textContent, ok := mcp.AsTextContent(content); ok {
			return textContent.Text, nil
		}
	}
	return "Tool executed successfully (no text output).", nil
}
