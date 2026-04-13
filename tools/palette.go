package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/rfsbsb/aseprite-mcp/executor"
	"github.com/rfsbsb/aseprite-mcp/lua"
)

// RegisterPaletteTools registers all color palette management tools.
func RegisterPaletteTools(register func(mcp.Tool, func(context.Context, mcp.CallToolRequest) (*mcp.CallToolResult, error)), exec *executor.Executor) {
	register(
		mcp.NewTool("get_palette",
			mcp.WithDescription("Get all colors in a sprite's palette. Returns index, r, g, b, a for each entry."),
			mcp.WithString("file_path", mcp.Required(), mcp.Description("Absolute path to the sprite file")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return handleGetPalette(exec, req)
		},
	)

	register(
		mcp.NewTool("set_palette_color",
			mcp.WithDescription("Set a single palette entry by index with an RGBA color."),
			mcp.WithString("file_path", mcp.Required(), mcp.Description("Absolute path to the sprite file")),
			mcp.WithNumber("index", mcp.Required(), mcp.Description("Palette index (0-based)")),
			mcp.WithNumber("r", mcp.Required(), mcp.Description("Red 0-255")),
			mcp.WithNumber("g", mcp.Required(), mcp.Description("Green 0-255")),
			mcp.WithNumber("b", mcp.Required(), mcp.Description("Blue 0-255")),
			mcp.WithNumber("a", mcp.Description("Alpha 0-255 (default 255)")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return handleSetPaletteColor(exec, req)
		},
	)

	register(
		mcp.NewTool("set_palette",
			mcp.WithDescription("Replace the entire palette with a new set of colors. Each color is {r, g, b, a}."),
			mcp.WithString("file_path", mcp.Required(), mcp.Description("Absolute path to the sprite file")),
			mcp.WithString("colors", mcp.Required(), mcp.Description(`JSON array of color objects: [{"r":255,"g":0,"b":0,"a":255}, ...]`)),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return handleSetPalette(exec, req)
		},
	)

	register(
		mcp.NewTool("load_palette",
			mcp.WithDescription("Load a palette from an external file (.ase, .aseprite, .gpl, .png, etc.) and apply it to the sprite."),
			mcp.WithString("file_path", mcp.Required(), mcp.Description("Absolute path to the sprite file")),
			mcp.WithString("palette_path", mcp.Required(), mcp.Description("Absolute path to the palette file")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return handleLoadPalette(exec, req)
		},
	)
}

func handleGetPalette(exec *executor.Executor, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	filePath, err := requireString(req, "file_path")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	scriptTemplate := fmt.Sprintf(`
local spr = app.open("%s")
if not spr then error("failed to open sprite") end
local pal = spr.palettes[1]
local result = { colors = {} }
for i = 0, #pal - 1 do
  local c = pal:getColor(i)
  table.insert(result.colors, {index=i, r=c.red, g=c.green, b=c.blue, a=c.alpha})
end
spr:close()
`, lua.EscapeLua(filePath)) + `
local __f = io.open("{{RESULT_FILE}}", "w")
if __f then __f:write(json.encode(result)) __f:close() end
`

	var data struct {
		Colors []map[string]interface{} `json:"colors"`
	}
	if err := exec.RunScriptWithResult(scriptTemplate, &data); err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	var sb strings.Builder
	for _, c := range data.Colors {
		sb.WriteString(fmt.Sprintf("  [%.0f] rgba(%.0f,%.0f,%.0f,%.0f)\n",
			c["index"], c["r"], c["g"], c["b"], c["a"]))
	}

	return mcp.NewToolResultText(fmt.Sprintf("Palette (%d colors):\n%s", len(data.Colors), sb.String())), nil
}

func handleSetPaletteColor(exec *executor.Executor, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	filePath, err := requireString(req, "file_path")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	index, err := requireInt(req, "index")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	r := clampColor(optInt(req, "r", 0))
	g := clampColor(optInt(req, "g", 0))
	bv := clampColor(optInt(req, "b", 0))
	a := clampColor(optInt(req, "a", 255))

	b := lua.NewBuilder()
	b.OpenSprite("spr", filePath)
	b.Line(`if not spr then error("failed to open sprite") end`)
	b.BeginTransaction("set palette color")
	b.Line(`local pal = spr.palettes[1]`)
	b.Linef(`pal:setColor(%d, %s)`, index, lua.ColorRGBA(r, g, bv, a))
	b.EndTransaction()
	b.SaveAs("spr", filePath)
	b.Close("spr")

	if _, execErr := exec.RunScript(b.Build()); execErr != nil {
		return mcp.NewToolResultError(execErr.Error()), nil
	}

	return mcp.NewToolResultText(fmt.Sprintf("Palette index %d set to rgba(%d,%d,%d,%d)", index, r, g, bv, a)), nil
}

func handleSetPalette(exec *executor.Executor, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	filePath, err := requireString(req, "file_path")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	colorsJSON, err := requireString(req, "colors")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	var colors []map[string]interface{}
	if jsonErr := json.Unmarshal([]byte(colorsJSON), &colors); jsonErr != nil {
		return mcp.NewToolResultError(fmt.Sprintf("invalid colors JSON: %v", jsonErr)), nil
	}

	b := lua.NewBuilder()
	b.OpenSprite("spr", filePath)
	b.Line(`if not spr then error("failed to open sprite") end`)
	b.BeginTransaction("set palette")
	b.Linef(`local pal = Palette(%d)`, len(colors))
	for i, c := range colors {
		r := clampColor(int(getFloat(c, "r", 0)))
		g := clampColor(int(getFloat(c, "g", 0)))
		bv := clampColor(int(getFloat(c, "b", 0)))
		a := clampColor(int(getFloat(c, "a", 255)))
		b.Linef(`pal:setColor(%d, %s)`, i, lua.ColorRGBA(r, g, bv, a))
	}
	b.Line(`spr:setPalette(pal)`)
	b.EndTransaction()
	b.SaveAs("spr", filePath)
	b.Close("spr")

	if _, execErr := exec.RunScript(b.Build()); execErr != nil {
		return mcp.NewToolResultError(execErr.Error()), nil
	}

	return mcp.NewToolResultText(fmt.Sprintf("Palette updated with %d colors", len(colors))), nil
}

func handleLoadPalette(exec *executor.Executor, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	filePath, err := requireString(req, "file_path")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	palettePath, err := requireString(req, "palette_path")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	b := lua.NewBuilder()
	b.OpenSprite("spr", filePath)
	b.Line(`if not spr then error("failed to open sprite") end`)
	b.BeginTransaction("load palette")
	b.Linef(`spr:loadPalette("%s")`, lua.EscapeLua(palettePath))
	b.EndTransaction()
	b.SaveAs("spr", filePath)
	b.Close("spr")

	if _, execErr := exec.RunScript(b.Build()); execErr != nil {
		return mcp.NewToolResultError(execErr.Error()), nil
	}

	return mcp.NewToolResultText(fmt.Sprintf("Palette loaded from %s", palettePath)), nil
}
