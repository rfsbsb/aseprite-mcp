// Package server wires up the MCP server, registers all tools, and starts
// listening on stdio for MCP client connections.
package server

import (
	"context"

	"github.com/mark3labs/mcp-go/mcp"
	mcpserver "github.com/mark3labs/mcp-go/server"
	"github.com/rfsbsb/aseprite-mcp/config"
	"github.com/rfsbsb/aseprite-mcp/executor"
	"github.com/rfsbsb/aseprite-mcp/tools"
)

// New creates and configures the MCP server with all Aseprite tools registered.
// The returned MCPServer must be wrapped in a StdioServer to communicate over stdio.
func New(cfg *config.Config) *mcpserver.MCPServer {
	exec := executor.New(cfg.AsepritePath)

	s := mcpserver.NewMCPServer(
		"aseprite-mcp",
		"1.0.0",
		mcpserver.WithToolCapabilities(true),
	)

	// registerFn is a convenience adapter so tool packages don't need to import
	// the mcp-go server package directly.
	registerFn := func(tool mcp.Tool, handler func(context.Context, mcp.CallToolRequest) (*mcp.CallToolResult, error)) {
		s.AddTool(tool, handler)
	}

	tools.RegisterSpriteTools(registerFn, exec)
	tools.RegisterLayerTools(registerFn, exec)
	tools.RegisterDrawingTools(registerFn, exec)
	tools.RegisterPaletteTools(registerFn, exec)
	tools.RegisterAnimationTools(registerFn, exec)
	tools.RegisterSelectionTools(registerFn, exec)
	tools.RegisterTransformTools(registerFn, exec)
	tools.RegisterExportTools(registerFn, exec)
	tools.RegisterPixelTools(registerFn, exec)
	tools.RegisterGenerateTools(registerFn, exec)
	tools.RegisterCompositeTools(registerFn, exec)

	return s
}
