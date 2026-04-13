package tools

import (
	"context"
	"fmt"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/rfsbsb/aseprite-mcp/executor"
	"github.com/rfsbsb/aseprite-mcp/lua"
)

// maxPixelReadRegion caps how many pixels can be read in a single call to
// avoid generating responses too large for the MCP client.
const maxPixelReadRegion = 4096

// RegisterPixelTools registers all pixel inspection/read tools.
func RegisterPixelTools(register func(mcp.Tool, func(context.Context, mcp.CallToolRequest) (*mcp.CallToolResult, error)), exec *executor.Executor) {
	register(
		mcp.NewTool("get_pixel",
			mcp.WithDescription("Get the RGBA color of a single pixel at (x, y) in a sprite layer."),
			mcp.WithString("file_path", mcp.Required(), mcp.Description("Absolute path to the sprite file")),
			mcp.WithNumber("x", mcp.Required(), mcp.Description("X coordinate (0-based)")),
			mcp.WithNumber("y", mcp.Required(), mcp.Description("Y coordinate (0-based)")),
			mcp.WithString("layer", mcp.Description("Layer name (default: first layer)")),
			mcp.WithNumber("frame", mcp.Description("Frame index 1-based (default: 1)")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return handleGetPixel(exec, req)
		},
	)

	register(
		mcp.NewTool("get_pixels_region",
			mcp.WithDescription(fmt.Sprintf("Read all pixels in a rectangular region. Returns an array of {x,y,r,g,b,a} objects. Maximum region: %d pixels.", maxPixelReadRegion)),
			mcp.WithString("file_path", mcp.Required(), mcp.Description("Absolute path to the sprite file")),
			mcp.WithNumber("x", mcp.Required(), mcp.Description("Region X origin (0-based)")),
			mcp.WithNumber("y", mcp.Required(), mcp.Description("Region Y origin (0-based)")),
			mcp.WithNumber("width", mcp.Required(), mcp.Description("Region width")),
			mcp.WithNumber("height", mcp.Required(), mcp.Description("Region height")),
			mcp.WithString("layer", mcp.Description("Layer name (default: first layer)")),
			mcp.WithNumber("frame", mcp.Description("Frame index 1-based (default: 1)")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return handleGetPixelsRegion(exec, req)
		},
	)
}

func handleGetPixel(exec *executor.Executor, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	filePath, err := requireString(req, "file_path")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	x, _ := requireInt(req, "x")
	y, _ := requireInt(req, "y")
	layerName := optString(req, "layer", "")
	frame := optInt(req, "frame", 1)

	layerLine := `local layer = spr.layers[1]`
	if layerName != "" {
		layerLine = fmt.Sprintf("local layer = nil\nfor _, __l in ipairs(spr.layers) do if __l.name == \"%s\" then layer = __l break end end", lua.EscapeLua(layerName))
	}

	scriptTemplate := fmt.Sprintf(`
local spr = app.open("%s")
if not spr then error("failed to open sprite") end
%s
if not layer then error("layer not found") end
local cel = layer:cel(%d)
local result = {x=%d, y=%d, r=0, g=0, b=0, a=0}
if cel then
  local pv = cel.image:getPixel(%d - cel.position.x, %d - cel.position.y)
  result.r = app.pixelColor.rgbaR(pv)
  result.g = app.pixelColor.rgbaG(pv)
  result.b = app.pixelColor.rgbaB(pv)
  result.a = app.pixelColor.rgbaA(pv)
end
spr:close()
`, lua.EscapeLua(filePath), layerLine, frame, x, y, x, y) + `
local __f = io.open("{{RESULT_FILE}}", "w")
if __f then __f:write(json.encode(result)) __f:close() end
`

	var pixel map[string]interface{}
	if err := exec.RunScriptWithResult(scriptTemplate, &pixel); err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	return mcp.NewToolResultText(fmt.Sprintf("Pixel at (%d,%d): rgba(%.0f,%.0f,%.0f,%.0f)",
		x, y, pixel["r"], pixel["g"], pixel["b"], pixel["a"])), nil
}

func handleGetPixelsRegion(exec *executor.Executor, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	filePath, err := requireString(req, "file_path")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	x, _ := requireInt(req, "x")
	y, _ := requireInt(req, "y")
	w, _ := requireInt(req, "width")
	h, _ := requireInt(req, "height")

	if w <= 0 || h <= 0 {
		return mcp.NewToolResultError("width and height must be > 0"), nil
	}
	if w*h > maxPixelReadRegion {
		return mcp.NewToolResultError(fmt.Sprintf("region too large (%d pixels); max is %d", w*h, maxPixelReadRegion)), nil
	}

	layerName := optString(req, "layer", "")
	frame := optInt(req, "frame", 1)

	layerLine := `local layer = spr.layers[1]`
	if layerName != "" {
		layerLine = fmt.Sprintf("local layer = nil\nfor _, __l in ipairs(spr.layers) do if __l.name == \"%s\" then layer = __l break end end", lua.EscapeLua(layerName))
	}

	scriptTemplate := fmt.Sprintf(`
local spr = app.open("%s")
if not spr then error("failed to open sprite") end
%s
if not layer then error("layer not found") end
local cel = layer:cel(%d)
local result = { pixels = {} }
for py = %d, %d do
  for px = %d, %d do
    local r, g, b, a = 0, 0, 0, 0
    if cel then
      local lx = px - cel.position.x
      local ly = py - cel.position.y
      if lx >= 0 and ly >= 0 and lx < cel.image.width and ly < cel.image.height then
        local pv = cel.image:getPixel(lx, ly)
        r = app.pixelColor.rgbaR(pv)
        g = app.pixelColor.rgbaG(pv)
        b = app.pixelColor.rgbaB(pv)
        a = app.pixelColor.rgbaA(pv)
      end
    end
    table.insert(result.pixels, {x=px, y=py, r=r, g=g, b=b, a=a})
  end
end
spr:close()
`, lua.EscapeLua(filePath), layerLine, frame,
		y, y+h-1, x, x+w-1) + `
local __f = io.open("{{RESULT_FILE}}", "w")
if __f then __f:write(json.encode(result)) __f:close() end
`

	var data struct {
		Pixels []map[string]interface{} `json:"pixels"`
	}
	if err := exec.RunScriptWithResult(scriptTemplate, &data); err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Region (%d,%d) %dx%d — %d pixels:\n", x, y, w, h, len(data.Pixels)))
	for _, p := range data.Pixels {
		sb.WriteString(fmt.Sprintf("  (%.0f,%.0f) rgba(%.0f,%.0f,%.0f,%.0f)\n",
			p["x"], p["y"], p["r"], p["g"], p["b"], p["a"]))
	}

	return mcp.NewToolResultText(sb.String()), nil
}
