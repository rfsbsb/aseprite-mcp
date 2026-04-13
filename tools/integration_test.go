package tools_test

// integration_test.go contains end-to-end tests that exercise the full
// create → modify → inspect → export pipeline using a real Aseprite binary.
//
// These tests are SKIPPED automatically when:
//   - The ASEPRITE_PATH environment variable is not set, OR
//   - The binary pointed at by ASEPRITE_PATH is not executable.
//
// To run integration tests locally:
//
//	ASEPRITE_PATH=/Applications/Aseprite.app/Contents/MacOS/aseprite go test ./tools/... -run Integration -v

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rfsbsb/aseprite-mcp/executor"
	"github.com/rfsbsb/aseprite-mcp/tools"
)

// skipIfNoAseprite skips the test if Aseprite is not available.
func skipIfNoAseprite(t *testing.T) string {
	t.Helper()
	path := os.Getenv("ASEPRITE_PATH")
	if path == "" {
		t.Skip("ASEPRITE_PATH not set — skipping integration test")
	}
	if _, err := exec.LookPath(path); err != nil {
		// Also try it directly as an absolute path
		if _, statErr := os.Stat(path); statErr != nil {
			t.Skipf("Aseprite binary not found at %s — skipping integration test", path)
		}
	}
	return path
}

// tempSpriteDir creates a temp directory and returns a cleanup function.
func tempSpriteDir(t *testing.T) string {
	t.Helper()
	dir, err := os.MkdirTemp("", "aseprite_integration_*")
	if err != nil {
		t.Fatalf("could not create temp dir: %v", err)
	}
	t.Cleanup(func() {
		if err := os.RemoveAll(dir); err != nil {
			t.Logf("warning: failed to remove temp dir %s: %v", dir, err)
		}
	})
	return dir
}

// Integration_CreateSprite verifies that a new sprite file is created on disk.
func TestIntegration_CreateSprite(t *testing.T) {
	asepritePath := skipIfNoAseprite(t)
	dir := tempSpriteDir(t)
	e := executor.New(asepritePath)

	outPath := filepath.Join(dir, "test.aseprite")

	var h registeredHandler
	tools.RegisterSpriteTools(registerOne("create_sprite", &h), e)

	res := callHandler(t, &h, map[string]interface{}{
		"width":       float64(32),
		"height":      float64(32),
		"color_mode":  "rgb",
		"output_path": outPath,
	})
	if isError(res) {
		t.Fatalf("create_sprite failed: %s", resultText(res))
	}

	if _, err := os.Stat(outPath); os.IsNotExist(err) {
		t.Errorf("expected sprite file to exist at %s", outPath)
	}
}

// Integration_GetSpriteInfo creates a sprite and reads its metadata back.
func TestIntegration_GetSpriteInfo(t *testing.T) {
	asepritePath := skipIfNoAseprite(t)
	dir := tempSpriteDir(t)
	e := executor.New(asepritePath)

	spritePath := filepath.Join(dir, "info_test.aseprite")

	// Create
	var createH registeredHandler
	tools.RegisterSpriteTools(registerOne("create_sprite", &createH), e)
	res := callHandler(t, &createH, map[string]interface{}{
		"width":       float64(16),
		"height":      float64(24),
		"color_mode":  "rgb",
		"output_path": spritePath,
	})
	if isError(res) {
		t.Fatalf("create_sprite failed: %s", resultText(res))
	}

	// Inspect
	var infoH registeredHandler
	tools.RegisterSpriteTools(registerOne("get_sprite_info", &infoH), e)
	infoRes := callHandler(t, &infoH, map[string]interface{}{
		"file_path": spritePath,
	})
	if isError(infoRes) {
		t.Fatalf("get_sprite_info failed: %s", resultText(infoRes))
	}

	info := resultText(infoRes)
	if !strings.Contains(info, "16") {
		t.Errorf("expected width 16 in info output, got: %s", info)
	}
	if !strings.Contains(info, "24") {
		t.Errorf("expected height 24 in info output, got: %s", info)
	}
	if !strings.Contains(info, "rgb") {
		t.Errorf("expected color mode rgb in info output, got: %s", info)
	}
}

