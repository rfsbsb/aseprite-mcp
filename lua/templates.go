// Package lua provides helpers for building Lua scripts that drive Aseprite
// via its scripting API. All generated scripts are designed to run in batch
// (headless) mode via: aseprite --batch --script <file>
package lua

import (
	"fmt"
	"strings"
)

// Builder accumulates Lua source lines and exposes helpers that map closely
// to the Aseprite Lua API so callers can compose scripts without raw string
// manipulation.
type Builder struct {
	lines []string
}

// NewBuilder creates an empty Builder.
func NewBuilder() *Builder {
	return &Builder{}
}

// Line appends a raw Lua line to the script.
func (b *Builder) Line(lua string) *Builder {
	b.lines = append(b.lines, lua)
	return b
}

// Linef appends a formatted Lua line using fmt.Sprintf.
func (b *Builder) Linef(format string, args ...interface{}) *Builder {
	return b.Line(fmt.Sprintf(format, args...))
}

// OpenSprite emits code that opens an existing sprite file.
// The sprite is bound to the local variable named varName.
func (b *Builder) OpenSprite(varName, filePath string) *Builder {
	return b.Linef(`local %s = app.open("%s")`, varName, escapeLua(filePath))
}

// NewSprite emits code that creates a new sprite.
// colorMode should be one of: "RGB", "GRAYSCALE", "INDEXED".
func (b *Builder) NewSprite(varName string, width, height int, colorMode string) *Builder {
	return b.Linef(`local %s = Sprite(%d, %d, ColorMode.%s)`, varName, width, height, strings.ToUpper(colorMode))
}

// SaveAs emits code to save a sprite to a file path.
func (b *Builder) SaveAs(spriteVar, filePath string) *Builder {
	return b.Linef(`%s:saveAs("%s")`, spriteVar, escapeLua(filePath))
}

// SaveCopyAs emits code to export a copy of the sprite without changing its filename.
func (b *Builder) SaveCopyAs(spriteVar, filePath string) *Builder {
	return b.Linef(`%s:saveCopyAs("%s")`, spriteVar, escapeLua(filePath))
}

// Close emits code to close the sprite.
func (b *Builder) Close(spriteVar string) *Builder {
	return b.Linef(`%s:close()`, spriteVar)
}

// BeginTransaction wraps subsequent operations in a single undo transaction.
// Must be followed by EndTransaction.
func (b *Builder) BeginTransaction(label string) *Builder {
	return b.Linef(`app.transaction("%s", function()`, escapeLua(label))
}

// EndTransaction closes a transaction block.
func (b *Builder) EndTransaction() *Builder {
	return b.Line(`end)`)
}

// WriteResultJSON emits code that serialises a Lua table as JSON and writes it
// to resultFilePath. The script must have already built the table in a variable
// called "result".
func (b *Builder) WriteResultJSON(resultFilePath string) *Builder {
	b.Linef(`local __f = io.open("%s", "w")`, escapeLua(resultFilePath))
	b.Line(`if __f then`)
	b.Line(`  __f:write(json.encode(result))`)
	b.Line(`  __f:close()`)
	b.Line(`end`)
	return b
}

// Build returns the complete Lua script as a string.
func (b *Builder) Build() string {
	return strings.Join(b.lines, "\n") + "\n"
}

// escapeLua escapes backslashes and double-quotes in a string so it is safe
// to embed inside a double-quoted Lua string literal.
func escapeLua(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `"`, `\"`)
	return s
}

// EscapeLua is the exported version of escapeLua, used by tool packages.
func EscapeLua(s string) string {
	return escapeLua(s)
}

// ColorRGBA returns a Lua expression that constructs an Aseprite Color from
// r, g, b, a components (each 0-255).
func ColorRGBA(r, g, b, a int) string {
	return fmt.Sprintf("Color{r=%d,g=%d,b=%d,a=%d}", r, g, b, a)
}
