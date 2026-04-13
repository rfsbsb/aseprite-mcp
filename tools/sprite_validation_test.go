package tools_test

// sprite_validation_test.go tests the input validation logic of each sprite
// tool handler by injecting a mock executor that records what script it receives
// but never actually runs Aseprite.

import (
	"context"
	"strings"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/rfsbsb/aseprite-mcp/executor"
	"github.com/rfsbsb/aseprite-mcp/tools"
)

// registeredHandler captures a single tool handler after registration.
type registeredHandler struct {
	handler func(context.Context, mcp.CallToolRequest) (*mcp.CallToolResult, error)
}

// registerOne returns a registration function that stores exactly one handler.
func registerOne(name string, out *registeredHandler) func(mcp.Tool, func(context.Context, mcp.CallToolRequest) (*mcp.CallToolResult, error)) {
	return func(tool mcp.Tool, handler func(context.Context, mcp.CallToolRequest) (*mcp.CallToolResult, error)) {
		if tool.Name == name {
			out.handler = handler
		}
	}
}

// fakeExec is an Executor whose binary is guaranteed to fail. We use it to
// verify that validation errors fire before Aseprite is even invoked.
var fakeExec = executor.New("__nonexistent_binary__")

// callHandler invokes the registered handler with the given arguments.
func callHandler(t *testing.T, h *registeredHandler, args map[string]interface{}) *mcp.CallToolResult {
	t.Helper()
	if h.handler == nil {
		t.Fatal("handler was never registered")
	}
	result, err := h.handler(context.Background(), makeRequest(args))
	if err != nil {
		t.Fatalf("handler returned unexpected Go error: %v", err)
	}
	return result
}

// isError returns true when the CallToolResult carries an error (IsError flag).
func isError(r *mcp.CallToolResult) bool {
	return r != nil && r.IsError
}

// resultText extracts the text content from a non-error result.
func resultText(r *mcp.CallToolResult) string {
	if r == nil {
		return ""
	}
	for _, c := range r.Content {
		if tc, ok := c.(mcp.TextContent); ok {
			return tc.Text
		}
	}
	return ""
}

// ============================================================================
// create_sprite validation
// ============================================================================

func TestCreateSprite_MissingWidth(t *testing.T) {
	var h registeredHandler
	tools.RegisterSpriteTools(registerOne("create_sprite", &h), fakeExec)

	res := callHandler(t, &h, map[string]interface{}{
		"height":      float64(32),
		"output_path": "/tmp/out.aseprite",
	})
	if !isError(res) {
		t.Error("expected error for missing width")
	}
}

func TestCreateSprite_MissingHeight(t *testing.T) {
	var h registeredHandler
	tools.RegisterSpriteTools(registerOne("create_sprite", &h), fakeExec)

	res := callHandler(t, &h, map[string]interface{}{
		"width":       float64(32),
		"output_path": "/tmp/out.aseprite",
	})
	if !isError(res) {
		t.Error("expected error for missing height")
	}
}

func TestCreateSprite_ZeroDimension(t *testing.T) {
	var h registeredHandler
	tools.RegisterSpriteTools(registerOne("create_sprite", &h), fakeExec)

	res := callHandler(t, &h, map[string]interface{}{
		"width":       float64(0),
		"height":      float64(32),
		"output_path": "/tmp/out.aseprite",
	})
	if !isError(res) {
		t.Error("expected error for zero width")
	}
}

func TestCreateSprite_NegativeDimension(t *testing.T) {
	var h registeredHandler
	tools.RegisterSpriteTools(registerOne("create_sprite", &h), fakeExec)

	res := callHandler(t, &h, map[string]interface{}{
		"width":       float64(-1),
		"height":      float64(32),
		"output_path": "/tmp/out.aseprite",
	})
	if !isError(res) {
		t.Error("expected error for negative width")
	}
}