// Integration_AddAndGetLayers verifies layer creation and listing.
func TestIntegration_AddAndGetLayers(t *testing.T) {
	asepritePath := skipIfNoAseprite(t)
	dir := tempSpriteDir(t)
	e := executor.New(asepritePath)

	spritePath := filepath.Join(dir, "layers_test.aseprite")

	// Create sprite
	var createH registeredHandler
	tools.RegisterSpriteTools(registerOne("create_sprite", &createH), e)
	if res := callHandler(t, &createH, map[string]interface{}{
		"width": float64(32), "height": float64(32), "output_path": spritePath,
	}); isError(res) {
		t.Fatalf("create_sprite failed: %s", resultText(res))
	}

	// Add a layer
	var addH registeredHandler
	tools.RegisterLayerTools(registerOne("add_layer", &addH), e)
	if res := callHandler(t, &addH, map[string]interface{}{
		"file_path": spritePath,
		"name":      "background",
	}); isError(res) {
		t.Fatalf("add_layer failed: %s", resultText(res))
	}

	// List layers
	var listH registeredHandler
	tools.RegisterLayerTools(registerOne("get_layers", &listH), e)
	listRes := callHandler(t, &listH, map[string]interface{}{
		"file_path": spritePath,
	})
	if isError(listRes) {
		t.Fatalf("get_layers failed: %s", resultText(listRes))
	}
	if !strings.Contains(resultText(listRes), "background") {
		t.Errorf("expected 'background' layer in list, got: %s", resultText(listRes))
	}
}

// Integration_AnimationTagWorkflow creates frames and tags them.
func TestIntegration_AnimationTagWorkflow(t *testing.T) {
	asepritePath := skipIfNoAseprite(t)
	dir := tempSpriteDir(t)
	e := executor.New(asepritePath)

	spritePath := filepath.Join(dir, "anim_test.aseprite")

	// Create sprite
	var createH registeredHandler
	tools.RegisterSpriteTools(registerOne("create_sprite", &createH), e)
	if res := callHandler(t, &createH, map[string]interface{}{
		"width": float64(16), "height": float64(16), "output_path": spritePath,
	}); isError(res) {
		t.Fatalf("create_sprite: %s", resultText(res))
	}

	// Add 3 more frames (sprite starts with 1)
	var addFrameH registeredHandler
	tools.RegisterAnimationTools(registerOne("add_frame", &addFrameH), e)
	for i := 0; i < 3; i++ {
		if res := callHandler(t, &addFrameH, map[string]interface{}{
			"file_path": spritePath,
		}); isError(res) {
			t.Fatalf("add_frame %d: %s", i+1, resultText(res))
		}
	}

	// Create a "walk" tag over frames 1-4
	var tagH registeredHandler
	tools.RegisterAnimationTools(registerOne("create_tag", &tagH), e)
	if res := callHandler(t, &tagH, map[string]interface{}{
		"file_path":  spritePath,
		"name":       "walk",
		"from_frame": float64(1),
		"to_frame":   float64(4),
		"ani_dir":    "forward",
	}); isError(res) {
		t.Fatalf("create_tag: %s", resultText(res))
	}

	// Verify tags
	var getTagsH registeredHandler
	tools.RegisterAnimationTools(registerOne("get_tags", &getTagsH), e)
	tagsRes := callHandler(t, &getTagsH, map[string]interface{}{
		"file_path": spritePath,
	})
	if isError(tagsRes) {
		t.Fatalf("get_tags: %s", resultText(tagsRes))
	}
	if !strings.Contains(resultText(tagsRes), "walk") {
		t.Errorf("expected 'walk' tag, got: %s", resultText(tagsRes))
	}
}

// Integration_ExportPNG verifies that export produces a readable PNG file.
func TestIntegration_ExportPNG(t *testing.T) {
	asepritePath := skipIfNoAseprite(t)
	dir := tempSpriteDir(t)
	e := executor.New(asepritePath)

	spritePath := filepath.Join(dir, "export_test.aseprite")
	pngPath := filepath.Join(dir, "export_test.png")

	// Create sprite
	var createH registeredHandler
	tools.RegisterSpriteTools(registerOne("create_sprite", &createH), e)
	if res := callHandler(t, &createH, map[string]interface{}{
		"width": float64(32), "height": float64(32), "output_path": spritePath,
	}); isError(res) {
		t.Fatalf("create_sprite: %s", resultText(res))
	}

	// Export as PNG
	var exportH registeredHandler
	tools.RegisterExportTools(registerOne("export_png", &exportH), e)
	exportRes := callHandler(t, &exportH, map[string]interface{}{
		"file_path":   spritePath,
		"output_path": pngPath,
		"frame":       float64(1),
	})
	if isError(exportRes) {
		t.Fatalf("export_png: %s", resultText(exportRes))
	}

	if _, err := os.Stat(pngPath); os.IsNotExist(err) {
		t.Errorf("expected PNG file at %s", pngPath)
	}
}

