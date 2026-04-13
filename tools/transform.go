package tools

import (
	"context"
	"fmt"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/rfsbsb/aseprite-mcp/executor"
	"github.com/rfsbsb/aseprite-mcp/lua"
)

// RegisterTransformTools registers all sprite transformation tools.
func RegisterTransformTools(register func(mcp.Tool, func(context.Context, mcp.CallToolRequest) (*mcp.CallToolResult, error)), exec *executor.Executor) {
	register(
		mcp.NewTool("flip_sprite",
			mcp.WithDescription("Flip the entire sprite horizontally or vertically."),
			mcp.WithString("file_path", mcp.Required(), mcp.Description("Absolute path to the sprite file")),
			mcp.WithString("direction", mcp.Required(), mcp.Description("Flip direction: horizontal or vertical")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return handleFlipSprite(exec, req)
		},
	)

	register(
		mcp.NewTool("rotate_sprite",
			mcp.WithDescription("Rotate the entire sprite by 90, 180, or 270 degrees clockwise."),
			mcp.WithString("file_path", mcp.Required(), mcp.Description("Absolute path to the sprite file")),
			mcp.WithNumber("degrees", mcp.Required(), mcp.Description("Rotation: 90, 180, or 270")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return handleRotateSprite(exec, req)
		},
	)

	register(
		mcp.NewTool("scale_sprite",
			mcp.WithDescription("Scale the sprite to new dimensions. Uses nearest-neighbor for pixel art fidelity."),
			mcp.WithString("file_path", mcp.Required(), mcp.Description("Absolute path to the sprite file")),
			mcp.WithNumber("width", mcp.Required(), mcp.Description("Target width in pixels")),
			mcp.WithNumber("height", mcp.Required(), mcp.Description("Target height in pixels")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return handleScaleSprite(exec, req)
		},
	)
}

func handleFlipSprite(exec *executor.Executor, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	filePath, err := requireString(req, "file_path")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	direction := strings.ToLower(optString(req, "direction", "horizontal"))

	var flipType string
	switch direction {
	case "horizontal":
		flipType = "FlipType.HORIZONTAL"
	case "vertical":
		flipType = "FlipType.VERTICAL"
	default:
		return mcp.NewToolResultError(fmt.Sprintf("invalid direction %q; must be horizontal or vertical", direction)), nil
	}

	b := lua.NewBuilder()
	b.OpenSprite("spr", filePath)
	b.Line(`if not spr then error("failed to open sprite") end`)
	b.Line(`app.sprite = spr`)
	b.BeginTransaction("flip sprite")
	// Flip every cel image
	b.Linef(`for _, cel in ipairs(spr.cels) do cel.image:flip(%s) end`, flipType)
	b.EndTransaction()
	b.SaveAs("spr", filePath)
	b.Close("spr")

	if _, execErr := exec.RunScript(b.Build()); execErr != nil {
		return mcp.NewToolResultError(execErr.Error()), nil
	}

	return mcp.NewToolResultText(fmt.Sprintf("Sprite flipped %s", direction)), nil
}

func handleRotateSprite(exec *executor.Executor, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	filePath, err := requireString(req, "file_path")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	degrees, err := requireInt(req, "degrees")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	if degrees != 90 && degrees != 180 && degrees != 270 {
		return mcp.NewToolResultError("degrees must be 90, 180, or 270"), nil
	}

	b := lua.NewBuilder()
	b.OpenSprite("spr", filePath)
	b.Line(`if not spr then error("failed to open sprite") end`)
	b.Line(`app.sprite = spr`)
	b.BeginTransaction("rotate sprite")
	b.Linef(`app.command.Rotate{angle=%d, rotateCanvas=true}`, degrees)
	b.EndTransaction()
	b.SaveAs("spr", filePath)
	b.Close("spr")

	if _, execErr := exec.RunScript(b.Build()); execErr != nil {
		return mcp.NewToolResultError(execErr.Error()), nil
	}

	return mcp.NewToolResultText(fmt.Sprintf("Sprite rotated %d degrees", degrees)), nil
}

func handleScaleSprite(exec *executor.Executor, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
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
	if width <= 0 || height <= 0 {
		return mcp.NewToolResultError("width and height must be greater than 0"), nil
	}

	b := lua.NewBuilder()
	b.OpenSprite("spr", filePath)
	b.Line(`if not spr then error("failed to open sprite") end`)
	b.Line(`app.sprite = spr`)
	b.BeginTransaction("scale sprite")
	// Use nearest-neighbor to preserve pixel art crispness
	b.Linef(`app.command.SpriteSize{width=%d,height=%d,scaleX=0,scaleY=0,lockRatio=false,method="nearest"}`, width, height)
	b.EndTransaction()
	b.SaveAs("spr", filePath)
	b.Close("spr")

	if _, execErr := exec.RunScript(b.Build()); execErr != nil {
		return mcp.NewToolResultError(execErr.Error()), nil
	}

	return mcp.NewToolResultText(fmt.Sprintf("Sprite scaled to %dx%d (nearest neighbor)", width, height)), nil
}