func TestCreateSprite_InvalidColorMode(t *testing.T) {
	var h registeredHandler
	tools.RegisterSpriteTools(registerOne("create_sprite", &h), fakeExec)

	res := callHandler(t, &h, map[string]interface{}{
		"width":       float64(32),
		"height":      float64(32),
		"color_mode":  "cmyk",
		"output_path": "/tmp/out.aseprite",
	})
	if !isError(res) {
		t.Error("expected error for invalid color_mode")
	}
}

func TestCreateSprite_MissingOutputPath(t *testing.T) {
	var h registeredHandler
	tools.RegisterSpriteTools(registerOne("create_sprite", &h), fakeExec)

	res := callHandler(t, &h, map[string]interface{}{
		"width":  float64(32),
		"height": float64(32),
	})
	if !isError(res) {
		t.Error("expected error for missing output_path")
	}
}

// ============================================================================
// resize_sprite validation
// ============================================================================

func TestResizeSprite_ZeroDimension(t *testing.T) {
	var h registeredHandler
	tools.RegisterSpriteTools(registerOne("resize_sprite", &h), fakeExec)

	res := callHandler(t, &h, map[string]interface{}{
		"file_path": "/tmp/test.aseprite",
		"width":     float64(0),
		"height":    float64(32),
	})
	if !isError(res) {
		t.Error("expected error for zero width")
	}
}

// ============================================================================
// set_frame_duration validation
// ============================================================================

func TestSetFrameDuration_ZeroDuration(t *testing.T) {
	var h registeredHandler
	tools.RegisterAnimationTools(registerOne("set_frame_duration", &h), fakeExec)

	res := callHandler(t, &h, map[string]interface{}{
		"file_path":   "/tmp/test.aseprite",
		"frame":       float64(1),
		"duration_ms": float64(0),
	})
	if !isError(res) {
		t.Error("expected error for zero duration_ms")
	}
}

func TestSetFrameDuration_NegativeDuration(t *testing.T) {
	var h registeredHandler
	tools.RegisterAnimationTools(registerOne("set_frame_duration", &h), fakeExec)

	res := callHandler(t, &h, map[string]interface{}{
		"file_path":   "/tmp/test.aseprite",
		"frame":       float64(1),
		"duration_ms": float64(-100),
	})
	if !isError(res) {
		t.Error("expected error for negative duration_ms")
	}
}

// ============================================================================
// get_pixels_region validation
// ============================================================================

func TestGetPixelsRegion_TooLarge(t *testing.T) {
	var h registeredHandler
	tools.RegisterPixelTools(registerOne("get_pixels_region", &h), fakeExec)

	// 100x100 = 10000 pixels, above the 4096 limit
	res := callHandler(t, &h, map[string]interface{}{
		"file_path": "/tmp/test.aseprite",
		"x":         float64(0),
		"y":         float64(0),
		"width":     float64(100),
		"height":    float64(100),
	})
	if !isError(res) {
		t.Error("expected error for region exceeding pixel limit")
	}
	if !strings.Contains(resultText(res), "max") {
		t.Error("expected 'max' in error message")
	}
}

func TestGetPixelsRegion_ZeroWidth(t *testing.T) {
	var h registeredHandler
	tools.RegisterPixelTools(registerOne("get_pixels_region", &h), fakeExec)

	res := callHandler(t, &h, map[string]interface{}{
		"file_path": "/tmp/test.aseprite",
		"x":         float64(0),
		"y":         float64(0),
		"width":     float64(0),
		"height":    float64(10),
	})
	if !isError(res) {
		t.Error("expected error for zero width region")
	}
}

// ============================================================================
// rotate_sprite validation
// ============================================================================

func TestRotateSprite_InvalidDegrees(t *testing.T) {
	var h registeredHandler
	tools.RegisterTransformTools(registerOne("rotate_sprite", &h), fakeExec)

	invalidAngles := []float64{0, 45, 360, -90, 91}
	for _, angle := range invalidAngles {
		res := callHandler(t, &h, map[string]interface{}{
			"file_path": "/tmp/test.aseprite",
			"degrees":   angle,
		})
		if !isError(res) {
			t.Errorf("expected error for invalid rotation angle %.0f", angle)
		}
	}
}

