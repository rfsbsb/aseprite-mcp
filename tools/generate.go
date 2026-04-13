// Package tools contains all MCP tool handler implementations.
package tools

import (
	"context"
	"fmt"
	"math"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/rfsbsb/aseprite-mcp/executor"
	"github.com/rfsbsb/aseprite-mcp/lua"
)

// RegisterGenerateTools registers all procedural generation tools onto the MCP server.
func RegisterGenerateTools(register func(mcp.Tool, func(context.Context, mcp.CallToolRequest) (*mcp.CallToolResult, error)), exec *executor.Executor) {
	register(
		mcp.NewTool("generate_palette",
			mcp.WithDescription("Generate a color palette programmatically (gradient, monochromatic, complementary, analogous, or triadic) and apply it to a sprite. Ideal for setting up color schemes before painting."),
			mcp.WithString("file_path", mcp.Required(), mcp.Description("Absolute path to the sprite file")),
			mcp.WithString("type", mcp.Required(), mcp.Description("Palette type: gradient | monochromatic | complementary | analogous | triadic")),
			mcp.WithNumber("base_r", mcp.Required(), mcp.Description("Base color red channel 0-255")),
			mcp.WithNumber("base_g", mcp.Required(), mcp.Description("Base color green channel 0-255")),
			mcp.WithNumber("base_b", mcp.Required(), mcp.Description("Base color blue channel 0-255")),
			mcp.WithNumber("steps", mcp.Description("Number of colors to generate (default 8, max 32)")),
			mcp.WithBoolean("include_black", mcp.Description("Prepend black at index 0 (default true)")),
			mcp.WithBoolean("include_white", mcp.Description("Append white at last index (default false)")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return handleGeneratePalette(exec, req)
		},
	)

	register(
		mcp.NewTool("draw_gradient",
			mcp.WithDescription("Fill a rectangular region with a linear gradient between two colors. Supports horizontal, vertical, and diagonal directions."),
			mcp.WithString("file_path", mcp.Required(), mcp.Description("Absolute path to the sprite file")),
			mcp.WithNumber("x", mcp.Required(), mcp.Description("Region X origin (0-based)")),
			mcp.WithNumber("y", mcp.Required(), mcp.Description("Region Y origin (0-based)")),
			mcp.WithNumber("width", mcp.Required(), mcp.Description("Region width in pixels")),
			mcp.WithNumber("height", mcp.Required(), mcp.Description("Region height in pixels")),
			mcp.WithNumber("r1", mcp.Required(), mcp.Description("Start color red 0-255")),
			mcp.WithNumber("g1", mcp.Required(), mcp.Description("Start color green 0-255")),
			mcp.WithNumber("b1", mcp.Required(), mcp.Description("Start color blue 0-255")),
			mcp.WithNumber("r2", mcp.Required(), mcp.Description("End color red 0-255")),
			mcp.WithNumber("g2", mcp.Required(), mcp.Description("End color green 0-255")),
			mcp.WithNumber("b2", mcp.Required(), mcp.Description("End color blue 0-255")),
			mcp.WithString("direction", mcp.Description("Gradient direction: horizontal (default) | vertical | diagonal")),
			mcp.WithString("layer", mcp.Description("Target layer name (default: first layer)")),
			mcp.WithNumber("frame", mcp.Description("Frame index 1-based (default: 1)")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return handleDrawGradient(exec, req)
		},
	)

	register(
		mcp.NewTool("stamp_tile",
			mcp.WithDescription("Copy a rectangular tile region from one sprite and stamp (paste) it into another sprite at the specified position. Essential for tileset assembly and composition."),
			mcp.WithString("source_file", mcp.Required(), mcp.Description("Absolute path to the source sprite file")),
			mcp.WithNumber("source_x", mcp.Required(), mcp.Description("Source tile X origin (0-based)")),
			mcp.WithNumber("source_y", mcp.Required(), mcp.Description("Source tile Y origin (0-based)")),
			mcp.WithNumber("tile_width", mcp.Description("Tile width in pixels (default 16)")),
			mcp.WithNumber("tile_height", mcp.Description("Tile height in pixels (default 16)")),
			mcp.WithString("source_layer", mcp.Description("Source layer name (default: first layer)")),
			mcp.WithNumber("source_frame", mcp.Description("Source frame index 1-based (default: 1)")),
			mcp.WithString("dest_file", mcp.Required(), mcp.Description("Absolute path to the destination sprite file")),
			mcp.WithNumber("dest_x", mcp.Required(), mcp.Description("Destination X position (0-based)")),
			mcp.WithNumber("dest_y", mcp.Required(), mcp.Description("Destination Y position (0-based)")),
			mcp.WithString("dest_layer", mcp.Description("Destination layer name (default: first layer)")),
			mcp.WithNumber("dest_frame", mcp.Description("Destination frame index 1-based (default: 1)")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return handleStampTile(exec, req)
		},
	)

	register(
		mcp.NewTool("fill_checkerboard",
			mcp.WithDescription("Fill a rectangular region with a 2-color checkerboard pattern. Useful for transparency backgrounds, tile separators, or debug grids."),
			mcp.WithString("file_path", mcp.Required(), mcp.Description("Absolute path to the sprite file")),
			mcp.WithNumber("x", mcp.Required(), mcp.Description("Region X origin (0-based)")),
			mcp.WithNumber("y", mcp.Required(), mcp.Description("Region Y origin (0-based)")),
			mcp.WithNumber("width", mcp.Required(), mcp.Description("Region width in pixels")),
			mcp.WithNumber("height", mcp.Required(), mcp.Description("Region height in pixels")),
			mcp.WithNumber("r1", mcp.Required(), mcp.Description("Color A red 0-255")),
			mcp.WithNumber("g1", mcp.Required(), mcp.Description("Color A green 0-255")),
			mcp.WithNumber("b1", mcp.Required(), mcp.Description("Color A blue 0-255")),
			mcp.WithNumber("r2", mcp.Required(), mcp.Description("Color B red 0-255")),
			mcp.WithNumber("g2", mcp.Required(), mcp.Description("Color B green 0-255")),
			mcp.WithNumber("b2", mcp.Required(), mcp.Description("Color B blue 0-255")),
			mcp.WithNumber("cell_size", mcp.Description("Size of each checker square in pixels (default 2)")),
			mcp.WithString("layer", mcp.Description("Target layer name (default: first layer)")),
			mcp.WithNumber("frame", mcp.Description("Frame index 1-based (default: 1)")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return handleFillCheckerboard(exec, req)
		},
	)

	register(
		mcp.NewTool("color_replace",
			mcp.WithDescription("Replace all pixels matching a source color (within tolerance) with a target color on a layer. Useful for palette swaps and recoloring sprites."),
			mcp.WithString("file_path", mcp.Required(), mcp.Description("Absolute path to the sprite file")),
			mcp.WithNumber("from_r", mcp.Required(), mcp.Description("Source color red 0-255")),
			mcp.WithNumber("from_g", mcp.Required(), mcp.Description("Source color green 0-255")),
			mcp.WithNumber("from_b", mcp.Required(), mcp.Description("Source color blue 0-255")),
			mcp.WithNumber("to_r", mcp.Required(), mcp.Description("Target color red 0-255")),
			mcp.WithNumber("to_g", mcp.Required(), mcp.Description("Target color green 0-255")),
			mcp.WithNumber("to_b", mcp.Required(), mcp.Description("Target color blue 0-255")),
			mcp.WithNumber("tolerance", mcp.Description("Per-channel tolerance 0-255 (default 0)")),
			mcp.WithString("layer", mcp.Description("Target layer name (default: first layer)")),
			mcp.WithNumber("frame", mcp.Description("Frame index 1-based (default: 1)")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return handleColorReplace(exec, req)
		},
	)

	register(
		mcp.NewTool("outline_layer",
			mcp.WithDescription("Add a 1-pixel outline around all non-transparent pixels on a layer. Great for making sprites stand out on complex backgrounds."),
			mcp.WithString("file_path", mcp.Required(), mcp.Description("Absolute path to the sprite file")),
			mcp.WithNumber("r", mcp.Required(), mcp.Description("Outline color red 0-255")),
			mcp.WithNumber("g", mcp.Required(), mcp.Description("Outline color green 0-255")),
			mcp.WithNumber("b", mcp.Required(), mcp.Description("Outline color blue 0-255")),
			mcp.WithString("layer", mcp.Description("Target layer name (default: first layer)")),
			mcp.WithNumber("frame", mcp.Description("Frame index 1-based (default: 1)")),
			mcp.WithBoolean("diagonal", mcp.Description("Also outline diagonal neighbors (default false)")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return handleOutlineLayer(exec, req)
		},
	)
}

// hsv holds a color in hue-saturation-value space.
// h is in [0,360), s and v are in [0,1].
type hsv struct{ h, s, v float64 }

// rgbToHSV converts an RGB triplet (each 0-255) to HSV.
func rgbToHSV(r, g, b int) hsv {
	rf := float64(r) / 255.0
	gf := float64(g) / 255.0
	bf := float64(b) / 255.0

	maxC := math.Max(rf, math.Max(gf, bf))
	minC := math.Min(rf, math.Min(gf, bf))
	delta := maxC - minC

	var h, s, v float64
	v = maxC

	if maxC == 0 {
		s = 0
	} else {
		s = delta / maxC
	}

	if delta == 0 {
		h = 0
	} else if maxC == rf {
		h = 60 * math.Mod((gf-bf)/delta, 6)
	} else if maxC == gf {
		h = 60 * ((bf-rf)/delta + 2)
	} else {
		h = 60 * ((rf-gf)/delta + 4)
	}

	if h < 0 {
		h += 360
	}

	return hsv{h: h, s: s, v: v}
}

// hsvToRGB converts an HSV color back to an RGB triplet (each 0-255).
func hsvToRGB(c hsv) (int, int, int) {
	h := c.h
	s := c.s
	v := c.v

	if s == 0 {
		vi := clampColor(int(math.Round(v * 255)))
		return vi, vi, vi
	}

	sector := h / 60
	i := math.Floor(sector)
	f := sector - i
	p := v * (1 - s)
	q := v * (1 - s*f)
	t := v * (1 - s*(1-f))

	var rf, gf, bf float64
	switch int(i) % 6 {
	case 0:
		rf, gf, bf = v, t, p
	case 1:
		rf, gf, bf = q, v, p
	case 2:
		rf, gf, bf = p, v, t
	case 3:
		rf, gf, bf = p, q, v
	case 4:
		rf, gf, bf = t, p, v
	default:
		rf, gf, bf = v, p, q
	}

	return clampColor(int(math.Round(rf * 255))),
		clampColor(int(math.Round(gf * 255))),
		clampColor(int(math.Round(bf * 255)))
}

// generatePaletteColors produces the raw color list for the given palette type.
func generatePaletteColors(palType string, baseR, baseG, baseB, steps int) ([][3]int, error) {
	if steps < 1 {
		steps = 1
	}
	if steps > 32 {
		steps = 32
	}

	base := rgbToHSV(baseR, baseG, baseB)
	colors := make([][3]int, 0, steps)

	switch palType {
	case "gradient":
		// Vary V from 0.15 to 1.0, keep H and S.
		for i := 0; i < steps; i++ {
			t := 0.0
			if steps > 1 {
				t = float64(i) / float64(steps-1)
			}
			v := 0.15 + t*(1.0-0.15)
			r, g, b := hsvToRGB(hsv{h: base.h, s: base.s, v: v})
			colors = append(colors, [3]int{r, g, b})
		}

	case "monochromatic":
		// Vary S from 0.15 to 1.0, keep H and V=0.85.
		for i := 0; i < steps; i++ {
			t := 0.0
			if steps > 1 {
				t = float64(i) / float64(steps-1)
			}
			s := 0.15 + t*(1.0-0.15)
			r, g, b := hsvToRGB(hsv{h: base.h, s: s, v: 0.85})
			colors = append(colors, [3]int{r, g, b})
		}

	case "complementary":
		// First half uses base H, second half uses (H+180)%360.
		half := steps / 2
		for i := 0; i < steps; i++ {
			var h float64
			if i < half || (steps%2 == 0 && i < half) {
				h = base.h
			} else {
				h = math.Mod(base.h+180, 360)
			}
			// Distribute evenly across both anchors.
			r, g, b := hsvToRGB(hsv{h: h, s: 0.8, v: 0.85})
			colors = append(colors, [3]int{r, g, b})
		}

	case "analogous":
		// Spread steps evenly from (H-30) to (H+30).
		for i := 0; i < steps; i++ {
			t := 0.0
			if steps > 1 {
				t = float64(i) / float64(steps-1)
			}
			h := math.Mod(base.h-30+t*60+360, 360)
			r, g, b := hsvToRGB(hsv{h: h, s: 0.8, v: 0.85})
			colors = append(colors, [3]int{r, g, b})
		}

	case "triadic":
		// 3 anchors at H, H+120, H+240; round-robin assign steps.
		anchors := [3]float64{
			base.h,
			math.Mod(base.h+120, 360),
			math.Mod(base.h+240, 360),
		}
		for i := 0; i < steps; i++ {
			h := anchors[i%3]
			r, g, b := hsvToRGB(hsv{h: h, s: 0.8, v: 0.85})
			colors = append(colors, [3]int{r, g, b})
		}

	default:
		return nil, fmt.Errorf("unknown palette type %q; must be gradient, monochromatic, complementary, analogous, or triadic", palType)
	}

	return colors, nil
}

func handleGeneratePalette(exec *executor.Executor, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	filePath, err := requireString(req, "file_path")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	palType, err := requireString(req, "type")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	baseR, err := requireInt(req, "base_r")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	baseG, err := requireInt(req, "base_g")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	baseB, err := requireInt(req, "base_b")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	steps := optInt(req, "steps", 8)
	includeBlack := optBool(req, "include_black", true)
	includeWhite := optBool(req, "include_white", false)

	baseR = clampColor(baseR)
	baseG = clampColor(baseG)
	baseB = clampColor(baseB)

	colors, genErr := generatePaletteColors(palType, baseR, baseG, baseB, steps)
	if genErr != nil {
		return mcp.NewToolResultError(genErr.Error()), nil
	}

	// Prepend black and/or append white.
	if includeBlack {
		colors = append([][3]int{{0, 0, 0}}, colors...)
	}
	if includeWhite {
		colors = append(colors, [3]int{255, 255, 255})
	}

	total := len(colors)

	b := lua.NewBuilder()
	b.OpenSprite("spr", filePath)
	b.Line(`if not spr then error("cannot open sprite") end`)
	b.BeginTransaction("generate palette")
	b.Line(`local pal = spr.palettes[1]`)
	b.Linef(`pal:resize(%d)`, total)
	for i, c := range colors {
		b.Linef(`pal:setColor(%d, %s)`, i, lua.ColorRGBA(c[0], c[1], c[2], 255))
	}
	b.EndTransaction()
	b.SaveAs("spr", filePath)
	b.Close("spr")

	if _, execErr := exec.RunScript(b.Build()); execErr != nil {
		return mcp.NewToolResultError(execErr.Error()), nil
	}

	return mcp.NewToolResultText(fmt.Sprintf("Palette generated: %d colors (%s) applied to %s", total, palType, filePath)), nil
}

func handleDrawGradient(exec *executor.Executor, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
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
	if w <= 0 || h <= 0 {
		return mcp.NewToolResultError("width and height must be > 0"), nil
	}

	r1, err := requireInt(req, "r1")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	g1, err := requireInt(req, "g1")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	b1, err := requireInt(req, "b1")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	r2, err := requireInt(req, "r2")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	g2, err := requireInt(req, "g2")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	b2, err := requireInt(req, "b2")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	r1 = clampColor(r1)
	g1 = clampColor(g1)
	b1 = clampColor(b1)
	r2 = clampColor(r2)
	g2 = clampColor(g2)
	b2 = clampColor(b2)

	direction := optString(req, "direction", "horizontal")
	layerName := optString(req, "layer", "")
	frame := optInt(req, "frame", 1)

	pixels := make([]map[string]int, 0, w*h)
	for dy := 0; dy < h; dy++ {
		for dx := 0; dx < w; dx++ {
			var t float64
			switch direction {
			case "vertical":
				if h > 1 {
					t = float64(dy) / float64(h-1)
				}
			case "diagonal":
				tx := 0.0
				ty := 0.0
				if w > 1 {
					tx = float64(dx) / float64(w-1)
				}
				if h > 1 {
					ty = float64(dy) / float64(h-1)
				}
				t = (tx + ty) / 2.0
			default: // horizontal
				if w > 1 {
					t = float64(dx) / float64(w-1)
				}
			}

			pr := clampColor(int(math.Round(float64(r1) + t*float64(r2-r1))))
			pg := clampColor(int(math.Round(float64(g1) + t*float64(g2-g1))))
			pb := clampColor(int(math.Round(float64(b1) + t*float64(b2-b1))))
			pixels = append(pixels, map[string]int{"x": x + dx, "y": y + dy, "r": pr, "g": pg, "b": pb, "a": 255})
		}
	}

	script := buildDrawPixelsScript(filePath, layerName, frame, pixels)
	if _, execErr := exec.RunScript(script); execErr != nil {
		return mcp.NewToolResultError(execErr.Error()), nil
	}

	return mcp.NewToolResultText(fmt.Sprintf("Gradient drawn in region (%d,%d) %dx%d", x, y, w, h)), nil
}

func handleStampTile(exec *executor.Executor, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	srcFile, err := requireString(req, "source_file")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	srcX, err := requireInt(req, "source_x")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	srcY, err := requireInt(req, "source_y")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	tileW := optInt(req, "tile_width", 16)
	tileH := optInt(req, "tile_height", 16)
	srcLayer := optString(req, "source_layer", "")
	srcFrame := optInt(req, "source_frame", 1)
	dstFile, err := requireString(req, "dest_file")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	dstX, err := requireInt(req, "dest_x")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	dstY, err := requireInt(req, "dest_y")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	dstLayer := optString(req, "dest_layer", "")
	dstFrame := optInt(req, "dest_frame", 1)

	b := lua.NewBuilder()

	// Open source sprite and resolve layer.
	b.OpenSprite("src", srcFile)
	b.Line(`if not src then error("cannot open source sprite") end`)
	if srcLayer != "" {
		b.Line(`local srcLayer = nil`)
		b.Linef(`for _, __l in ipairs(src.layers) do if __l.name == "%s" then srcLayer = __l break end end`, lua.EscapeLua(srcLayer))
		b.Line(`if not srcLayer then error("source layer not found") end`)
	} else {
		b.Line(`local srcLayer = src.layers[1]`)
	}
	b.Linef(`local srcCel = srcLayer:cel(%d)`, srcFrame)
	b.Line(`if not srcCel then error("no cel in source frame") end`)
	b.Line(`local srcImg = srcCel.image`)
	b.Line(`local srcPos = srcCel.position`)

	// Open destination sprite and resolve layer.
	b.OpenSprite("dst", dstFile)
	b.Line(`if not dst then error("cannot open dest sprite") end`)
	if dstLayer != "" {
		b.Line(`local dstLayer = nil`)
		b.Linef(`for _, __l in ipairs(dst.layers) do if __l.name == "%s" then dstLayer = __l break end end`, lua.EscapeLua(dstLayer))
		b.Line(`if not dstLayer then error("dest layer not found") end`)
	} else {
		b.Line(`local dstLayer = dst.layers[1]`)
	}
	b.Linef(`local dstFrameObj = dst.frames[%d]`, dstFrame)
	b.Line(`if not dstFrameObj then error("dest frame not found") end`)

	b.BeginTransaction("stamp tile")
	b.Linef(`local dstCel = dstLayer:cel(%d)`, dstFrame)
	b.Line(`if not dstCel then dstCel = dst:newCel(dstLayer, dstFrameObj) end`)
	b.Line(`local dstImg = dstCel.image`)
	b.Linef(`for dy = 0, %d do`, tileH-1)
	b.Linef(`  for dx = 0, %d do`, tileW-1)
	b.Linef(`    local sx = %d + dx - srcPos.x`, srcX)
	b.Linef(`    local sy = %d + dy - srcPos.y`, srcY)
	b.Line(`    if sx >= 0 and sy >= 0 and sx < srcImg.width and sy < srcImg.height then`)
	b.Line(`      local pv = srcImg:getPixel(sx, sy)`)
	b.Line(`      local pr = app.pixelColor.rgbaR(pv)`)
	b.Line(`      local pg = app.pixelColor.rgbaG(pv)`)
	b.Line(`      local pb = app.pixelColor.rgbaB(pv)`)
	b.Line(`      local pa = app.pixelColor.rgbaA(pv)`)
	b.Linef(`      dstImg:drawPixel(%d + dx, %d + dy, Color{r=pr,g=pg,b=pb,a=pa})`, dstX, dstY)
	b.Line(`    end`)
	b.Line(`  end`)
	b.Line(`end`)
	b.EndTransaction()
	b.SaveAs("dst", dstFile)
	b.Close("dst")
	b.Close("src")

	if _, execErr := exec.RunScript(b.Build()); execErr != nil {
		return mcp.NewToolResultError(execErr.Error()), nil
	}

	return mcp.NewToolResultText(fmt.Sprintf(
		"Tile stamped from %s (%d,%d) to %s (%d,%d) — %dx%d",
		srcFile, srcX, srcY, dstFile, dstX, dstY, tileW, tileH,
	)), nil
}

func handleFillCheckerboard(exec *executor.Executor, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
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
	if w <= 0 || h <= 0 {
		return mcp.NewToolResultError("width and height must be > 0"), nil
	}

	r1, err := requireInt(req, "r1")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	g1, err := requireInt(req, "g1")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	b1, err := requireInt(req, "b1")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	r2, err := requireInt(req, "r2")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	g2, err := requireInt(req, "g2")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	b2, err := requireInt(req, "b2")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	r1 = clampColor(r1)
	g1 = clampColor(g1)
	b1 = clampColor(b1)
	r2 = clampColor(r2)
	g2 = clampColor(g2)
	b2 = clampColor(b2)

	cellSize := optInt(req, "cell_size", 2)
	if cellSize < 1 {
		cellSize = 1
	}
	layerName := optString(req, "layer", "")
	frame := optInt(req, "frame", 1)

	pixels := make([]map[string]int, 0, w*h)
	for dy := 0; dy < h; dy++ {
		for dx := 0; dx < w; dx++ {
			cellX := dx / cellSize
			cellY := dy / cellSize
			var pr, pg, pb int
			if (cellX+cellY)%2 == 0 {
				pr, pg, pb = r1, g1, b1
			} else {
				pr, pg, pb = r2, g2, b2
			}
			pixels = append(pixels, map[string]int{"x": x + dx, "y": y + dy, "r": pr, "g": pg, "b": pb, "a": 255})
		}
	}

	script := buildDrawPixelsScript(filePath, layerName, frame, pixels)
	if _, execErr := exec.RunScript(script); execErr != nil {
		return mcp.NewToolResultError(execErr.Error()), nil
	}

	return mcp.NewToolResultText(fmt.Sprintf("Checkerboard filled in (%d,%d) %dx%d cell_size=%d", x, y, w, h, cellSize)), nil
}

func handleColorReplace(exec *executor.Executor, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	filePath, err := requireString(req, "file_path")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	fromR, err := requireInt(req, "from_r")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	fromG, err := requireInt(req, "from_g")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	fromB, err := requireInt(req, "from_b")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	toR, err := requireInt(req, "to_r")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	toG, err := requireInt(req, "to_g")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	toB, err := requireInt(req, "to_b")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	fromR = clampColor(fromR)
	fromG = clampColor(fromG)
	fromB = clampColor(fromB)
	toR = clampColor(toR)
	toG = clampColor(toG)
	toB = clampColor(toB)

	tolerance := optInt(req, "tolerance", 0)
	layerName := optString(req, "layer", "")
	frame := optInt(req, "frame", 1)

	b := lua.NewBuilder()
	b.OpenSprite("spr", filePath)
	b.Line(`if not spr then error("cannot open sprite") end`)
	if layerName != "" {
		b.Line(`local layer = nil`)
		b.Linef(`for _, __l in ipairs(spr.layers) do if __l.name == "%s" then layer = __l break end end`, lua.EscapeLua(layerName))
		b.Line(`if not layer then error("layer not found") end`)
	} else {
		b.Line(`local layer = spr.layers[1]`)
	}
	b.Linef(`local cel = layer:cel(%d)`, frame)
	b.Line(`if not cel then error("cel not found") end`)
	b.Line(`local img = cel.image`)
	b.Linef(`local from_r, from_g, from_b = %d, %d, %d`, fromR, fromG, fromB)
	b.Linef(`local to_r, to_g, to_b = %d, %d, %d`, toR, toG, toB)
	b.Linef(`local tol = %d`, tolerance)
	b.BeginTransaction("color replace")
	b.Line(`for py = 0, img.height-1 do`)
	b.Line(`  for px = 0, img.width-1 do`)
	b.Line(`    local pv = img:getPixel(px, py)`)
	b.Line(`    local pr = app.pixelColor.rgbaR(pv)`)
	b.Line(`    local pg = app.pixelColor.rgbaG(pv)`)
	b.Line(`    local pb = app.pixelColor.rgbaB(pv)`)
	b.Line(`    local pa = app.pixelColor.rgbaA(pv)`)
	b.Line(`    if pa > 0 and math.abs(pr - from_r) <= tol and math.abs(pg - from_g) <= tol and math.abs(pb - from_b) <= tol then`)
	b.Line(`      img:drawPixel(px, py, Color{r=to_r,g=to_g,b=to_b,a=pa})`)
	b.Line(`    end`)
	b.Line(`  end`)
	b.Line(`end`)
	b.EndTransaction()
	b.SaveAs("spr", filePath)
	b.Close("spr")

	if _, execErr := exec.RunScript(b.Build()); execErr != nil {
		return mcp.NewToolResultError(execErr.Error()), nil
	}

	return mcp.NewToolResultText(fmt.Sprintf(
		"Color replace applied: rgba(%d,%d,%d) → rgba(%d,%d,%d) on %s",
		fromR, fromG, fromB, toR, toG, toB, filePath,
	)), nil
}

func handleOutlineLayer(exec *executor.Executor, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	filePath, err := requireString(req, "file_path")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	outR, err := requireInt(req, "r")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	outG, err := requireInt(req, "g")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	outB, err := requireInt(req, "b")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	outR = clampColor(outR)
	outG = clampColor(outG)
	outB = clampColor(outB)

	layerName := optString(req, "layer", "")
	frame := optInt(req, "frame", 1)
	diagonal := optBool(req, "diagonal", false)

	b := lua.NewBuilder()
	b.OpenSprite("spr", filePath)
	b.Line(`if not spr then error("cannot open sprite") end`)
	if layerName != "" {
		b.Line(`local layer = nil`)
		b.Linef(`for _, __l in ipairs(spr.layers) do if __l.name == "%s" then layer = __l break end end`, lua.EscapeLua(layerName))
		b.Line(`if not layer then error("layer not found") end`)
	} else {
		b.Line(`local layer = spr.layers[1]`)
	}
	b.Linef(`local cel = layer:cel(%d)`, frame)
	b.Line(`if not cel then error("cel not found") end`)
	b.Line(`local img = cel.image`)
	b.Linef(`local out_r, out_g, out_b = %d, %d, %d`, outR, outG, outB)

	// Pass 1: build solid pixel set.
	b.Line(`local solid = {}`)
	b.Line(`for py = 0, img.height-1 do`)
	b.Line(`  for px = 0, img.width-1 do`)
	b.Line(`    local pv = img:getPixel(px, py)`)
	b.Line(`    if app.pixelColor.rgbaA(pv) > 0 then`)
	b.Line(`      solid[py * img.width + px] = true`)
	b.Line(`    end`)
	b.Line(`  end`)
	b.Line(`end`)

	// Build dirs table based on diagonal flag.
	if diagonal {
		b.Line(`local dirs = {{0,-1},{0,1},{-1,0},{1,0},{-1,-1},{1,-1},{-1,1},{1,1}}`)
	} else {
		b.Line(`local dirs = {{0,-1},{0,1},{-1,0},{1,0}}`)
	}

	// Pass 2: draw outline on transparent neighbors of solid pixels.
	b.BeginTransaction("outline layer")
	b.Line(`for py = 0, img.height-1 do`)
	b.Line(`  for px = 0, img.width-1 do`)
	b.Line(`    if not solid[py * img.width + px] then`)
	b.Line(`      for _, d in ipairs(dirs) do`)
	b.Line(`        local nx, ny = px+d[1], py+d[2]`)
	b.Line(`        if nx >= 0 and ny >= 0 and nx < img.width and ny < img.height then`)
	b.Line(`          if solid[ny * img.width + nx] then`)
	b.Line(`            img:drawPixel(px, py, Color{r=out_r,g=out_g,b=out_b,a=255})`)
	b.Line(`            break`)
	b.Line(`          end`)
	b.Line(`        end`)
	b.Line(`      end`)
	b.Line(`    end`)
	b.Line(`  end`)
	b.Line(`end`)
	b.EndTransaction()
	b.SaveAs("spr", filePath)
	b.Close("spr")

	if _, execErr := exec.RunScript(b.Build()); execErr != nil {
		return mcp.NewToolResultError(execErr.Error()), nil
	}

	return mcp.NewToolResultText(fmt.Sprintf("Outline applied to %s", filePath)), nil
}
