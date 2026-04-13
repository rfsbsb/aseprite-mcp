// Package tools contains all MCP tool handler implementations.
// Each file in this package groups related tools by domain.
package tools

import (
	"context"
	"fmt"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/rfsbsb/aseprite-mcp/executor"
	"github.com/rfsbsb/aseprite-mcp/lua"
)

// RegisterSpriteTools registers all sprite/canvas management tools onto the
// MCP server via the provided registration function.
func RegisterSpriteTools(register func(mcp.Tool, func(context.Context, mcp.CallToolRequest) (*mcp.CallToolResult, error)), exec *executor.Executor) {
	register(
		mcp.NewTool("create_sprite",
			mcp.WithDescription("Create a new Aseprite sprite with the given dimensions and color mode. Returns the path of the saved file."),
			mcp.WithNumber("width", mcp.Required(), mcp.Description("Sprite width in pixels (must be > 0)")),
			mcp.WithNumber("height", mcp.Required(), mcp.Description("Sprite height in pixels (must be > 0)")),
			mcp.WithString("color_mode", mcp.Description("Color mode: rgb (default), grayscale, or indexed")),
			mcp.WithString("output_path", mcp.Required(), mcp.Description("Absolute path where the .aseprite file will be saved")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return handleCreateSprite(exec, req)
		},
	)

	register(
		mcp.NewTool("open_sprite",
			mcp.WithDescription("Open an existing sprite or image file in Aseprite. Supported formats: .aseprite, .ase, .png, .gif, .jpg, .bmp."),
			mcp.WithString("file_path", mcp.Required(), mcp.Description("Absolute path to the sprite/image file to open")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return handleOpenSprite(exec, req)
		},
	)

	register(
		mcp.NewTool("save_sprite",
			mcp.WithDescription("Save an open sprite back to its current file path, or to a new path."),
			mcp.WithString("file_path", mcp.Required(), mcp.Description("Absolute path to the sprite file to save")),
			mcp.WithString("output_path", mcp.Description("New path to save to (optional; if omitted, saves in place)")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return handleSaveSprite(exec, req)
		},
	)

	register(
		mcp.NewTool("save_sprite_copy",
			mcp.WithDescription("Export a copy of the sprite to a different file without changing the sprite's associated filename. Useful for exporting PNG/GIF previews."),
			mcp.WithString("file_path", mcp.Required(), mcp.Description("Absolute path to the source sprite file")),
			mcp.WithString("output_path", mcp.Required(), mcp.Description("Absolute path for the exported copy")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return handleSaveSpriteCopy(exec, req)
		},
	)

	register(
		mcp.NewTool("get_sprite_info",
			mcp.WithDescription("Return metadata about a sprite: dimensions, color mode, layer count, frame count, and filename."),
			mcp.WithString("file_path", mcp.Required(), mcp.Description("Absolute path to the sprite file")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return handleGetSpriteInfo(exec, req)
		},
	)

	register(
		mcp.NewTool("resize_sprite",
			mcp.WithDescription("Resize a sprite canvas to new dimensions. This stretches/shrinks all content."),
			mcp.WithString("file_path", mcp.Required(), mcp.Description("Absolute path to the sprite file")),
			mcp.WithNumber("width", mcp.Required(), mcp.Description("New width in pixels")),
			mcp.WithNumber("height", mcp.Required(), mcp.Description("New height in pixels")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return handleResizeSprite(exec, req)
		},
	)

	register(
		mcp.NewTool("crop_sprite",
			mcp.WithDescription("Crop a sprite to a rectangular region."),
			mcp.WithString("file_path", mcp.Required(), mcp.Description("Absolute path to the sprite file")),
			mcp.WithNumber("x", mcp.Required(), mcp.Description("X origin of the crop rectangle")),
			mcp.WithNumber("y", mcp.Required(), mcp.Description("Y origin of the crop rectangle")),
			mcp.WithNumber("width", mcp.Required(), mcp.Description("Width of the crop rectangle")),
			mcp.WithNumber("height", mcp.Required(), mcp.Description("Height of the crop rectangle")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return handleCropSprite(exec, req)
		},
	)

	register(
		mcp.NewTool("flatten_layers",
			mcp.WithDescription("Merge all layers of a sprite into a single layer. This operation is destructive."),
			mcp.WithString("file_path", mcp.Required(), mcp.Description("Absolute path to the sprite file")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return handleFlattenLayers(exec, req)
		},
	)
}

func handleCreateSprite(exec *executor.Executor, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	width, err := requireInt(req, "width")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	height, err := requireInt(req, "height")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	if width <= 0 || height <= 0 {
		return mcp.NewToolResultError("width and height must be greater than 0"), nil
	}

	colorMode := strings.ToUpper(optString(req, "color_mode", "rgb"))
	if !isValidColorMode(colorMode) {
		return mcp.NewToolResultError(fmt.Sprintf("invalid color_mode %q; must be rgb, grayscale, or indexed", colorMode)), nil
	}

	outputPath, err := requireString(req, "output_path")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	b := lua.NewBuilder()
	b.NewSprite("spr", width, height, colorMode)
	b.SaveAs("spr", outputPath)
	b.Close("spr")

	if _, execErr := exec.RunScript(b.Build()); execErr != nil {
		return mcp.NewToolResultError(execErr.Error()), nil
	}

	return mcp.NewToolResultText(fmt.Sprintf("Sprite created: %s (%dx%d, %s)", outputPath, width, height, colorMode)), nil
}

func handleOpenSprite(exec *executor.Executor, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	filePath, err := requireString(req, "file_path")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	// Just verify Aseprite can open it by opening and immediately closing.
	b := lua.NewBuilder()
	b.OpenSprite("spr", filePath)
	b.Line(`if not spr then error("failed to open sprite") end`)
	b.Close("spr")

	if _, execErr := exec.RunScript(b.Build()); execErr != nil {
		return mcp.NewToolResultError(execErr.Error()), nil
	}

	return mcp.NewToolResultText(fmt.Sprintf("Sprite opened successfully: %s", filePath)), nil
}

func handleSaveSprite(exec *executor.Executor, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	filePath, err := requireString(req, "file_path")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	outputPath := optString(req, "output_path", filePath)

	b := lua.NewBuilder()
	b.OpenSprite("spr", filePath)
	b.Line(`if not spr then error("failed to open sprite") end`)
	b.SaveAs("spr", outputPath)
	b.Close("spr")

	if _, execErr := exec.RunScript(b.Build()); execErr != nil {
		return mcp.NewToolResultError(execErr.Error()), nil
	}

	return mcp.NewToolResultText(fmt.Sprintf("Sprite saved to: %s", outputPath)), nil
}

func handleSaveSpriteCopy(exec *executor.Executor, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	filePath, err := requireString(req, "file_path")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	outputPath, err := requireString(req, "output_path")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	b := lua.NewBuilder()
	b.OpenSprite("spr", filePath)
	b.Line(`if not spr then error("failed to open sprite") end`)
	b.SaveCopyAs("spr", outputPath)
	b.Close("spr")

	if _, execErr := exec.RunScript(b.Build()); execErr != nil {
		return mcp.NewToolResultError(execErr.Error()), nil
	}

	return mcp.NewToolResultText(fmt.Sprintf("Sprite copy exported to: %s", outputPath)), nil
}

func handleGetSpriteInfo(exec *executor.Executor, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	filePath, err := requireString(req, "file_path")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	scriptTemplate := fmt.Sprintf(`
local spr = app.open("%s")
if not spr then error("failed to open sprite") end
local cmName = "unknown"
if spr.colorMode == ColorMode.RGB then cmName = "rgb"
elseif spr.colorMode == ColorMode.GRAYSCALE then cmName = "grayscale"
elseif spr.colorMode == ColorMode.INDEXED then cmName = "indexed"
end
local result = {
  filename   = spr.filename,
  width      = spr.width,
  height     = spr.height,
  color_mode = cmName,
  num_layers = #spr.layers,
  num_frames = #spr.frames,
  num_tags   = #spr.tags,
}
spr:close()
`, lua.EscapeLua(filePath))

	scriptTemplate += `
local __f = io.open("{{RESULT_FILE}}", "w")
if __f then
  __f:write(json.encode(result))
  __f:close()
end
`

	var info map[string]interface{}
	if err := exec.RunScriptWithResult(scriptTemplate, &info); err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	return mcp.NewToolResultText(fmt.Sprintf(
		"file: %v\nsize: %.0fx%.0f\ncolor_mode: %v\nlayers: %.0f\nframes: %.0f\ntags: %.0f",
		info["filename"], info["width"], info["height"],
		info["color_mode"], info["num_layers"], info["num_frames"], info["num_tags"],
	)), nil
}

func handleResizeSprite(exec *executor.Executor, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	filePath, err := requireString(req, "file_path")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	width, err := requireInt(req, "width")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	height, err := requireInt(req, "height")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	b := lua.NewBuilder()
	b.OpenSprite("spr", filePath)
	b.Line(`if not spr then error("failed to open sprite") end`)
	b.BeginTransaction("resize sprite")
	b.Linef(`spr:resize(%d, %d)`, width, height)
	b.EndTransaction()
	b.SaveAs("spr", filePath)
	b.Close("spr")

	if _, execErr := exec.RunScript(b.Build()); execErr != nil {
		return mcp.NewToolResultError(execErr.Error()), nil
	}

	return mcp.NewToolResultText(fmt.Sprintf("Sprite resized to %dx%d and saved", width, height)), nil
}

func handleCropSprite(exec *executor.Executor, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	filePath, err := requireString(req, "file_path")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	x, err := requireInt(req, "x")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	y, err := requireInt(req, "y")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	w, err := requireInt(req, "width")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	h, err := requireInt(req, "height")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	b := lua.NewBuilder()
	b.OpenSprite("spr", filePath)
	b.Line(`if not spr then error("failed to open sprite") end`)
	b.BeginTransaction("crop sprite")
	b.Linef(`spr:crop(%d, %d, %d, %d)`, x, y, w, h)
	b.EndTransaction()
	b.SaveAs("spr", filePath)
	b.Close("spr")

	if _, execErr := exec.RunScript(b.Build()); execErr != nil {
		return mcp.NewToolResultError(execErr.Error()), nil
	}

	return mcp.NewToolResultText(fmt.Sprintf("Sprite cropped to (%d,%d) %dx%d and saved", x, y, w, h)), nil
}

func handleFlattenLayers(exec *executor.Executor, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	filePath, err := requireString(req, "file_path")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	b := lua.NewBuilder()
	b.OpenSprite("spr", filePath)
	b.Line(`if not spr then error("failed to open sprite") end`)
	b.BeginTransaction("flatten layers")
	b.Line(`spr:flatten()`)
	b.EndTransaction()
	b.SaveAs("spr", filePath)
	b.Close("spr")

	if _, execErr := exec.RunScript(b.Build()); execErr != nil {
		return mcp.NewToolResultError(execErr.Error()), nil
	}

	return mcp.NewToolResultText("All layers flattened and sprite saved"), nil
}

// --- helpers shared across the tools package ---

// requireString extracts a required string argument from an MCP request.
func requireString(req mcp.CallToolRequest, key string) (string, error) {
	args := req.GetArguments()
	v, ok := args[key]
	if !ok || v == nil {
		return "", fmt.Errorf("missing required argument: %s", key)
	}
	s, ok := v.(string)
	if !ok {
		return "", fmt.Errorf("argument %s must be a string", key)
	}
	if strings.TrimSpace(s) == "" {
		return "", fmt.Errorf("argument %s must not be empty", key)
	}
	return s, nil
}

// requireInt extracts a required integer argument (passed as float64 by JSON).
func requireInt(req mcp.CallToolRequest, key string) (int, error) {
	args := req.GetArguments()
	v, ok := args[key]
	if !ok || v == nil {
		return 0, fmt.Errorf("missing required argument: %s", key)
	}
	f, ok := v.(float64)
	if !ok {
		return 0, fmt.Errorf("argument %s must be a number", key)
	}
	return int(f), nil
}

// optString returns the string value of an optional argument or the fallback.
func optString(req mcp.CallToolRequest, key, fallback string) string {
	args := req.GetArguments()
	v, ok := args[key]
	if !ok || v == nil {
		return fallback
	}
	s, ok := v.(string)
	if !ok || strings.TrimSpace(s) == "" {
		return fallback
	}
	return s
}

// optInt returns the int value of an optional argument or the fallback.
func optInt(req mcp.CallToolRequest, key string, fallback int) int {
	args := req.GetArguments()
	v, ok := args[key]
	if !ok || v == nil {
		return fallback
	}
	f, ok := v.(float64)
	if !ok {
		return fallback
	}
	return int(f)
}

// optBool returns the bool value of an optional argument or the fallback.
func optBool(req mcp.CallToolRequest, key string, fallback bool) bool {
	args := req.GetArguments()
	v, ok := args[key]
	if !ok || v == nil {
		return fallback
	}
	b, ok := v.(bool)
	if !ok {
		return fallback
	}
	return b
}

// isValidColorMode checks if a color mode string is supported by Aseprite.
func isValidColorMode(cm string) bool {
	switch strings.ToUpper(cm) {
	case "RGB", "GRAYSCALE", "INDEXED":
		return true
	}
	return false
}

// clampColor clamps a color channel value to [0, 255].
func clampColor(v int) int {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return v
}