func TestRotateSprite_ValidDegrees(t *testing.T) {
	var h registeredHandler
	tools.RegisterTransformTools(registerOne("rotate_sprite", &h), fakeExec)

	// All valid angles should fail on the fake executor (binary not found),
	// NOT on validation — meaning validation must pass through.
	for _, angle := range []float64{90, 180, 270} {
		res := callHandler(t, &h, map[string]interface{}{
			"file_path": "/tmp/test.aseprite",
			"degrees":   angle,
		})
		// Validation passes, but the fake executor will return an error about
		// the binary not being found — this is acceptable here.
		if isError(res) {
			text := resultText(res)
			if strings.Contains(text, "must be 90, 180, or 270") {
				t.Errorf("angle %.0f was rejected by validation when it should be valid", angle)
			}
		}
	}
}

// ============================================================================
// flip_sprite validation
// ============================================================================

func TestFlipSprite_InvalidDirection(t *testing.T) {
	var h registeredHandler
	tools.RegisterTransformTools(registerOne("flip_sprite", &h), fakeExec)

	res := callHandler(t, &h, map[string]interface{}{
		"file_path": "/tmp/test.aseprite",
		"direction": "diagonal",
	})
	if !isError(res) {
		t.Error("expected error for invalid flip direction")
	}
}

// ============================================================================
// add_layer validation
// ============================================================================

func TestAddLayer_MissingName(t *testing.T) {
	var h registeredHandler
	tools.RegisterLayerTools(registerOne("add_layer", &h), fakeExec)

	res := callHandler(t, &h, map[string]interface{}{
		"file_path": "/tmp/test.aseprite",
	})
	if !isError(res) {
		t.Error("expected error for missing layer name")
	}
}

// ============================================================================
// set_palette_color validation
// ============================================================================

func TestSetPaletteColor_MissingFilePath(t *testing.T) {
	var h registeredHandler
	tools.RegisterPaletteTools(registerOne("set_palette_color", &h), fakeExec)

	res := callHandler(t, &h, map[string]interface{}{
		"index": float64(0),
		"r":     float64(255),
		"g":     float64(0),
		"b":     float64(0),
	})
	if !isError(res) {
		t.Error("expected error for missing file_path")
	}
}

// ============================================================================
// draw_pixels batch validation
// ============================================================================

func TestDrawPixels_InvalidJSON(t *testing.T) {
	var h registeredHandler
	tools.RegisterDrawingTools(registerOne("draw_pixels", &h), fakeExec)

	res := callHandler(t, &h, map[string]interface{}{
		"file_path": "/tmp/test.aseprite",
		"pixels":    `not valid json`,
	})
	if !isError(res) {
		t.Error("expected error for invalid pixels JSON")
	}
}

// ============================================================================
// set_palette validation
// ============================================================================

func TestSetPalette_InvalidJSON(t *testing.T) {
	var h registeredHandler
	tools.RegisterPaletteTools(registerOne("set_palette", &h), fakeExec)

	res := callHandler(t, &h, map[string]interface{}{
		"file_path": "/tmp/test.aseprite",
		"colors":    `{invalid}`,
	})
	if !isError(res) {
		t.Error("expected error for invalid colors JSON")
	}
}

// ============================================================================
// scale_sprite validation
// ============================================================================

func TestScaleSprite_ZeroDimension(t *testing.T) {
	var h registeredHandler
	tools.RegisterTransformTools(registerOne("scale_sprite", &h), fakeExec)

	res := callHandler(t, &h, map[string]interface{}{
		"file_path": "/tmp/test.aseprite",
		"width":     float64(0),
		"height":    float64(64),
	})
	if !isError(res) {
		t.Error("expected error for zero width in scale")
	}
}
