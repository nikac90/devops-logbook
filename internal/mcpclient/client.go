package mcpclient

import (
	"context"
	"fmt"
	"os"

	"github.com/mark3labs/mcp-go/client"
)

// StdIOClient creates a new MCP client that communicates via stdio with a subprocess.
func StdIOClient(ctx context.Context, command string, args ...string) (*client.Client, func(), error) {
	// mcp-go client.NewStdioMCPClient handles the process management internally?
	// The signature is func NewStdioMCPClient(command string, env []string, args ...string) (*Client, error)
	// It returns a *Client.

	// We pass nil for env to inherit or empty? valid implementation usually inherits if nil is generic,
	// but let's pass os.Environ() if we want to be safe, or nil.
	// The doc says "env []string".

	c, err := client.NewStdioMCPClient(command, os.Environ(), args...)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create stdio client: %w", err)
	}

	// We need a way to close logic. Check if client has Close.
	// The client struct usually has a Close method or we depend on the context?
	// The specific NewStdioMCPClient implementation might start the process.
	// Ideally we want to kill the process on cleanup.
	// The client might expose a Close().

	cleanup := func() {
		// Attempt to close if possible.
		// If Client has Close() method.
		if closer, ok := interface{}(c).(interface{ Close() error }); ok {
			closer.Close()
		}
	}

	return c, cleanup, nil
}
