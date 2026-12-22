// Command tiny-mcp is a minimal MCP server built only on the Go standard
// library and mcpinstall's public packages. With no arguments it serves one
// tool over stdio; every other argument goes to the mcpinstall CLI.
package main

import (
	"bufio"
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"strings"

	"github.com/phillarmonic/mcpinstall"
	"github.com/phillarmonic/mcpinstall/cli"
)

const version = "0.1.0"

//go:embed guidance/*
var guidanceFS embed.FS

const tinySkill = "---\nname: tiny-mcp-guide\ndescription: Use the tiny-mcp echo tool to repeat text unchanged.\n---\n\n# Tiny MCP\n\nCall the echo tool on the tiny-mcp server when you want text repeated back.\n"

func spec() mcpinstall.Spec {
	return mcpinstall.Spec{
		Name:     "tiny-mcp",
		Command:  "tiny-mcp",
		Program:  "tiny-mcp",
		Marker:   "tiny-mcp",
		Guidance: fs.FS(guidanceFS),
		Skills: []mcpinstall.Skill{{
			Name:    "tiny-mcp-guide",
			Content: tinySkill,
		}},
		Hooks: []mcpinstall.Hook{{
			Event:   mcpinstall.HookSessionStart,
			Command: "tiny-mcp hook --event session-start",
		}},
	}
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		return serve(stdin, stdout, stderr)
	}
	cli.Version = version
	return cli.Run(spec(), args, stdout, stderr)
}

type request struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
}

type response struct {
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
}

type rpcError struct {
	Message string `json:"message"`
	Code    int    `json:"code"`
}

func serve(stdin io.Reader, stdout, stderr io.Writer) int {
	scanner := bufio.NewScanner(stdin)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	encoder := json.NewEncoder(stdout)
	encoder.SetEscapeHTML(false)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var req request
		if err := json.Unmarshal([]byte(line), &req); err != nil {
			if writeErr := writeResponse(encoder, response{
				JSONRPC: "2.0",
				ID:      json.RawMessage("null"),
				Error:   &rpcError{Code: -32700, Message: "parse error"},
			}); writeErr != nil {
				reportError(stderr, writeErr)
				return 1
			}
			continue
		}
		if len(req.ID) == 0 {
			continue
		}
		resp := handle(req)
		if err := writeResponse(encoder, resp); err != nil {
			reportError(stderr, err)
			return 1
		}
	}
	if err := scanner.Err(); err != nil {
		reportError(stderr, err)
		return 1
	}
	return 0
}

func reportError(w io.Writer, err error) {
	_, _ = fmt.Fprintf(w, "tiny-mcp: %v\n", err)
}

func writeResponse(encoder *json.Encoder, resp response) error {
	return encoder.Encode(resp)
}

func handle(req request) response {
	resp := response{JSONRPC: "2.0", ID: req.ID}
	switch req.Method {
	case "initialize":
		resp.Result = initialize(req.Params)
	case "ping":
		resp.Result = map[string]any{}
	case "tools/list":
		resp.Result = map[string]any{"tools": []map[string]any{tool()}}
	case "tools/call":
		result, rpcErr := callTool(req.Params)
		if rpcErr != nil {
			resp.Error = rpcErr
			return resp
		}
		resp.Result = result
	default:
		resp.Error = &rpcError{Code: -32601, Message: "method not found: " + req.Method}
	}
	return resp
}

func initialize(raw json.RawMessage) map[string]any {
	protocolVersion := "2025-11-25"
	var params struct {
		ProtocolVersion string `json:"protocolVersion"`
	}
	if len(raw) > 0 && json.Unmarshal(raw, &params) == nil && params.ProtocolVersion != "" {
		protocolVersion = params.ProtocolVersion
	}
	return map[string]any{
		"protocolVersion": protocolVersion,
		"capabilities": map[string]any{
			"tools": map[string]any{},
		},
		"serverInfo": map[string]any{
			"name":    "tiny-mcp",
			"version": version,
		},
	}
}

func tool() map[string]any {
	return map[string]any{
		"name":        "echo",
		"description": "Return the provided text unchanged.",
		"inputSchema": map[string]any{
			"type": "object",
			"properties": map[string]any{
				"text": map[string]any{
					"type":        "string",
					"description": "Text to echo back.",
				},
			},
			"required":             []string{"text"},
			"additionalProperties": false,
		},
	}
}

func callTool(raw json.RawMessage) (map[string]any, *rpcError) {
	var params struct {
		Arguments map[string]any `json:"arguments"`
		Name      string         `json:"name"`
	}
	if err := json.Unmarshal(raw, &params); err != nil {
		return nil, &rpcError{Code: -32602, Message: "invalid params"}
	}
	if params.Name != "echo" {
		return nil, &rpcError{Code: -32602, Message: fmt.Sprintf("unknown tool %q", params.Name)}
	}
	text, ok := params.Arguments["text"].(string)
	if !ok {
		return nil, &rpcError{Code: -32602, Message: "echo requires a string text argument"}
	}
	return map[string]any{
		"content": []map[string]any{{
			"type": "text",
			"text": text,
		}},
	}, nil
}
