package tools

import (
	"context"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/rfsbsb/aseprite-mcp/executor"
	"github.com/rfsbsb/aseprite-mcp/lua"
)

// RegisterSelectionTools registers all selection and clipboard tools.
func RegisterSelectionTools(register func(mcp.Tool, func(context.Context, mcp.CallToolRequest) (*mcp.CallToolResult, error)), exec *executor.Executor) {
	register(
		mcp.NewTool("select_rectangle",
			mcp.WithDescription("Create a rectangular selection on the sprite."),
			mcp.WithString("file_path", mcp.Required(), mcp.Description("Absolute path to the sprite file")),
			mcp.WithNumber("x", mcp.Required(), mcp.Description("Selection X origin")),
			mcp.WithNumber("y", mcp.Required(), mcp.Description("Selection Y origin")),
			mcp.WithNumber("width", mcp.Required(), mcp.Description("Selection width")),
			mcp.WithNumber("height", mcp.Required(), mcp.Description("Selection height")),
			mcp.WithString("mode", mcp.Description("Selection mode: replace (default), add, subtract, intersect")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return handleSelectRectangle(exec, req)
		},
	)

	register(
		mcp.NewTool("select_all",
			mcp.WithDescription("Select the entire sprite canvas."),
			mcp.WithString("file_path", mcp.Required(), mcp.Description("Absolute path to the sprite file")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return handleSelectAll(exec, req)
		},
	)

	register(
		mcp.NewTool("deselect",
			mcp.WithDescription("Clear the current selection (deselect all)."),
			mcp.WithString("file_path", mcp.Required(), mcp.Description("Absolute path to the sprite file")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return handleDeselect(exec, req)
		},
	)

	register(
		mcp.NewTool("invert_selection",
			mcp.WithDescription("Invert the current selection (selects what was unselected and vice versa)."),
			mcp.WithString("file_path", mcp.Required(), mcp.Description("Absolute path to the sprite file")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return handleInvertSelection(exec, req)
		},
	)

	register(
		mcp.NewTool("fill_selection",
			mcp.WithDescription("Fill the current selection with a solid color on the specified layer."),
			mcp.WithString("file_path", mcp.Required(), mcp.Description("Absolute path to the sprite file")),
			mcp.WithNumber("r", mcp.Required(), mcp.Description("Red 0-255")),
			mcp.WithNumber("g", mcp.Required(), mcp.Description("Green 0-255")),
			mcp.WithNumber("b", mcp.Required(), mcp.Description("Blue 0-255")),
			mcp.WithNumber("a", mcp.Description("Alpha 0-255 (default 255)")),
			mcp.WithString("layer", mcp.Description("Target layer name")),
			mcp.WithNumber("frame", mcp.Description("Frame index 1-based (default: 1)")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return handleFillSelection(exec, req)
		},
	)
}

// selectionModeEnum maps user-friendly mode names to Aseprite SelectionMode enum values.
func selectionModeEnum(mode string) string {
	switch mode {
	case "add":
		return "SelectionMode.ADD"
	case "subtract":
		return "SelectionMode.SUBTRACT"
	case "intersect":
		return "SelectionMode.INTERSECT"
	default:
		return "SelectionMode.REPLACE"
	}
}

func handleSelectRectangle(exec *executor.Executor, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	filePath, err := requireString(req, "file_path")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	x, _ := requireInt(req, "x")
	y, _ := requireInt(req, "y")
	w, _ := requireInt(req, "width")
	h, _ := requireInt(req, "height")
	mode := selectionModeEnum(optString(req, "mode", "replace"))

	b := lua.NewBuilder()
	b.OpenSprite("spr", filePath)
	b.Line(`if not spr then error("failed to open sprite") end`)
	b.Line(`app.sprite = spr`)
	b.BeginTransaction("select rectangle")
	b.Linef(`spr.selection:select(Rectangle(%d,%d,%d,%d), %s)`, x, y, w, h, mode)
	b.EndTransaction()
	b.SaveAs("spr", filePath)
	b.Close("spr")

	if _, execErr := exec.RunScript(b.Build()); execErr != nil {
		return mcp.NewToolResultError(execErr.Error()), nil
	}

	return mcp.NewToolResultText(fmt.Sprintf("Rectangle selection created at (%d,%d) %dx%d [mode: %s]", x, y, w, h, optString(req, "mode", "replace"))), nil
}

func handleSelectAll(exec *executor.Executor, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	filePath, err := requireString(req, "file_path")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	b := lua.NewBuilder()
	b.OpenSprite("spr", filePath)
	b.Line(`if not spr then error("failed to open sprite") end`)
	b.BeginTransaction("select all")
	b.Line(`spr.selection:selectAll()`)
	b.EndTransaction()
	b.SaveAs("spr", filePath)
	b.Close("spr")

	if _, execErr := exec.RunScript(b.Build()); execErr != nil {
		return mcp.NewToolResultError(execErr.Error()), nil
	}

	return mcp.NewToolResultText("Entire canvas selected"), nil
}

func handleDeselect(exec *executor.Executor, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	filePath, err := requireString(req, "file_path")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	b := lua.NewBuilder()
	b.OpenSprite("spr", filePath)
	b.Line(`if not spr then error("failed to open sprite") end`)
	b.BeginTransaction("deselect")
	b.Line(`spr.selection:deselect()`)
	b.EndTransaction()
	b.SaveAs("spr", filePath)
	b.Close("spr")

	if _, execErr := exec.RunScript(b.Build()); execErr != nil {
		return mcp.NewToolResultError(execErr.Error()), nil
	}

	return mcp.NewToolResultText("Selection cleared"), nil
}

func handleInvertSelection(exec *executor.Executor, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	filePath, err := requireString(req, "file_path")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	b := lua.NewBuilder()
	b.OpenSprite("spr", filePath)
	b.Line(`if not spr then error("failed to open sprite") end`)
	b.Line(`app.sprite = spr`)
	b.BeginTransaction("invert selection")
	b.Line(`app.command.InvertMask()`)
	b.EndTransaction()
	b.SaveAs("spr", filePath)
	b.Close("spr")

	if _, execErr := exec.RunScript(b.Build()); execErr != nil {
		return mcp.NewToolResultError(execErr.Error()), nil
	}

	return mcp.NewToolResultText("Selection inverted"), nil
}

func handleFillSelection(exec *executor.Executor, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	filePath, err := requireString(req, "file_path")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	r := clampColor(optInt(req, "r", 0))
	g := clampColor(optInt(req, "g", 0))
	bv := clampColor(optInt(req, "b", 0))
	a := clampColor(optInt(req, "a", 255))
	layerName := optString(req, "layer", "")
	frame := optInt(req, "frame", 1)

	b := lua.NewBuilder()
	b.OpenSprite("spr", filePath)
	b.Line(`if not spr then error("failed to open sprite") end`)
	if layerName != "" {
		b.Line(`local layer = nil`)
		b.Linef(`for _, __l in ipairs(spr.layers) do if __l.name == "%s" then layer = __l break end end`, lua.EscapeLua(layerName))
		b.Line(`if not layer then error("layer not found") end`)
	} else {
		b.Line(`local layer = spr.layers[1]`)
	}
	b.Linef(`local frameObj = spr.frames[%d]`, frame)
	b.Line(`app.sprite = spr`)
	b.Line(`app.layer = layer`)
	b.Line(`app.frame = frameObj`)
	b.BeginTransaction("fill selection")
	b.Linef(`app.fgColor = %s`, lua.ColorRGBA(r, g, bv, a))
	b.Line(`app.command.Fill()`)
	b.EndTransaction()
	b.SaveAs("spr", filePath)
	b.Close("spr")

	if _, execErr := exec.RunScript(b.Build()); execErr != nil {
		return mcp.NewToolResultError(execErr.Error()), nil
	}

	return mcp.NewToolResultText(fmt.Sprintf("Selection filled with rgba(%d,%d,%d,%d)", r, g, bv, a)), nil
}
