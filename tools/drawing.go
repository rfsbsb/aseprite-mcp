package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/rfsbsb/aseprite-mcp/executor"
	"github.com/rfsbsb/aseprite-mcp/lua"
)

// RegisterDrawingTools registers all pixel drawing and painting tools.
func RegisterDrawingTools(register func(mcp.Tool, func(context.Context, mcp.CallToolRequest) (*mcp.CallToolResult, error)), exec *executor.Executor) {
	register(
		mcp.NewTool("draw_pixel",
			mcp.WithDescription("Draw a single pixel at position (x, y) on the active layer of a sprite."),
			mcp.WithString("file_path", mcp.Required(), mcp.Description("Absolute path to the sprite file")),
			mcp.WithNumber("x", mcp.Required(), mcp.Description("X coordinate (0-based)")),
			mcp.WithNumber("y", mcp.Required(), mcp.Description("Y coordinate (0-based)")),
			mcp.WithNumber("r", mcp.Required(), mcp.Description("Red channel 0-255")),
			mcp.WithNumber("g", mcp.Required(), mcp.Description("Green channel 0-255")),
			mcp.WithNumber("b", mcp.Required(), mcp.Description("Blue channel 0-255")),
			mcp.WithNumber("a", mcp.Description("Alpha channel 0-255 (default 255)")),
			mcp.WithString("layer", mcp.Description("Target layer name (default: first layer)")),
			mcp.WithNumber("frame", mcp.Description("Frame index 1-based (default: 1)")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return handleDrawPixel(exec, req)
		},
	)

	register(
		mcp.NewTool("draw_pixels",
			mcp.WithDescription("Draw multiple pixels in a single batch operation. More efficient than calling draw_pixel repeatedly. Each pixel is an object: {x, y, r, g, b, a}."),
			mcp.WithString("file_path", mcp.Required(), mcp.Description("Absolute path to the sprite file")),
			mcp.WithString("pixels", mcp.Required(), mcp.Description(`JSON array of pixel objects: [{"x":0,"y":0,"r":255,"g":0,"b":0,"a":255}, ...]`)),
			mcp.WithString("layer", mcp.Description("Target layer name (default: first layer)")),
			mcp.WithNumber("frame", mcp.Description("Frame index 1-based (default: 1)")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return handleDrawPixels(exec, req)
		},
	)

	register(
		mcp.NewTool("draw_pixels_from_file",
			mcp.WithDescription("Draw pixels loaded from a JSON file on disk. Use this for large batches that would exceed MCP message size limits. The JSON file must contain an array of pixel objects: [{\"x\":0,\"y\":0,\"r\":255,\"g\":0,\"b\":0,\"a\":255}, ...]"),
			mcp.WithString("file_path", mcp.Required(), mcp.Description("Absolute path to the sprite file")),
			mcp.WithString("pixels_file", mcp.Required(), mcp.Description("Absolute path to a JSON file containing the pixel array")),
			mcp.WithString("layer", mcp.Description("Target layer name (default: first layer)")),
			mcp.WithNumber("frame", mcp.Description("Frame index 1-based (default: 1)")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return handleDrawPixelsFromFile(exec, req)
		},
	)

	register(
		mcp.NewTool("draw_line",
			mcp.WithDescription("Draw a line between two points using Bresenham's algorithm via Aseprite's pencil tool."),
			mcp.WithString("file_path", mcp.Required(), mcp.Description("Absolute path to the sprite file")),
			mcp.WithNumber("x1", mcp.Required(), mcp.Description("Start X")),
			mcp.WithNumber("y1", mcp.Required(), mcp.Description("Start Y")),
			mcp.WithNumber("x2", mcp.Required(), mcp.Description("End X")),
			mcp.WithNumber("y2", mcp.Required(), mcp.Description("End Y")),
			mcp.WithNumber("r", mcp.Required(), mcp.Description("Red 0-255")),
			mcp.WithNumber("g", mcp.Required(), mcp.Description("Green 0-255")),
			mcp.WithNumber("b", mcp.Required(), mcp.Description("Blue 0-255")),
			mcp.WithNumber("a", mcp.Description("Alpha 0-255 (default 255)")),
			mcp.WithString("layer", mcp.Description("Target layer name")),
			mcp.WithNumber("frame", mcp.Description("Frame index 1-based (default: 1)")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return handleDrawLine(exec, req)
		},
	)

	register(
		mcp.NewTool("draw_rectangle",
			mcp.WithDescription("Draw a rectangle outline or filled rectangle on a sprite layer."),
			mcp.WithString("file_path", mcp.Required(), mcp.Description("Absolute path to the sprite file")),
			mcp.WithNumber("x", mcp.Required(), mcp.Description("Top-left X")),
			mcp.WithNumber("y", mcp.Required(), mcp.Description("Top-left Y")),
			mcp.WithNumber("width", mcp.Required(), mcp.Description("Rectangle width")),
			mcp.WithNumber("height", mcp.Required(), mcp.Description("Rectangle height")),
			mcp.WithNumber("r", mcp.Required(), mcp.Description("Red 0-255")),
			mcp.WithNumber("g", mcp.Required(), mcp.Description("Green 0-255")),
			mcp.WithNumber("b", mcp.Required(), mcp.Description("Blue 0-255")),
			mcp.WithNumber("a", mcp.Description("Alpha 0-255 (default 255)")),
			mcp.WithBoolean("filled", mcp.Description("true to fill, false for outline only (default: false)")),
			mcp.WithString("layer", mcp.Description("Target layer name")),
			mcp.WithNumber("frame", mcp.Description("Frame index 1-based (default: 1)")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return handleDrawRectangle(exec, req)
		},
	)

	register(
		mcp.NewTool("draw_circle",
			mcp.WithDescription("Draw a circle or ellipse on a sprite layer."),
			mcp.WithString("file_path", mcp.Required(), mcp.Description("Absolute path to the sprite file")),
			mcp.WithNumber("x", mcp.Required(), mcp.Description("Top-left X of bounding box")),
			mcp.WithNumber("y", mcp.Required(), mcp.Description("Top-left Y of bounding box")),
			mcp.WithNumber("width", mcp.Required(), mcp.Description("Bounding box width")),
			mcp.WithNumber("height", mcp.Required(), mcp.Description("Bounding box height")),
			mcp.WithNumber("r", mcp.Required(), mcp.Description("Red 0-255")),
			mcp.WithNumber("g", mcp.Required(), mcp.Description("Green 0-255")),
			mcp.WithNumber("b", mcp.Required(), mcp.Description("Blue 0-255")),
			mcp.WithNumber("a", mcp.Description("Alpha 0-255 (default 255)")),
			mcp.WithBoolean("filled", mcp.Description("true to fill (default: false)")),
			mcp.WithString("layer", mcp.Description("Target layer name")),
			mcp.WithNumber("frame", mcp.Description("Frame index 1-based (default: 1)")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return handleDrawCircle(exec, req)
		},
	)

	register(
		mcp.NewTool("fill_area",
			mcp.WithDescription("Flood-fill an area starting from (x, y) replacing connected pixels of the same color with the given color (paint bucket)."),
			mcp.WithString("file_path", mcp.Required(), mcp.Description("Absolute path to the sprite file")),
			mcp.WithNumber("x", mcp.Required(), mcp.Description("Seed X coordinate")),
			mcp.WithNumber("y", mcp.Required(), mcp.Description("Seed Y coordinate")),
			mcp.WithNumber("r", mcp.Required(), mcp.Description("Fill red 0-255")),
			mcp.WithNumber("g", mcp.Required(), mcp.Description("Fill green 0-255")),
			mcp.WithNumber("b", mcp.Required(), mcp.Description("Fill blue 0-255")),
			mcp.WithNumber("a", mcp.Description("Fill alpha 0-255 (default 255)")),
			mcp.WithString("layer", mcp.Description("Target layer name")),
			mcp.WithNumber("frame", mcp.Description("Frame index 1-based (default: 1)")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return handleFillArea(exec, req)
		},
	)

	register(
		mcp.NewTool("clear_layer",
			mcp.WithDescription("Clear all pixels on a layer's cel (make them transparent)."),
			mcp.WithString("file_path", mcp.Required(), mcp.Description("Absolute path to the sprite file")),
			mcp.WithString("layer", mcp.Description("Target layer name (default: first layer)")),
			mcp.WithNumber("frame", mcp.Description("Frame index 1-based (default: 1)")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return handleClearLayer(exec, req)
		},
	)
}

func handleDrawPixel(exec *executor.Executor, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	filePath, err := requireString(req, "file_path")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	x, _ := requireInt(req, "x")
	y, _ := requireInt(req, "y")
	r := clampColor(optInt(req, "r", 0))
	g := clampColor(optInt(req, "g", 0))
	bv := clampColor(optInt(req, "b", 0))
	a := clampColor(optInt(req, "a", 255))
	layerName := optString(req, "layer", "")
	frame := optInt(req, "frame", 1)

	script := buildDrawPixelsScript(filePath, layerName, frame, []map[string]int{
		{"x": x, "y": y, "r": r, "g": g, "b": bv, "a": a},
	})

	if _, execErr := exec.RunScript(script); execErr != nil {
		return mcp.NewToolResultError(execErr.Error()), nil
	}

	return mcp.NewToolResultText(fmt.Sprintf("Pixel drawn at (%d,%d) with color rgba(%d,%d,%d,%d)", x, y, r, g, bv, a)), nil
}

func handleDrawPixels(exec *executor.Executor, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	filePath, err := requireString(req, "file_path")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	pixelsJSON, err := requireString(req, "pixels")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	var pixels []map[string]interface{}
	if jsonErr := json.Unmarshal([]byte(pixelsJSON), &pixels); jsonErr != nil {
		return mcp.NewToolResultError(fmt.Sprintf("invalid pixels JSON: %v", jsonErr)), nil
	}

	layerName := optString(req, "layer", "")
	frame := optInt(req, "frame", 1)

	converted := make([]map[string]int, 0, len(pixels))
	for _, p := range pixels {
		px := map[string]int{
			"x": int(p["x"].(float64)),
			"y": int(p["y"].(float64)),
			"r": clampColor(int(getFloat(p, "r", 0))),
			"g": clampColor(int(getFloat(p, "g", 0))),
			"b": clampColor(int(getFloat(p, "b", 0))),
			"a": clampColor(int(getFloat(p, "a", 255))),
		}
		converted = append(converted, px)
	}

	script := buildDrawPixelsScript(filePath, layerName, frame, converted)

	if _, execErr := exec.RunScript(script); execErr != nil {
		return mcp.NewToolResultError(execErr.Error()), nil
	}

	return mcp.NewToolResultText(fmt.Sprintf("Drew %d pixels on %s", len(converted), filePath)), nil
}

func handleDrawPixelsFromFile(exec *executor.Executor, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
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

	var pixels []map[string]interface{}
	if jsonErr := json.Unmarshal(raw, &pixels); jsonErr != nil {
		return mcp.NewToolResultError(fmt.Sprintf("invalid pixels JSON in file: %v", jsonErr)), nil
	}

	layerName := optString(req, "layer", "")
	frame := optInt(req, "frame", 1)

	converted := make([]map[string]int, 0, len(pixels))
	for _, p := range pixels {
		px := map[string]int{
			"x": int(getFloat(p, "x", 0)),
			"y": int(getFloat(p, "y", 0)),
			"r": clampColor(int(getFloat(p, "r", 0))),
			"g": clampColor(int(getFloat(p, "g", 0))),
			"b": clampColor(int(getFloat(p, "b", 0))),
			"a": clampColor(int(getFloat(p, "a", 255))),
		}
		converted = append(converted, px)
	}

	script := buildDrawPixelsScript(filePath, layerName, frame, converted)

	if _, execErr := exec.RunScript(script); execErr != nil {
		return mcp.NewToolResultError(execErr.Error()), nil
	}

	return mcp.NewToolResultText(fmt.Sprintf("Drew %d pixels on %s", len(converted), filePath)), nil
}

// buildDrawPixelsScript generates a Lua script to draw a list of pixels.
func buildDrawPixelsScript(filePath, layerName string, frame int, pixels []map[string]int) string {
	b := lua.NewBuilder()
	b.OpenSprite("spr", filePath)
	b.Line(`if not spr then error("failed to open sprite") end`)

	if layerName != "" {
		b.Line(`local layer = nil`)
		b.Linef(`for _, l in ipairs(spr.layers) do if l.name == "%s" then layer = l break end end`, lua.EscapeLua(layerName))
		b.Line(`if not layer then error("layer not found: ` + layerName + `") end`)
	} else {
		b.Line(`local layer = spr.layers[1]`)
	}

	b.Linef(`local frameObj = spr.frames[%d]`, frame)
	b.Line(`if not frameObj then error("frame not found") end`)

	b.BeginTransaction("draw pixels")
	// Ensure a cel exists
	b.Line(`local cel = layer:cel(frameObj.frameNumber)`)
	b.Line(`if not cel then`)
	b.Line(`  cel = spr:newCel(layer, frameObj)`)
	b.Line(`end`)
	b.Line(`local img = cel.image`)

	for _, p := range pixels {
		b.Linef(`img:drawPixel(%d, %d - cel.position.y, %s)`,
			p["x"]-0, p["y"],
			lua.ColorRGBA(p["r"], p["g"], p["b"], p["a"]),
		)
	}
	b.EndTransaction()
	b.SaveAs("spr", filePath)
	b.Close("spr")

	return b.Build()
}

func handleDrawLine(exec *executor.Executor, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	filePath, err := requireString(req, "file_path")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	x1, _ := requireInt(req, "x1")
	y1, _ := requireInt(req, "y1")
	x2, _ := requireInt(req, "x2")
	y2, _ := requireInt(req, "y2")
	r := clampColor(optInt(req, "r", 0))
	g := clampColor(optInt(req, "g", 0))
	bv := clampColor(optInt(req, "b", 0))
	a := clampColor(optInt(req, "a", 255))
	layerName := optString(req, "layer", "")
	frame := optInt(req, "frame", 1)

	// Bresenham line — generate all pixels between the two points in Go,
	// then emit them as a batch draw to avoid complex Lua.
	pts := bresenham(x1, y1, x2, y2)
	pixels := make([]map[string]int, len(pts))
	for i, p := range pts {
		pixels[i] = map[string]int{"x": p[0], "y": p[1], "r": r, "g": g, "b": bv, "a": a}
	}

	script := buildDrawPixelsScript(filePath, layerName, frame, pixels)

	if _, execErr := exec.RunScript(script); execErr != nil {
		return mcp.NewToolResultError(execErr.Error()), nil
	}

	return mcp.NewToolResultText(fmt.Sprintf("Line drawn from (%d,%d) to (%d,%d) — %d pixels", x1, y1, x2, y2, len(pts))), nil
}

func handleDrawRectangle(exec *executor.Executor, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	filePath, err := requireString(req, "file_path")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	x, _ := requireInt(req, "x")
	y, _ := requireInt(req, "y")
	w, _ := requireInt(req, "width")
	h, _ := requireInt(req, "height")
	r := clampColor(optInt(req, "r", 0))
	g := clampColor(optInt(req, "g", 0))
	bv := clampColor(optInt(req, "b", 0))
	a := clampColor(optInt(req, "a", 255))
	filled := optBool(req, "filled", false)
	layerName := optString(req, "layer", "")
	frame := optInt(req, "frame", 1)

	var pixels []map[string]int
	if filled {
		for py := y; py < y+h; py++ {
			for px := x; px < x+w; px++ {
				pixels = append(pixels, map[string]int{"x": px, "y": py, "r": r, "g": g, "b": bv, "a": a})
			}
		}
	} else {
		// Top and bottom edges
		for px := x; px < x+w; px++ {
			pixels = append(pixels, map[string]int{"x": px, "y": y, "r": r, "g": g, "b": bv, "a": a})
			pixels = append(pixels, map[string]int{"x": px, "y": y + h - 1, "r": r, "g": g, "b": bv, "a": a})
		}
		// Left and right edges (excluding corners already drawn)
		for py := y + 1; py < y+h-1; py++ {
			pixels = append(pixels, map[string]int{"x": x, "y": py, "r": r, "g": g, "b": bv, "a": a})
			pixels = append(pixels, map[string]int{"x": x + w - 1, "y": py, "r": r, "g": g, "b": bv, "a": a})
		}
	}

	script := buildDrawPixelsScript(filePath, layerName, frame, pixels)

	if _, execErr := exec.RunScript(script); execErr != nil {
		return mcp.NewToolResultError(execErr.Error()), nil
	}

	kind := "outline"
	if filled {
		kind = "filled"
	}
	return mcp.NewToolResultText(fmt.Sprintf("Rectangle (%s) drawn at (%d,%d) %dx%d", kind, x, y, w, h)), nil
}

func handleDrawCircle(exec *executor.Executor, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	filePath, err := requireString(req, "file_path")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	bx, _ := requireInt(req, "x")
	by, _ := requireInt(req, "y")
	bw, _ := requireInt(req, "width")
	bh, _ := requireInt(req, "height")
	r := clampColor(optInt(req, "r", 0))
	g := clampColor(optInt(req, "g", 0))
	bv := clampColor(optInt(req, "b", 0))
	a := clampColor(optInt(req, "a", 255))
	filled := optBool(req, "filled", false)
	layerName := optString(req, "layer", "")
	frame := optInt(req, "frame", 1)

	pixels := ellipsePixels(bx, by, bw, bh, filled)
	coloredPixels := make([]map[string]int, len(pixels))
	for i, p := range pixels {
		coloredPixels[i] = map[string]int{"x": p[0], "y": p[1], "r": r, "g": g, "b": bv, "a": a}
	}

	script := buildDrawPixelsScript(filePath, layerName, frame, coloredPixels)

	if _, execErr := exec.RunScript(script); execErr != nil {
		return mcp.NewToolResultError(execErr.Error()), nil
	}

	return mcp.NewToolResultText(fmt.Sprintf("Circle/ellipse drawn at bounding box (%d,%d) %dx%d", bx, by, bw, bh)), nil
}

func handleFillArea(exec *executor.Executor, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	filePath, err := requireString(req, "file_path")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	x, _ := requireInt(req, "x")
	y, _ := requireInt(req, "y")
	r := clampColor(optInt(req, "r", 0))
	g := clampColor(optInt(req, "g", 0))
	bv := clampColor(optInt(req, "b", 0))
	a := clampColor(optInt(req, "a", 255))
	layerName := optString(req, "layer", "")
	frame := optInt(req, "frame", 1)

	// Use Aseprite's built-in paint bucket command via app.useTool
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
	b.BeginTransaction("fill area")
	b.Linef(`app.useTool{tool="paint_bucket", color=%s, points={Point(%d,%d)}}`,
		lua.ColorRGBA(r, g, bv, a), x, y)
	b.EndTransaction()
	b.SaveAs("spr", filePath)
	b.Close("spr")

	if _, execErr := exec.RunScript(b.Build()); execErr != nil {
		return mcp.NewToolResultError(execErr.Error()), nil
	}

	return mcp.NewToolResultText(fmt.Sprintf("Flood fill applied at (%d,%d) with rgba(%d,%d,%d,%d)", x, y, r, g, bv, a)), nil
}

func handleClearLayer(exec *executor.Executor, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	filePath, err := requireString(req, "file_path")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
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
	b.Line(`local cel = layer:cel(frameObj.frameNumber)`)
	b.BeginTransaction("clear layer")
	b.Line(`if cel then cel.image:clear() end`)
	b.EndTransaction()
	b.SaveAs("spr", filePath)
	b.Close("spr")

	if _, execErr := exec.RunScript(b.Build()); execErr != nil {
		return mcp.NewToolResultError(execErr.Error()), nil
	}

	return mcp.NewToolResultText("Layer cleared"), nil
}

// --- pixel art geometry helpers ---

// bresenham returns all integer pixel positions on a line from (x0,y0) to (x1,y1).
func bresenham(x0, y0, x1, y1 int) [][2]int {
	var pts [][2]int
	dx := abs(x1 - x0)
	dy := abs(y1 - y0)
	sx, sy := 1, 1
	if x0 > x1 {
		sx = -1
	}
	if y0 > y1 {
		sy = -1
	}
	err := dx - dy
	for {
		pts = append(pts, [2]int{x0, y0})
		if x0 == x1 && y0 == y1 {
			break
		}
		e2 := 2 * err
		if e2 > -dy {
			err -= dy
			x0 += sx
		}
		if e2 < dx {
			err += dx
			y0 += sy
		}
	}
	return pts
}

// ellipsePixels returns pixel positions for an ellipse (outline or filled)
// within the bounding box (bx, by, bw, bh).
func ellipsePixels(bx, by, bw, bh int, filled bool) [][2]int {
	var pts [][2]int
	// Midpoint ellipse algorithm
	cx := bx + bw/2
	cy := by + bh/2
	rx := bw / 2
	ry := bh / 2
	if rx <= 0 {
		rx = 1
	}
	if ry <= 0 {
		ry = 1
	}

	seen := map[[2]int]bool{}
	add := func(x, y int) {
		k := [2]int{x, y}
		if !seen[k] {
			seen[k] = true
			pts = append(pts, k)
		}
	}

	// Generate ellipse points using parametric approach
	for px := 0; px <= rx; px++ {
		// y for this x on the ellipse
		py := int(float64(ry) * (1 - float64(px*px)/float64(rx*rx)))
		if py < 0 {
			py = 0
		}
		if filled {
			for row := -py; row <= py; row++ {
				add(cx+px, cy+row)
				add(cx-px, cy+row)
			}
		} else {
			add(cx+px, cy+py)
			add(cx+px, cy-py)
			add(cx-px, cy+py)
			add(cx-px, cy-py)
		}
	}

	return pts
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

// getFloat safely extracts a float64 from a map with a default.
func getFloat(m map[string]interface{}, key string, def float64) float64 {
	if v, ok := m[key]; ok {
		if f, ok := v.(float64); ok {
			return f
		}
	}
	return def
}

// buildDrawLineScript kept for reference — actual implementation uses bresenham above.
var _ = strings.Builder{}
