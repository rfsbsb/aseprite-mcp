package tools

import (
	"context"
	"fmt"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/rfsbsb/aseprite-mcp/executor"
	"github.com/rfsbsb/aseprite-mcp/lua"
)

// RegisterExportTools registers all sprite export tools.
func RegisterExportTools(register func(mcp.Tool, func(context.Context, mcp.CallToolRequest) (*mcp.CallToolResult, error)), exec *executor.Executor) {
	register(
		mcp.NewTool("export_png",
			mcp.WithDescription("Export a sprite (or a specific frame) as a PNG file."),
			mcp.WithString("file_path", mcp.Required(), mcp.Description("Absolute path to the source sprite file")),
			mcp.WithString("output_path", mcp.Required(), mcp.Description("Absolute path for the output PNG file")),
			mcp.WithNumber("frame", mcp.Description("Frame index to export 1-based (default: exports all frames as separate files)")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return handleExportPNG(exec, req)
		},
	)

	register(
		mcp.NewTool("export_gif",
			mcp.WithDescription("Export an animated sprite as a GIF file. Preserves frame durations and animation tags."),
			mcp.WithString("file_path", mcp.Required(), mcp.Description("Absolute path to the source sprite file")),
			mcp.WithString("output_path", mcp.Required(), mcp.Description("Absolute path for the output GIF file")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return handleExportGIF(exec, req)
		},
	)

	register(
		mcp.NewTool("export_spritesheet",
			mcp.WithDescription("Export a sprite sheet image containing all frames laid out in a grid. Useful for game engines."),
			mcp.WithString("file_path", mcp.Required(), mcp.Description("Absolute path to the source sprite file")),
			mcp.WithString("output_path", mcp.Required(), mcp.Description("Absolute path for the output PNG spritesheet")),
			mcp.WithString("layout", mcp.Description("Sheet layout: horizontal (default), vertical, or packed")),
			mcp.WithNumber("columns", mcp.Description("Number of columns for grid layout (default: number of frames)")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return handleExportSpritesheet(exec, req)
		},
	)

	register(
		mcp.NewTool("export_layer_as_png",
			mcp.WithDescription("Export a specific layer as a PNG. Other layers are hidden during export."),
			mcp.WithString("file_path", mcp.Required(), mcp.Description("Absolute path to the source sprite file")),
			mcp.WithString("output_path", mcp.Required(), mcp.Description("Absolute path for the output PNG")),
			mcp.WithString("layer", mcp.Required(), mcp.Description("Name of the layer to export")),
			mcp.WithNumber("frame", mcp.Description("Frame index 1-based (default: 1)")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return handleExportLayerAsPNG(exec, req)
		},
	)
}

func handleExportPNG(exec *executor.Executor, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	filePath, err := requireString(req, "file_path")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	outputPath, err := requireString(req, "output_path")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	frame := optInt(req, "frame", 0)

	b := lua.NewBuilder()
	b.OpenSprite("spr", filePath)
	b.Line(`if not spr then error("failed to open sprite") end`)

	if frame > 0 {
		// Export a specific frame
		b.Linef(`local frameObj = spr.frames[%d]`, frame)
		b.Line(`if not frameObj then error("frame not found") end`)
		b.Line(`local img = Image(spr.spec)`)
		b.Linef(`img:drawSprite(spr, %d)`, frame)
		b.Linef(`img:saveAs("%s")`, lua.EscapeLua(outputPath))
	} else {
		// Export all frames — Aseprite will append frame numbers to the filename
		b.Linef(`spr:saveCopyAs("%s")`, lua.EscapeLua(outputPath))
	}

	b.Close("spr")

	if _, execErr := exec.RunScript(b.Build()); execErr != nil {
		return mcp.NewToolResultError(execErr.Error()), nil
	}

	if frame > 0 {
		return mcp.NewToolResultText(fmt.Sprintf("Frame %d exported to %s", frame, outputPath)), nil
	}
	return mcp.NewToolResultText(fmt.Sprintf("Sprite exported to %s", outputPath)), nil
}

func handleExportGIF(exec *executor.Executor, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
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
	b.Linef(`spr:saveCopyAs("%s")`, lua.EscapeLua(outputPath))
	b.Close("spr")

	if _, execErr := exec.RunScript(b.Build()); execErr != nil {
		return mcp.NewToolResultError(execErr.Error()), nil
	}

	return mcp.NewToolResultText(fmt.Sprintf("Sprite exported as GIF: %s", outputPath)), nil
}

func handleExportSpritesheet(exec *executor.Executor, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	filePath, err := requireString(req, "file_path")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	outputPath, err := requireString(req, "output_path")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	layout := strings.ToLower(optString(req, "layout", "horizontal"))
	columns := optInt(req, "columns", 0)

	var sheetType string
	switch layout {
	case "vertical":
		sheetType = "SpriteSheetType.COLUMNS"
	case "packed":
		sheetType = "SpriteSheetType.PACKED"
	default:
		sheetType = "SpriteSheetType.ROWS"
	}

	b := lua.NewBuilder()
	b.OpenSprite("spr", filePath)
	b.Line(`if not spr then error("failed to open sprite") end`)
	b.Line(`app.sprite = spr`)

	if columns > 0 {
		b.Linef(`app.command.ExportSpriteSheet{type=%s, columns=%d, filename="%s", openGenerated=false}`,
			sheetType, columns, lua.EscapeLua(outputPath))
	} else {
		b.Linef(`app.command.ExportSpriteSheet{type=%s, filename="%s", openGenerated=false}`,
			sheetType, lua.EscapeLua(outputPath))
	}

	b.Close("spr")

	if _, execErr := exec.RunScript(b.Build()); execErr != nil {
		return mcp.NewToolResultError(execErr.Error()), nil
	}

	return mcp.NewToolResultText(fmt.Sprintf("Spritesheet exported (%s layout): %s", layout, outputPath)), nil
}

func handleExportLayerAsPNG(exec *executor.Executor, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	filePath, err := requireString(req, "file_path")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	outputPath, err := requireString(req, "output_path")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	layerName, err := requireString(req, "layer")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	frame := optInt(req, "frame", 1)

	b := lua.NewBuilder()
	b.OpenSprite("spr", filePath)
	b.Line(`if not spr then error("failed to open sprite") end`)
	b.Line(`local targetLayer = nil`)
	b.Linef(`for _, __l in ipairs(spr.layers) do if __l.name == "%s" then targetLayer = __l break end end`, lua.EscapeLua(layerName))
	b.Line(`if not targetLayer then error("layer not found") end`)
	// Hide all layers except the target
	b.Line(`for _, l in ipairs(spr.layers) do l.isVisible = false end`)
	b.Line(`targetLayer.isVisible = true`)
	b.Line(`local img = Image(spr.spec)`)
	b.Linef(`img:drawSprite(spr, %d)`, frame)
	b.Linef(`img:saveAs("%s")`, lua.EscapeLua(outputPath))
	b.Close("spr")

	if _, execErr := exec.RunScript(b.Build()); execErr != nil {
		return mcp.NewToolResultError(execErr.Error()), nil
	}

	return mcp.NewToolResultText(fmt.Sprintf("Layer %q (frame %d) exported to %s", layerName, frame, outputPath)), nil
}
