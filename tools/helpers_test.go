package tools_test

import (
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/rfsbsb/aseprite-mcp/tools"
)

// makeRequest builds a CallToolRequest with the given arguments map.
// It is used as a test helper across all tool tests.
func makeRequest(args map[string]interface{}) mcp.CallToolRequest {
	req := mcp.CallToolRequest{}
	req.Params.Arguments = args
	return req
}

// --- clampColor ---

func TestClampColor(t *testing.T) {
	cases := []struct {
		input int
		want  int
	}{
		{0, 0},
		{255, 255},
		{128, 128},
		{-1, 0},
		{256, 255},
		{1000, 255},
		{-100, 0},
	}
	for _, tc := range cases {
		got := tools.ClampColor(tc.input)
		if got != tc.want {
			t.Errorf("ClampColor(%d) = %d, want %d", tc.input, got, tc.want)
		}
	}
}

// --- isValidColorMode ---

func TestIsValidColorMode(t *testing.T) {
	valid := []string{"RGB", "GRAYSCALE", "INDEXED", "rgb", "grayscale", "indexed", "Rgb"}
	for _, m := range valid {
		if !tools.IsValidColorMode(m) {
			t.Errorf("expected %q to be valid", m)
		}
	}
	invalid := []string{"", "cmyk", "hsl", "rgba", "unknown"}
	for _, m := range invalid {
		if tools.IsValidColorMode(m) {
			t.Errorf("expected %q to be invalid", m)
		}
	}
}

// --- requireString ---

func TestRequireString_Present(t *testing.T) {
	req := makeRequest(map[string]interface{}{"key": "value"})
	got, err := tools.RequireString(req, "key")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != "value" {
		t.Errorf("got %q, want %q", got, "value")
	}
}

func TestRequireString_Missing(t *testing.T) {
	req := makeRequest(map[string]interface{}{})
	_, err := tools.RequireString(req, "key")
	if err == nil {
		t.Fatal("expected error for missing key")
	}
}

func TestRequireString_EmptyValue(t *testing.T) {
	req := makeRequest(map[string]interface{}{"key": "   "})
	_, err := tools.RequireString(req, "key")
	if err == nil {
		t.Fatal("expected error for blank string")
	}
}

func TestRequireString_WrongType(t *testing.T) {
	req := makeRequest(map[string]interface{}{"key": 123.0})
	_, err := tools.RequireString(req, "key")
	if err == nil {
		t.Fatal("expected error for non-string type")
	}
}

// --- requireInt ---

func TestRequireInt_Present(t *testing.T) {
	req := makeRequest(map[string]interface{}{"n": float64(42)})
	got, err := tools.RequireInt(req, "n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != 42 {
		t.Errorf("got %d, want 42", got)
	}
}

func TestRequireInt_Missing(t *testing.T) {
	req := makeRequest(map[string]interface{}{})
	_, err := tools.RequireInt(req, "n")
	if err == nil {
		t.Fatal("expected error for missing key")
	}
}

func TestRequireInt_WrongType(t *testing.T) {
	req := makeRequest(map[string]interface{}{"n": "notanumber"})
	_, err := tools.RequireInt(req, "n")
	if err == nil {
		t.Fatal("expected error for wrong type")
	}
}

func TestRequireInt_FloatTruncation(t *testing.T) {
	req := makeRequest(map[string]interface{}{"n": float64(3.9)})
	got, err := tools.RequireInt(req, "n")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// float64 truncates toward zero
	if got != 3 {
		t.Errorf("got %d, want 3", got)
	}
}

// --- optString ---

func TestOptString_Present(t *testing.T) {
	req := makeRequest(map[string]interface{}{"k": "hello"})
	got := tools.OptString(req, "k", "default")
	if got != "hello" {
		t.Errorf("got %q, want %q", got, "hello")
	}
}

func TestOptString_Missing(t *testing.T) {
	req := makeRequest(map[string]interface{}{})
	got := tools.OptString(req, "k", "default")
	if got != "default" {
		t.Errorf("got %q, want %q", got, "default")
	}
}

func TestOptString_BlankFallsBack(t *testing.T) {
	req := makeRequest(map[string]interface{}{"k": "   "})
	got := tools.OptString(req, "k", "fallback")
	if got != "fallback" {
		t.Errorf("got %q, want %q", got, "fallback")
	}
}

// --- optInt ---

func TestOptInt_Present(t *testing.T) {
	req := makeRequest(map[string]interface{}{"n": float64(7)})
	got := tools.OptInt(req, "n", 99)
	if got != 7 {
		t.Errorf("got %d, want 7", got)
	}
}

func TestOptInt_Missing(t *testing.T) {
	req := makeRequest(map[string]interface{}{})
	got := tools.OptInt(req, "n", 99)
	if got != 99 {
		t.Errorf("got %d, want 99", got)
	}
}

// --- optBool ---

func TestOptBool_True(t *testing.T) {
	req := makeRequest(map[string]interface{}{"flag": true})
	got := tools.OptBool(req, "flag", false)
	if !got {
		t.Error("expected true")
	}
}

func TestOptBool_False(t *testing.T) {
	req := makeRequest(map[string]interface{}{"flag": false})
	got := tools.OptBool(req, "flag", true)
	if got {
		t.Error("expected false")
	}
}

func TestOptBool_Missing(t *testing.T) {
	req := makeRequest(map[string]interface{}{})
	got := tools.OptBool(req, "flag", true)
	if !got {
		t.Error("expected fallback true")
	}
}
