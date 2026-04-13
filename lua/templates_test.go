package lua_test

import (
	"strings"
	"testing"

	"github.com/rfsbsb/aseprite-mcp/lua"
)

// TestBuilderEmptyScript verifies that an empty builder produces an empty-ish script.
func TestBuilderEmptyScript(t *testing.T) {
	b := lua.NewBuilder()
	got := b.Build()
	// Build always appends a trailing newline
	if got != "\n" {
		t.Errorf("expected single newline for empty builder, got %q", got)
	}
}

// TestBuilderLine verifies that raw lines are appended correctly.
func TestBuilderLine(t *testing.T) {
	b := lua.NewBuilder()
	b.Line(`print("hello")`)
	b.Line(`print("world")`)

	got := b.Build()
	if !strings.Contains(got, `print("hello")`) {
		t.Errorf("expected first line in output, got: %s", got)
	}
	if !strings.Contains(got, `print("world")`) {
		t.Errorf("expected second line in output, got: %s", got)
	}
}

// TestBuilderLinef verifies formatted line expansion.
func TestBuilderLinef(t *testing.T) {
	b := lua.NewBuilder()
	b.Linef(`local x = %d`, 42)

	got := b.Build()
	if !strings.Contains(got, "local x = 42") {
		t.Errorf("expected formatted line, got: %s", got)
	}
}

// TestBuilderNewSprite verifies that NewSprite produces valid Lua.
func TestBuilderNewSprite(t *testing.T) {
	cases := []struct {
		name      string
		varName   string
		w, h      int
		colorMode string
		wantFrag  string
	}{
		{
			name:      "rgb mode",
			varName:   "spr",
			w:         32,
			h:         32,
			colorMode: "rgb",
			wantFrag:  `local spr = Sprite(32, 32, ColorMode.RGB)`,
		},
		{
			name:      "grayscale mode lowercased input",
			varName:   "s",
			w:         16,
			h:         8,
			colorMode: "grayscale",
			wantFrag:  `local s = Sprite(16, 8, ColorMode.GRAYSCALE)`,
		},
		{
			name:      "indexed mode already uppercase",
			varName:   "img",
			w:         64,
			h:         64,
			colorMode: "INDEXED",
			wantFrag:  `local img = Sprite(64, 64, ColorMode.INDEXED)`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			b := lua.NewBuilder()
			b.NewSprite(tc.varName, tc.w, tc.h, tc.colorMode)
			got := b.Build()
			if !strings.Contains(got, tc.wantFrag) {
				t.Errorf("expected %q in output\ngot: %s", tc.wantFrag, got)
			}
		})
	}
}

// TestBuilderOpenSprite verifies that file paths are embedded correctly.
func TestBuilderOpenSprite(t *testing.T) {
	b := lua.NewBuilder()
	b.OpenSprite("spr", "/tmp/my sprite.aseprite")
	got := b.Build()

	// Path should appear inside a string literal
	if !strings.Contains(got, `"/tmp/my sprite.aseprite"`) {
		t.Errorf("expected path in output, got: %s", got)
	}
}

// TestBuilderSaveAs verifies SaveAs Lua emission.
func TestBuilderSaveAs(t *testing.T) {
	b := lua.NewBuilder()
	b.SaveAs("spr", "/output/file.aseprite")
	got := b.Build()

	if !strings.Contains(got, `spr:saveAs("/output/file.aseprite")`) {
		t.Errorf("unexpected output: %s", got)
	}
}

// TestBuilderSaveCopyAs verifies SaveCopyAs Lua emission.
func TestBuilderSaveCopyAs(t *testing.T) {
	b := lua.NewBuilder()
	b.SaveCopyAs("spr", "/export/copy.png")
	got := b.Build()

	if !strings.Contains(got, `spr:saveCopyAs("/export/copy.png")`) {
		t.Errorf("unexpected output: %s", got)
	}
}

// TestBuilderClose verifies Close Lua emission.
func TestBuilderClose(t *testing.T) {
	b := lua.NewBuilder()
	b.Close("spr")
	got := b.Build()

	if !strings.Contains(got, `spr:close()`) {
		t.Errorf("unexpected output: %s", got)
	}
}