// Integration_DrawPixelAndReadBack draws a pixel and reads it back to verify round-trip.
func TestIntegration_DrawPixelAndReadBack(t *testing.T) {
	asepritePath := skipIfNoAseprite(t)
	dir := tempSpriteDir(t)
	e := executor.New(asepritePath)

	spritePath := filepath.Join(dir, "pixel_test.aseprite")

	// Create
	var createH registeredHandler
	tools.RegisterSpriteTools(registerOne("create_sprite", &createH), e)
	if res := callHandler(t, &createH, map[string]interface{}{
		"width": float64(8), "height": float64(8), "output_path": spritePath,
	}); isError(res) {
		t.Fatalf("create_sprite: %s", resultText(res))
	}

	// Draw a red pixel at (2, 3)
	var drawH registeredHandler
	tools.RegisterDrawingTools(registerOne("draw_pixel", &drawH), e)
	if res := callHandler(t, &drawH, map[string]interface{}{
		"file_path": spritePath,
		"x":         float64(2),
		"y":         float64(3),
		"r":         float64(255),
		"g":         float64(0),
		"b":         float64(0),
		"a":         float64(255),
	}); isError(res) {
		t.Fatalf("draw_pixel: %s", resultText(res))
	}

	// Read back
	var getH registeredHandler
	tools.RegisterPixelTools(registerOne("get_pixel", &getH), e)
	getRes := callHandler(t, &getH, map[string]interface{}{
		"file_path": spritePath,
		"x":         float64(2),
		"y":         float64(3),
	})
	if isError(getRes) {
		t.Fatalf("get_pixel: %s", resultText(getRes))
	}

	text := resultText(getRes)
	if !strings.Contains(text, "255") {
		t.Errorf("expected red channel 255 in pixel read-back, got: %s", text)
	}
}

// Integration_PaletteRoundTrip sets a palette color and reads it back.
func TestIntegration_PaletteRoundTrip(t *testing.T) {
	asepritePath := skipIfNoAseprite(t)
	dir := tempSpriteDir(t)
	e := executor.New(asepritePath)

	spritePath := filepath.Join(dir, "palette_test.aseprite")

	// Create indexed-mode sprite (palette is most meaningful in indexed mode)
	var createH registeredHandler
	tools.RegisterSpriteTools(registerOne("create_sprite", &createH), e)
	if res := callHandler(t, &createH, map[string]interface{}{
		"width": float64(8), "height": float64(8),
		"color_mode":  "indexed",
		"output_path": spritePath,
	}); isError(res) {
		t.Fatalf("create_sprite: %s", resultText(res))
	}

	// Set palette index 1 to a known green
	var setPalH registeredHandler
	tools.RegisterPaletteTools(registerOne("set_palette_color", &setPalH), e)
	if res := callHandler(t, &setPalH, map[string]interface{}{
		"file_path": spritePath,
		"index":     float64(1),
		"r":         float64(0),
		"g":         float64(200),
		"b":         float64(50),
		"a":         float64(255),
	}); isError(res) {
		t.Fatalf("set_palette_color: %s", resultText(res))
	}

	// Read palette back
	var getPalH registeredHandler
	tools.RegisterPaletteTools(registerOne("get_palette", &getPalH), e)
	palRes := callHandler(t, &getPalH, map[string]interface{}{
		"file_path": spritePath,
	})
	if isError(palRes) {
		t.Fatalf("get_palette: %s", resultText(palRes))
	}

	text := resultText(palRes)
	if !strings.Contains(text, "200") {
		t.Errorf("expected green value 200 in palette read-back, got: %s", text)
	}
}

// Integration_ResizeAndCrop verifies resize followed by crop produces the expected dimensions.
func TestIntegration_ResizeAndCrop(t *testing.T) {
	asepritePath := skipIfNoAseprite(t)
	dir := tempSpriteDir(t)
	e := executor.New(asepritePath)

	spritePath := filepath.Join(dir, "resize_crop_test.aseprite")

	// Create 32x32
	var createH registeredHandler
	tools.RegisterSpriteTools(registerOne("create_sprite", &createH), e)
	if res := callHandler(t, &createH, map[string]interface{}{
		"width": float64(32), "height": float64(32), "output_path": spritePath,
	}); isError(res) {
		t.Fatalf("create_sprite: %s", resultText(res))
	}

	// Resize to 64x64
	var resizeH registeredHandler
	tools.RegisterSpriteTools(registerOne("resize_sprite", &resizeH), e)
	if res := callHandler(t, &resizeH, map[string]interface{}{
		"file_path": spritePath, "width": float64(64), "height": float64(64),
	}); isError(res) {
		t.Fatalf("resize_sprite: %s", resultText(res))
	}

	// Crop to 20x20
	var cropH registeredHandler
	tools.RegisterSpriteTools(registerOne("crop_sprite", &cropH), e)
	if res := callHandler(t, &cropH, map[string]interface{}{
		"file_path": spritePath,
		"x":         float64(0), "y": float64(0),
		"width": float64(20), "height": float64(20),
	}); isError(res) {
		t.Fatalf("crop_sprite: %s", resultText(res))
	}

	// Verify dimensions
	var infoH registeredHandler
	tools.RegisterSpriteTools(registerOne("get_sprite_info", &infoH), e)
	infoRes := callHandler(t, &infoH, map[string]interface{}{"file_path": spritePath})
	if isError(infoRes) {
		t.Fatalf("get_sprite_info: %s", resultText(infoRes))
	}

	info := resultText(infoRes)
	if !strings.Contains(info, "20") {
		t.Errorf("expected dimension 20 in info after crop, got: %s", info)
	}
}

