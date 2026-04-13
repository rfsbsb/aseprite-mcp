// Aseprite MCP Server — a Model Context Protocol server that exposes
// Aseprite's pixel art capabilities to AI assistants such as Claude.
//
// All operations run Aseprite in headless batch mode via:
//
//	aseprite --batch --script <lua_script>
//
// Communication with MCP clients uses the stdio transport, which is the
// standard for local MCP servers configured via claude_desktop_config.json.
//
// # Environment Variables
//
//   - ASEPRITE_PATH: path to the Aseprite binary (default: "aseprite")
//
// # Usage
//
//	aseprite-mcp                   # binary must be in PATH or ASEPRITE_PATH set
//	ASEPRITE_PATH=/path/to/aseprite aseprite-mcp
package main

import (
	"context"
	"log"
	"os"

	mcpserver "github.com/mark3labs/mcp-go/server"
	"github.com/rfsbsb/aseprite-mcp/config"
	"github.com/rfsbsb/aseprite-mcp/server"
)

func main() {
	// Log to stderr only — stdout is reserved for the MCP stdio transport.
	log.SetOutput(os.Stderr)
	log.SetFlags(log.LstdFlags | log.Lshortfile)

	cfg := config.Load()
	log.Printf("starting aseprite-mcp (aseprite binary: %s)", cfg.AsepritePath)

	s := server.New(cfg)

	stdio := mcpserver.NewStdioServer(s)
	if err := stdio.Listen(context.Background(), os.Stdin, os.Stdout); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
