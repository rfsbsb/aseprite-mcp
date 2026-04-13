// Package tools contains all MCP tool handler implementations.
package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/rfsbsb/aseprite-mcp/executor"
	"github.com/rfsbsb/aseprite-mcp/lua"
)

// RegisterCompositeTools registers all sprite composition and utility tools.
func RegisterCompositeTools(register func(mcp.Tool, func(context.Context, mcp.CallToolRequest) (*mcp.CallToolResult, error)), exec *executor.Executor) {
	register(
		mcp.NewTool("duplicate_layer",
			mcp.WithDescription("Duplicate a layer (with all its frame cels) as a new layer. Useful for creating variations or non-destructive editing workflows."),
			mcp.WithString("file_path", mcp.Required(), mcp.Description("Absolute path to the sprite file")),
			mcp.WithString("layer", mcp.Required(), mcp.Description("Source layer name to duplicate")),
			mcp.WithString("new_name", mcp.Description("Name for the duplicate layer (default: source name + \" copy\")")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return handleDuplicateLayer(exec, req)
		},
	)

	register(
		mcp.NewTool("paste_region",
			mcp.WithDescription("Paste pixels from a JSON file (same format as get_pixels_region output) at an offset position on a layer. Use with get_pixels_region to copy regions between sprites."),
			mcp.WithString("file_path", mcp.Required(), mcp.Description("Absolute path to the sprite file")),
			mcp.WithString("pixels_file", mcp.Required(), mcp.Description("Absolute path to a JSON file with array of {x,y,r,g,b,a} objects")),
			mcp.WithNumber("offset_x", mcp.Description("X offset added to each pixel's x coordinate (default 0)")),
			mcp.WithNumber("offset_y", mcp.Description("Y offset added to each pixel's y coordinate (default 0)")),
			mcp.WithString("layer", mcp.Description("Target layer name (default: first layer)")),
			mcp.WithNumber("frame", mcp.Description("Frame index 1-based (default: 1)")),
			mcp.WithBoolean("skip_transparent", mcp.Description("Skip pixels with a=0 (default true)")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return handlePasteRegion(exec, req)
		},
	)

	register(
		mcp.NewTool("set_frame_durations",
			mcp.WithDescription("Set the display duration (in milliseconds) for a range of frames at once. Use to quickly set animation timing across multiple frames."),
			mcp.WithString("file_path", mcp.Required(), mcp.Description("Absolute path to the sprite file")),
			mcp.WithNumber("duration_ms", mcp.Required(), mcp.Description("Duration in milliseconds for each frame in the range")),
			mcp.WithNumber("from_frame", mcp.Description("First frame 1-based inclusive (default 1)")),
			mcp.WithNumber("to_frame", mcp.Description("Last frame 1-based inclusive; -1 means last frame (default -1)")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return handleSetFrameDurations(exec, req)
		},
	)

	register(
		mcp.NewTool("set_layer_name",
			mcp.WithDescription("Rename a layer. Useful for organizing layer hierarchy before exporting."),
			mcp.WithString("file_path", mcp.Required(), mcp.Description("Absolute path to the sprite file")),
			mcp.WithString("layer", mcp.Required(), mcp.Description("Current layer name")),
			mcp.WithString("new_name", mcp.Required(), mcp.Description("New layer name")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return handleSetLayerName(exec, req)
		},
	)

	register(
		mcp.NewTool("trim_sprite",
			mcp.WithDescription("Auto-crop the sprite canvas to the bounding box of all non-transparent pixels, removing empty transparent borders."),
			mcp.WithString("file_path", mcp.Required(), mcp.Description("Absolute path to the sprite file")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return handleTrimSprite(exec, req)
		},
	)
}

func handleDuplicateLayer(exec *executor.Executor, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	filePath, err := requireString(req, "file_path")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	layerName, err := requireString(req, "layer")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	newName := optString(req, "new_name", layerName+" copy")

	b := lua.NewBuilder()
	b.OpenSprite("spr", filePath)
	b.Line(`if not spr then error("cannot open sprite") end`)
	b.Line(`local srcLayer = nil`)
	b.Linef(`for _, __l in ipairs(spr.layers) do if __l.name == "%s" then srcLayer = __l break end end`, lua.EscapeLua(layerName))
	b.Line(`if not srcLayer then error("layer not found") end`)
	b.Line(`app.sprite = spr`)
	b.Line(`app.layer = srcLayer`)
	b.BeginTransaction("duplicate layer")
	b.Line(`app.command.DuplicateLayer()`)
	b.Linef(`app.layer.name = "%s"`, lua.EscapeLua(newName))
	b.EndTransaction()
	b.SaveAs("spr", filePath)
	b.Close("spr")

	if _, execErr := exec.RunScript(b.Build()); execErr != nil {
		return mcp.NewToolResultError(execErr.Error()), nil
	}

	return mcp.NewToolResultText(fmt.Sprintf("Layer '%s' duplicated as '%s' in %s", layerName, newName, filePath)), nil
}

func handlePasteRegion(exec *executor.Executor, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	filePath, err := requireString(req, "file_path")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	pixelsFile, err := requireString(req, "pixels_file")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	raw, readErr := os.ReadFile(pixelsFile)
	if readErr != nil {
		return mcp.NewToolResultError(fmt.Sprintf("failed to read pixels file: %v", readErr)), nil
	}

	var rawPixels []map[string]interface{}
	if jsonErr := json.Unmarshal(raw, &rawPixels); jsonErr != nil {
		return mcp.NewToolResultError(fmt.Sprintf("invalid pixels JSON: %v", jsonErr)), nil
	}

	offsetX := optInt(req, "offset_x", 0)
	offsetY := optInt(req, "offset_y", 0)
	layerName := optString(req, "layer", "")
	frame := optInt(req, "frame", 1)
	skipTransparent := optBool(req, "skip_transparent", true)

	pixels := make([]map[string]int, 0, len(rawPixels))
	for _, p := range rawPixels {
		a := clampColor(int(getFloat(p, "a", 255)))
		if skipTransparent && a == 0 {
			continue
		}
		pixels = append(pixels, map[string]int{
			"x": int(getFloat(p, "x", 0)) + offsetX,
			"y": int(getFloat(p, "y", 0)) + offsetY,
			"r": clampColor(int(getFloat(p, "r", 0))),
			"g": clampColor(int(getFloat(p, "g", 0))),
			"b": clampColor(int(getFloat(p, "b", 0))),
			"a": a,
		})
	}

	script := buildDrawPixelsScript(filePath, layerName, frame, pixels)
	if _, execErr := exec.RunScript(script); execErr != nil {
		return mcp.NewToolResultError(execErr.Error()), nil
	}

	return mcp.NewToolResultText(fmt.Sprintf("Pasted %d pixels at offset (%d,%d) on %s", len(pixels), offsetX, offsetY, filePath)), nil
}

func handleSetFrameDurations(exec *executor.Executor, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	filePath, err := requireString(req, "file_path")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	durationMs, err := requireInt(req, "duration_ms")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	fromFrame := optInt(req, "from_frame", 1)
	toFrame := optInt(req, "to_frame", -1)

	b := lua.NewBuilder()
	b.OpenSprite("spr", filePath)
	b.Line(`if not spr then error("cannot open sprite") end`)
	b.BeginTransaction("set frame durations")
	b.Linef(`local last = %d`, toFrame)
	b.Line(`if last == -1 or last > #spr.frames then last = #spr.frames end`)
	b.Linef(`for i = %d, last do`, fromFrame)
	b.Linef(`  spr.frames[i].duration = %d`, durationMs)
	b.Line(`end`)
	b.EndTransaction()
	b.SaveAs("spr", filePath)
	b.Close("spr")

	if _, execErr := exec.RunScript(b.Build()); execErr != nil {
		return mcp.NewToolResultError(execErr.Error()), nil
	}

	toLabel := fmt.Sprintf("%d", toFrame)
	if toFrame == -1 {
		toLabel = "last"
	}

	return mcp.NewToolResultText(fmt.Sprintf(
		"Set %dms duration for frames %d-%s on %s",
		durationMs, fromFrame, toLabel, filePath,
	)), nil
}

func handleSetLayerName(exec *executor.Executor, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	filePath, err := requireString(req, "file_path")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	currentName, err := requireString(req, "layer")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	newName, err := requireString(req, "new_name")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	b := lua.NewBuilder()
	b.OpenSprite("spr", filePath)
	b.Line(`if not spr then error("cannot open sprite") end`)
	b.Line(`local layer = nil`)
	b.Linef(`for _, __l in ipairs(spr.layers) do if __l.name == "%s" then layer = __l break end end`, lua.EscapeLua(currentName))
	b.Line(`if not layer then error("layer not found") end`)
	b.BeginTransaction("rename layer")
	b.Linef(`layer.name = "%s"`, lua.EscapeLua(newName))
	b.EndTransaction()
	b.SaveAs("spr", filePath)
	b.Close("spr")

	if _, execErr := exec.RunScript(b.Build()); execErr != nil {
		return mcp.NewToolResultError(execErr.Error()), nil
	}

	return mcp.NewToolResultText(fmt.Sprintf("Layer renamed '%s' → '%s' in %s", currentName, newName, filePath)), nil
}

func handleTrimSprite(exec *executor.Executor, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	filePath, err := requireString(req, "file_path")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	scriptTemplate := fmt.Sprintf(`
local spr = app.open("%s")
if not spr then error("cannot open sprite") end
local minX, minY = math.huge, math.huge
local maxX, maxY = -1, -1
for _, layer in ipairs(spr.layers) do
  for _, frame in ipairs(spr.frames) do
    local cel = layer:cel(frame.frameNumber)
    if cel then
      local img = cel.image
      local pos = cel.position
      for py = 0, img.height-1 do
        for px = 0, img.width-1 do
          local pv = img:getPixel(px, py)
          if app.pixelColor.rgbaA(pv) > 0 then
            local ax = px + pos.x
            local ay = py + pos.y
            if ax < minX then minX = ax end
            if ay < minY then minY = ay end
            if ax > maxX then maxX = ax end
            if ay > maxY then maxY = ay end
          end
        end
      end
    end
  end
end
local result = {}
if maxX >= 0 then
  local w = maxX - minX + 1
  local h = maxY - minY + 1
  spr:crop(minX, minY, w, h)
  spr:save()
  result = {trimmed=true, x=minX, y=minY, width=w, height=h}
else
  result = {trimmed=false}
end
spr:close()
local __f = io.open("{{RESULT_FILE}}", "w")
if __f then __f:write(json.encode(result)) __f:close() end
`, lua.EscapeLua(filePath))

	var result struct {
		Trimmed bool `json:"trimmed"`
		X       int  `json:"x"`
		Y       int  `json:"y"`
		Width   int  `json:"width"`
		Height  int  `json:"height"`
	}
	if err := exec.RunScriptWithResult(scriptTemplate, &result); err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	if !result.Trimmed {
		return mcp.NewToolResultText("Sprite is fully transparent, no trim applied"), nil
	}

	return mcp.NewToolResultText(fmt.Sprintf(
		"Sprite trimmed to %dx%d at (%d,%d)",
		result.Width, result.Height, result.X, result.Y,
	)), nil
}
