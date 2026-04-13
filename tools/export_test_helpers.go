package tools

// This file exposes internal helpers for use in package-level tests (_test packages).
// It is compiled into the main tools package (no _test suffix) so that test files
// in the tools_test package can access these without breaking encapsulation in production.

import "github.com/mark3labs/mcp-go/mcp"

// ClampColor exposes the internal clampColor function for testing.
func ClampColor(v int) int { return clampColor(v) }

// IsValidColorMode exposes the internal isValidColorMode function for testing.
func IsValidColorMode(cm string) bool { return isValidColorMode(cm) }

// RequireString exposes the internal requireString helper for testing.
func RequireString(req mcp.CallToolRequest, key string) (string, error) {
	return requireString(req, key)
}

// RequireInt exposes the internal requireInt helper for testing.
func RequireInt(req mcp.CallToolRequest, key string) (int, error) {
	return requireInt(req, key)
}

// OptString exposes the internal optString helper for testing.
func OptString(req mcp.CallToolRequest, key, fallback string) string {
	return optString(req, key, fallback)
}

// OptInt exposes the internal optInt helper for testing.
func OptInt(req mcp.CallToolRequest, key string, fallback int) int {
	return optInt(req, key, fallback)
}

// OptBool exposes the internal optBool helper for testing.
func OptBool(req mcp.CallToolRequest, key string, fallback bool) bool {
	return optBool(req, key, fallback)
}

// Bresenham exposes the internal bresenham line algorithm for testing.
func Bresenham(x0, y0, x1, y1 int) [][2]int { return bresenham(x0, y0, x1, y1) }

// EllipsePixels exposes the internal ellipsePixels algorithm for testing.
func EllipsePixels(bx, by, bw, bh int, filled bool) [][2]int {
	return ellipsePixels(bx, by, bw, bh, filled)
}