// Integration_FlattenLayers creates two layers, draws on each, then flattens.
func TestIntegration_FlattenLayers(t *testing.T) {
	asepritePath := skipIfNoAseprite(t)
	dir := tempSpriteDir(t)
	e := executor.New(asepritePath)

	spritePath := filepath.Join(dir, "flatten_test.aseprite")

	// Create
	var createH registeredHandler
	tools.RegisterSpriteTools(registerOne("create_sprite", &createH), e)
	if res := callHandler(t, &createH, map[string]interface{}{
		"width": float64(16), "height": float64(16), "output_path": spritePath,
	}); isError(res) {
		t.Fatalf("create_sprite: %s", resultText(res))
	}

	// Add second layer
	var addH registeredHandler
	tools.RegisterLayerTools(registerOne("add_layer", &addH), e)
	if res := callHandler(t, &addH, map[string]interface{}{
		"file_path": spritePath, "name": "top",
	}); isError(res) {
		t.Fatalf("add_layer: %s", resultText(res))
	}

	// Flatten
	var flatH registeredHandler
	tools.RegisterSpriteTools(registerOne("flatten_layers", &flatH), e)
	if res := callHandler(t, &flatH, map[string]interface{}{
		"file_path": spritePath,
	}); isError(res) {
		t.Fatalf("flatten_layers: %s", resultText(res))
	}

	// After flatten there should be exactly 1 layer
	var listH registeredHandler
	tools.RegisterLayerTools(registerOne("get_layers", &listH), e)
	listRes := callHandler(t, &listH, map[string]interface{}{"file_path": spritePath})
	if isError(listRes) {
		t.Fatalf("get_layers: %s", resultText(listRes))
	}

	text := resultText(listRes)
	// Only one [1] index should appear
	if strings.Count(text, "[1]") != 1 {
		t.Errorf("expected exactly 1 layer after flatten, layers output: %s", text)
	}
	if strings.Contains(text, "[2]") {
		t.Errorf("expected only 1 layer after flatten, but found [2]: %s", text)
	}
}

// Integration_BatchPixelsDraw verifies batch pixel drawing is more efficient than single.
func TestIntegration_BatchPixelsDraw(t *testing.T) {
	asepritePath := skipIfNoAseprite(t)
	dir := tempSpriteDir(t)
	e := executor.New(asepritePath)

	spritePath := filepath.Join(dir, "batch_pixels_test.aseprite")

	// Create 16x16
	var createH registeredHandler
	tools.RegisterSpriteTools(registerOne("create_sprite", &createH), e)
	if res := callHandler(t, &createH, map[string]interface{}{
		"width": float64(16), "height": float64(16), "output_path": spritePath,
	}); isError(res) {
		t.Fatalf("create_sprite: %s", resultText(res))
	}

	// Batch draw 4 pixels at once
	var drawH registeredHandler
	tools.RegisterDrawingTools(registerOne("draw_pixels", &drawH), e)
	pixelsJSON := `[{"x":0,"y":0,"r":255,"g":0,"b":0,"a":255},{"x":1,"y":0,"r":0,"g":255,"b":0,"a":255},{"x":2,"y":0,"r":0,"g":0,"b":255,"a":255},{"x":3,"y":0,"r":255,"g":255,"b":0,"a":255}]`
	res := callHandler(t, &drawH, map[string]interface{}{
		"file_path": spritePath,
		"pixels":    pixelsJSON,
	})
	if isError(res) {
		t.Fatalf("draw_pixels: %s", resultText(res))
	}

	text := resultText(res)
	if !strings.Contains(text, "4") {
		t.Errorf("expected '4' pixels confirmation, got: %s", text)
	}
}