// TestBuilderTransaction verifies that transaction blocks are opened and closed.
func TestBuilderTransaction(t *testing.T) {
	b := lua.NewBuilder()
	b.BeginTransaction("my op")
	b.Line(`-- work here`)
	b.EndTransaction()
	got := b.Build()

	if !strings.Contains(got, `app.transaction("my op", function()`) {
		t.Errorf("expected transaction open, got: %s", got)
	}
	if !strings.Contains(got, `end)`) {
		t.Errorf("expected transaction close, got: %s", got)
	}
}

// TestBuilderWriteResultJSON verifies the result-file emission pattern.
func TestBuilderWriteResultJSON(t *testing.T) {
	b := lua.NewBuilder()
	b.WriteResultJSON("/tmp/result.json")
	got := b.Build()

	if !strings.Contains(got, `io.open("/tmp/result.json", "w")`) {
		t.Errorf("expected file open, got: %s", got)
	}
	if !strings.Contains(got, `json.encode(result)`) {
		t.Errorf("expected json.encode call, got: %s", got)
	}
}

// TestBuilderChaining verifies that all builder methods return *Builder for chaining.
func TestBuilderChaining(t *testing.T) {
	// This test will fail to compile if any method does not return *Builder.
	script := lua.NewBuilder().
		NewSprite("spr", 16, 16, "rgb").
		BeginTransaction("test").
		Line(`-- noop`).
		EndTransaction().
		SaveAs("spr", "/tmp/out.aseprite").
		Close("spr").
		Build()

	if script == "" {
		t.Error("expected non-empty script")
	}
}

// TestEscapeLua verifies that special Lua characters are escaped properly.
func TestEscapeLua(t *testing.T) {
	cases := []struct {
		input string
		want  string
	}{
		{`normal`, `normal`},
		{`with "quotes"`, `with \"quotes\"`},
		{`with\backslash`, `with\\backslash`},
		{`C:\Users\bob\file.lua`, `C:\\Users\\bob\\file.lua`},
		{`say "hi" and go\home`, `say \"hi\" and go\\home`},
	}

	for _, tc := range cases {
		t.Run(tc.input, func(t *testing.T) {
			got := lua.EscapeLua(tc.input)
			if got != tc.want {
				t.Errorf("EscapeLua(%q) = %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}

// TestColorRGBA verifies the color expression builder.
func TestColorRGBA(t *testing.T) {
	cases := []struct {
		r, g, b, a int
		want       string
	}{
		{255, 0, 0, 255, "Color{r=255,g=0,b=0,a=255}"},
		{0, 128, 0, 128, "Color{r=0,g=128,b=0,a=128}"},
		{0, 0, 0, 0, "Color{r=0,g=0,b=0,a=0}"},
	}

	for _, tc := range cases {
		got := lua.ColorRGBA(tc.r, tc.g, tc.b, tc.a)
		if got != tc.want {
			t.Errorf("ColorRGBA(%d,%d,%d,%d) = %q, want %q", tc.r, tc.g, tc.b, tc.a, got, tc.want)
		}
	}
}

// TestBuilderCompleteSprite verifies a full canonical sprite creation script.
func TestBuilderCompleteSprite(t *testing.T) {
	b := lua.NewBuilder()
	b.NewSprite("spr", 32, 32, "rgb")
	b.BeginTransaction("init")
	b.Line(`spr.layers[1].name = "background"`)
	b.EndTransaction()
	b.SaveAs("spr", "/out/sprite.aseprite")
	b.Close("spr")

	got := b.Build()

	wantFragments := []string{
		"Sprite(32, 32, ColorMode.RGB)",
		`app.transaction("init", function()`,
		`spr.layers[1].name = "background"`,
		"end)",
		`spr:saveAs("/out/sprite.aseprite")`,
		"spr:close()",
	}

	for _, frag := range wantFragments {
		if !strings.Contains(got, frag) {
			t.Errorf("expected fragment %q in script\nfull script:\n%s", frag, got)
		}
	}
}
