package tools

import (
	"context"
	"fmt"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/rfsbsb/aseprite-mcp/executor"
	"github.com/rfsbsb/aseprite-mcp/lua"
)

// validBlendModes lists all blend modes supported by Aseprite's BlendMode enum.
var validBlendModes = map[string]string{
	"normal":     "NORMAL",
	"multiply":   "MULTIPLY",
	"screen":     "SCREEN",
	"overlay":    "OVERLAY",
	"darken":     "DARKEN",
	"lighten":    "LIGHTEN",
	"colordodge": "COLOR_DODGE",
	"colorburn":  "COLOR_BURN",
	"hardlight":  "HARD_LIGHT",
	"softlight":  "SOFT_LIGHT",
	"difference": "DIFFERENCE",
	"exclusion":  "EXCLUSION",
	"hue":        "HSL_HUE",
	"saturation": "HSL_SATURATION",
	"color":      "HSL_COLOR",
	"luminosity": "HSL_LUMINOSITY",
	"addition":   "ADDITION",
	"subtract":   "SUBTRACT",
	"divide":     "DIVIDE",
}

// RegisterLayerTools registers all layer management tools.
func RegisterLayerTools(register func(mcp.Tool, func(context.Context, mcp.CallToolRequest) (*mcp.CallToolResult, error)), exec *executor.Executor) {
	register(
		mcp.NewTool("add_layer",
			mcp.WithDescription("Add a new layer to a sprite. Layers are stacked on top of existing ones."),
			mcp.WithString("file_path", mcp.Required(), mcp.Description("Absolute path to the sprite file")),
			mcp.WithString("name", mcp.Required(), mcp.Description("Name for the new layer")),
			mcp.WithString("type", mcp.Description("Layer type: normal (default) or group")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return handleAddLayer(exec, req)
		},
	)

	register(
		mcp.NewTool("delete_layer",
			mcp.WithDescription("Delete a layer from a sprite by name."),
			mcp.WithString("file_path", mcp.Required(), mcp.Description("Absolute path to the sprite file")),
			mcp.WithString("name", mcp.Required(), mcp.Description("Name of the layer to delete")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return handleDeleteLayer(exec, req)
		},
	)

	register(
		mcp.NewTool("set_layer_opacity",
			mcp.WithDescription("Set the opacity of a layer (0 = fully transparent, 255 = fully opaque)."),
			mcp.WithString("file_path", mcp.Required(), mcp.Description("Absolute path to the sprite file")),
			mcp.WithString("name", mcp.Required(), mcp.Description("Name of the layer")),
			mcp.WithNumber("opacity", mcp.Required(), mcp.Description("Opacity value 0-255")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return handleSetLayerOpacity(exec, req)
		},
	)

	register(
		mcp.NewTool("set_layer_blend_mode",
			mcp.WithDescription("Set the blend mode of a layer. Available modes: normal, multiply, screen, overlay, darken, lighten, colordodge, colorburn, hardlight, softlight, difference, exclusion, hue, saturation, color, luminosity, addition, subtract, divide."),
			mcp.WithString("file_path", mcp.Required(), mcp.Description("Absolute path to the sprite file")),
			mcp.WithString("name", mcp.Required(), mcp.Description("Name of the layer")),
			mcp.WithString("blend_mode", mcp.Required(), mcp.Description("Blend mode name (e.g. normal, multiply, screen)")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return handleSetLayerBlendMode(exec, req)
		},
	)

	register(
		mcp.NewTool("set_layer_visibility",
			mcp.WithDescription("Show or hide a layer."),
			mcp.WithString("file_path", mcp.Required(), mcp.Description("Absolute path to the sprite file")),
			mcp.WithString("name", mcp.Required(), mcp.Description("Name of the layer")),
			mcp.WithBoolean("visible", mcp.Required(), mcp.Description("true to show, false to hide")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return handleSetLayerVisibility(exec, req)
		},
	)

	register(
		mcp.NewTool("get_layers",
			mcp.WithDescription("List all layers in a sprite with their properties (name, opacity, blend mode, visibility, type)."),
			mcp.WithString("file_path", mcp.Required(), mcp.Description("Absolute path to the sprite file")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return handleGetLayers(exec, req)
		},
	)
}

func handleAddLayer(exec *executor.Executor, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	filePath, err := requireString(req, "file_path")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	name, err := requireString(req, "name")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	layerType := strings.ToLower(optString(req, "type", "normal"))

	b := lua.NewBuilder()
	b.OpenSprite("spr", filePath)
	b.Line(`if not spr then error("failed to open sprite") end`)
	b.BeginTransaction("add layer")
	if layerType == "group" {
		b.Linef(`local layer = spr:newGroup()`)
	} else {
		b.Linef(`local layer = spr:newLayer()`)
	}
	b.Linef(`layer.name = "%s"`, lua.EscapeLua(name))
	b.EndTransaction()
	b.SaveAs("spr", filePath)
	b.Close("spr")

	if _, execErr := exec.RunScript(b.Build()); execErr != nil {
		return mcp.NewToolResultError(execErr.Error()), nil
	}

	return mcp.NewToolResultText(fmt.Sprintf("Layer %q added to %s", name, filePath)), nil
}

func handleDeleteLayer(exec *executor.Executor, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	filePath, err := requireString(req, "file_path")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	name, err := requireString(req, "name")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	b := lua.NewBuilder()
	b.OpenSprite("spr", filePath)
	b.Line(`if not spr then error("failed to open sprite") end`)
	b.Linef(`if #spr.layers <= 1 then error("cannot delete the only layer") end`)
	b.BeginTransaction("delete layer")
	b.Linef(`spr:deleteLayer("%s")`, lua.EscapeLua(name))
	b.EndTransaction()
	b.SaveAs("spr", filePath)
	b.Close("spr")

	if _, execErr := exec.RunScript(b.Build()); execErr != nil {
		return mcp.NewToolResultError(execErr.Error()), nil
	}

	return mcp.NewToolResultText(fmt.Sprintf("Layer %q deleted", name)), nil
}

func handleSetLayerOpacity(exec *executor.Executor, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	filePath, err := requireString(req, "file_path")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	name, err := requireString(req, "name")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	opacity, err := requireInt(req, "opacity")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	opacity = clampColor(opacity)

	b := lua.NewBuilder()
	b.OpenSprite("spr", filePath)
	b.Line(`if not spr then error("failed to open sprite") end`)
	b.Line(`local layer = nil`)
	b.Linef(`for _, __l in ipairs(spr.layers) do if __l.name == "%s" then layer = __l break end end`, lua.EscapeLua(name))
	b.Line(`if not layer then error("layer not found") end`)
	b.BeginTransaction("set layer opacity")
	b.Linef(`layer.opacity = %d`, opacity)
	b.EndTransaction()
	b.SaveAs("spr", filePath)
	b.Close("spr")

	if _, execErr := exec.RunScript(b.Build()); execErr != nil {
		return mcp.NewToolResultError(execErr.Error()), nil
	}

	return mcp.NewToolResultText(fmt.Sprintf("Layer %q opacity set to %d", name, opacity)), nil
}

func handleSetLayerBlendMode(exec *executor.Executor, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	filePath, err := requireString(req, "file_path")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	name, err := requireString(req, "name")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	blendMode, err := requireString(req, "blend_mode")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	enumVal, ok := validBlendModes[strings.ToLower(blendMode)]
	if !ok {
		return mcp.NewToolResultError(fmt.Sprintf("invalid blend_mode %q", blendMode)), nil
	}

	b := lua.NewBuilder()
	b.OpenSprite("spr", filePath)
	b.Line(`if not spr then error("failed to open sprite") end`)
	b.Line(`local layer = nil`)
	b.Linef(`for _, __l in ipairs(spr.layers) do if __l.name == "%s" then layer = __l break end end`, lua.EscapeLua(name))
	b.Line(`if not layer then error("layer not found") end`)
	b.BeginTransaction("set blend mode")
	b.Linef(`layer.blendMode = BlendMode.%s`, enumVal)
	b.EndTransaction()
	b.SaveAs("spr", filePath)
	b.Close("spr")

	if _, execErr := exec.RunScript(b.Build()); execErr != nil {
		return mcp.NewToolResultError(execErr.Error()), nil
	}

	return mcp.NewToolResultText(fmt.Sprintf("Layer %q blend mode set to %s", name, blendMode)), nil
}

func handleSetLayerVisibility(exec *executor.Executor, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	filePath, err := requireString(req, "file_path")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	name, err := requireString(req, "name")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	visible := optBool(req, "visible", true)

	visStr := "true"
	if !visible {
		visStr = "false"
	}

	b := lua.NewBuilder()
	b.OpenSprite("spr", filePath)
	b.Line(`if not spr then error("failed to open sprite") end`)
	b.Line(`local layer = nil`)
	b.Linef(`for _, __l in ipairs(spr.layers) do if __l.name == "%s" then layer = __l break end end`, lua.EscapeLua(name))
	b.Line(`if not layer then error("layer not found") end`)
	b.BeginTransaction("set layer visibility")
	b.Linef(`layer.isVisible = %s`, visStr)
	b.EndTransaction()
	b.SaveAs("spr", filePath)
	b.Close("spr")

	if _, execErr := exec.RunScript(b.Build()); execErr != nil {
		return mcp.NewToolResultError(execErr.Error()), nil
	}

	return mcp.NewToolResultText(fmt.Sprintf("Layer %q visibility set to %v", name, visible)), nil
}

func handleGetLayers(exec *executor.Executor, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	filePath, err := requireString(req, "file_path")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	scriptTemplate := fmt.Sprintf(`
local spr = app.open("%s")
if not spr then error("failed to open sprite") end
local result = { layers = {} }
for i, layer in ipairs(spr.layers) do
  local bm = "normal"
  if layer.blendMode == BlendMode.MULTIPLY then bm = "multiply"
  elseif layer.blendMode == BlendMode.SCREEN then bm = "screen"
  elseif layer.blendMode == BlendMode.OVERLAY then bm = "overlay"
  elseif layer.blendMode == BlendMode.DARKEN then bm = "darken"
  elseif layer.blendMode == BlendMode.LIGHTEN then bm = "lighten"
  end
  table.insert(result.layers, {
    index      = i,
    name       = layer.name,
    opacity    = layer.opacity,
    blend_mode = bm,
    visible    = layer.isVisible,
    is_group   = layer.isGroup,
  })
end
spr:close()
`, lua.EscapeLua(filePath)) + `
local __f = io.open("{{RESULT_FILE}}", "w")
if __f then
  __f:write(json.encode(result))
  __f:close()
end
`

	var data struct {
		Layers []map[string]interface{} `json:"layers"`
	}
	if err := exec.RunScriptWithResult(scriptTemplate, &data); err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	var sb strings.Builder
	for _, l := range data.Layers {
		sb.WriteString(fmt.Sprintf("  [%.0f] %s  opacity=%.0f  blend=%s  visible=%v  group=%v\n",
			l["index"], l["name"], l["opacity"], l["blend_mode"], l["visible"], l["is_group"]))
	}

	return mcp.NewToolResultText(fmt.Sprintf("Layers in %s:\n%s", filePath, sb.String())), nil
}
