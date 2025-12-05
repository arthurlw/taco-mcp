package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// TODO: Update this path to the actual location of the Taco CLI binary
// eventually, we want to use the lib instead of calling the binary
const tacoBinaryPath = "path/to/taco"

var projectsDir string

func init() {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		projectsDir = "/tmp/taco-projects"
	} else {
		projectsDir = filepath.Join(homeDir, "taco-projects")
	}
}

func main() {
	if err := os.MkdirAll(projectsDir, 0755); err != nil {
		fmt.Fprintf(os.Stderr, "Warning: could not create projects directory: %v\n", err)
	}

	s := mcp.NewServer(&mcp.Implementation{
		Name:    "taco-mcp",
		Version: "0.1.0",
	}, &mcp.ServerOptions{})

	tacoInitHandler := func(ctx context.Context, request *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		var args map[string]interface{}
		if err := json.Unmarshal(request.Params.Arguments, &args); err != nil {
			return &mcp.CallToolResult{
				Content: []mcp.Content{
					&mcp.TextContent{
						Text: fmt.Sprintf("Error parsing arguments: %v", err),
					},
				},
				IsError: true,
			}, nil
		}

		projectName, ok := args["name"].(string)
		if !ok {
			return &mcp.CallToolResult{
				Content: []mcp.Content{
					&mcp.TextContent{
						Text: "Error: 'name' argument is required",
					},
				},
				IsError: true,
			}, nil
		}

		cmdArgs := []string{"init", projectName}

		if frontend, ok := args["frontend"].(string); ok && frontend != "" {
			cmdArgs = append(cmdArgs, "--frontend", frontend)
		}
		if backend, ok := args["backend"].(string); ok && backend != "" {
			cmdArgs = append(cmdArgs, "--backend", backend)
		}
		if database, ok := args["database"].(string); ok && database != "" {
			cmdArgs = append(cmdArgs, "--database", database)
		}
		if auth, ok := args["auth"].(string); ok && auth != "" {
			cmdArgs = append(cmdArgs, "--auth", auth)
		}

		cmd := exec.Command(tacoBinaryPath, cmdArgs...)

		cmd.Dir = projectsDir

		output, err := cmd.CombinedOutput()
		if err != nil {
			return &mcp.CallToolResult{
				Content: []mcp.Content{
					&mcp.TextContent{
						Text: fmt.Sprintf("Taco CLI failed: %s\nOutput: %s", err, string(output)),
					},
				},
				IsError: true,
			}, nil
		}

		fullPath := filepath.Join(projectsDir, projectName)

		return &mcp.CallToolResult{
			Content: []mcp.Content{
				&mcp.TextContent{
					Text: fmt.Sprintf("Success! Project created at: %s\n\nCLI Output:\n%s", fullPath, string(output)),
				},
			},
		}, nil
	}

	tool := mcp.Tool{
		Name:        "taco_init",
		Description: "Scaffolds a new full-stack project using the Taco CLI. Supports NextJS, Express, MongoDB, and Firebase.",
		InputSchema: json.RawMessage(`{
			"type": "object",
			"properties": {
				"name": {
					"type": "string",
					"description": "The name of the project to create"
				},
				"frontend": {
					"type": "string",
					"enum": ["NextJS", "None"],
					"description": "Frontend stack selection"
				},
				"backend": {
					"type": "string",
					"enum": ["Express", "None"],
					"description": "Backend stack selection"
				},
				"database": {
					"type": "string",
					"enum": ["MongoDB", "None"],
					"description": "Database stack selection"
				},
				"auth": {
					"type": "string",
					"enum": ["Firebase", "None"],
					"description": "Authentication stack selection"
				}
			},
			"required": ["name"]
		}`),
	}

	s.AddTool(&tool, tacoInitHandler)

	if err := s.Run(context.Background(), &mcp.StdioTransport{}); err != nil {
		fmt.Fprintf(os.Stderr, "Server error: %v\n", err)
		os.Exit(1)
	}
}
