# CLAUDE.md — Aseprite MCP Server

## Project Overview

This is a **Model Context Protocol (MCP) server** written in Go that exposes Aseprite's pixel art capabilities to AI assistants (Claude, etc.).

It works by generating Lua scripts and executing them via Aseprite's headless CLI:
```
aseprite --batch --script <lua_file>
```

All sprite operations happen in batch (no GUI). Results are returned via JSON files written by the Lua script.

## Architecture

```
main.go                  → Entry point. Creates StdioServer, starts Listen loop.
config/config.go         → Reads ASEPRITE_PATH env var.
executor/executor.go     → Runs Lua scripts via Aseprite CLI, reads JSON results.
lua/templates.go         → Builder pattern for constructing Lua scripts safely.
server/server.go         → Creates MCPServer, registers all tool groups.
tools/
  sprite.go              → Sprite CRUD, resize, crop, flatten. Also has ALL shared helpers.
  layer.go               → Layer management (add, delete, opacity, blend, visibility).
  drawing.go             → Pixel drawing (draw_pixel, draw_pixels, line, rect, circle, fill).
  palette.go             → Palette get/set/load.
  animation.go           → Frames and animation tags.
  selection.go           → Selections (rect, all, deselect, invert, fill).
  transform.go           → Flip, rotate, scale.
  export.go              → PNG, GIF, spritesheet, layer export.
  pixels.go              → Read pixel data (get_pixel, get_pixels_region).
  generate.go            → Procedural generation (palette, gradient, stamp_tile, checkerboard, color_replace, outline).
  composite.go           → Composition helpers (duplicate_layer, paste_region, frame durations, rename layer, trim).
```

## Key Conventions

### Shared helpers live in `tools/sprite.go`
All argument extraction helpers (`requireString`, `requireInt`, `optString`, `optInt`, `optBool`) are defined **once** in `tools/sprite.go` and used across all tool files. Do not duplicate them.

### Arguments use `req.GetArguments()`
The `mcp-go` v0.47+ library has `Params.Arguments` typed as `any`. Always use:
```go
args := req.GetArguments() // returns map[string]any
```

### Lua safety
- Always use `lua.EscapeLua(path)` when embedding file paths in Lua strings.
- Wrap all mutations in `app.transaction()` via `b.BeginTransaction() / b.EndTransaction()`.
- Open, modify, save, then close every sprite — don't leave sprites open.

### Result passing (Lua → Go)
For tools that return data, the script writes JSON to a temp file using the `{{RESULT_FILE}}` placeholder:
```lua
local __f = io.open("{{RESULT_FILE}}", "w")
if __f then __f:write(json.encode(result)) __f:close() end
```
Then call `exec.RunScriptWithResult(scriptTemplate, &target)`.

### MCP stdio transport
- stdout is owned by the MCP protocol — **never log to stdout**.
- Use `log.SetOutput(os.Stderr)` (done in main.go).

## Tool Reference

### Sprite / Canvas
| Tool | Description |
|------|-------------|
| `create_sprite` | Create new sprite (width, height, color mode) |
| `open_sprite` | Open existing .aseprite/.png/.gif file |
| `save_sprite` | Save sprite in place or to new path |
| `save_sprite_copy` | Export copy without changing sprite's path |
| `get_sprite_info` | Query dimensions, color mode, layer/frame counts |
| `resize_sprite` | Resize canvas (stretches content) |
| `crop_sprite` | Crop to a rectangular region |
| `flatten_layers` | Merge all layers into one (destructive) |
| `trim_sprite` | Auto-crop canvas to non-transparent content bounds |

### Layer Management
| Tool | Description |
|------|-------------|
| `add_layer` | Add new layer (normal or group) |
| `delete_layer` | Delete layer by name |
| `duplicate_layer` | Duplicate layer with all cels to a new layer |
| `set_layer_name` | Rename a layer |
| `set_layer_opacity` | Set layer opacity 0–255 |
| `set_layer_blend_mode` | Set blend mode (normal, multiply, screen, overlay, …) |
| `set_layer_visibility` | Show/hide layer |
| `get_layers` | List layers with name, opacity, blend, visibility |

### Animation / Frames
| Tool | Description |
|------|-------------|
| `add_frame` | Add empty frame at end or specific position |
| `duplicate_frame` | Copy existing frame (with all cels) |
| `delete_frame` | Delete a frame |
| `set_frame_duration` | Set single frame duration (ms) |
| `set_frame_durations` | Set duration for a range of frames at once |
| `create_tag` | Create animation tag (forward/reverse/pingpong) |
| `delete_tag` | Delete tag by name |
| `get_frames` | List frames with durations |
| `get_tags` | List tags with frame ranges and direction |

### Drawing / Painting
| Tool | Description |
|------|-------------|
| `draw_pixel` | Draw a single pixel |
| `draw_pixels` | Batch draw pixels (inline JSON array) |
| `draw_pixels_from_file` | Batch draw pixels from a JSON file — use for large batches that exceed MCP message size |
| `draw_line` | Bresenham line between two points |
| `draw_rectangle` | Filled or outline rectangle |
| `draw_circle` | Filled or outline circle/ellipse |
| `draw_gradient` | Linear gradient fill (horizontal/vertical/diagonal) |
| `fill_area` | Flood fill (paint bucket) at seed point |
| `fill_checkerboard` | Fill region with 2-color checkerboard pattern |
| `fill_selection` | Fill active selection with solid color |
| `clear_layer` | Clear all pixels on a layer cel |

### Procedural Generation
| Tool | Description |
|------|-------------|
| `generate_palette` | Generate and apply a color palette from a base color (gradient, monochromatic, complementary, analogous, triadic) |
| `color_replace` | Replace pixels of one color with another (with tolerance) |
| `outline_layer` | Add 1-pixel outline around all non-transparent pixels |
| `stamp_tile` | Copy a tile region from one sprite and paste it into another — core tool for tileset assembly |

### Pixel Reading
| Tool | Description |
|------|-------------|
| `get_pixel` | Read single pixel RGBA |
| `get_pixels_region` | Read a rectangular region as a JSON pixel array |

### Palette
| Tool | Description |
|------|-------------|
| `get_palette` | Read all palette colors |
| `set_palette` | Replace entire palette |
| `set_palette_color` | Set a single palette entry |
| `load_palette` | Load palette from external file |

### Selection
| Tool | Description |
|------|-------------|
| `select_rectangle` | Create rectangular selection |
| `select_all` | Select entire canvas |
| `deselect` | Clear selection |
| `invert_selection` | Invert active selection |
| `fill_selection` | Fill selection with solid color |

### Transform
| Tool | Description |
|------|-------------|
| `flip_sprite` | Flip horizontally or vertically |
| `rotate_sprite` | Rotate 90/180/270° clockwise |
| `scale_sprite` | Scale to new dimensions (nearest-neighbor) |

### Composite / Workflow
| Tool | Description |
|------|-------------|
| `paste_region` | Paste pixels from a JSON file at an offset — write-side complement to `get_pixels_region` |

### Export
| Tool | Description |
|------|-------------|
| `export_png` | Export sprite or frame as PNG |
| `export_gif` | Export animated sprite as GIF |
| `export_spritesheet` | Export sprite sheet (horizontal/vertical/packed layout) |
| `export_layer_as_png` | Export single layer as PNG |

---

## Autonomous AI Workflow Patterns

These are the recommended tool sequences for common game art tasks. An AI agent should follow these patterns rather than improvising.

### Create a tileset from scratch
Before writing any pixels, plan the tileset fully in your head:
- **Canvas size**: total size = tile_size × grid_columns by tile_size × grid_rows. Tile size depends on the target resolution — 16×16 or 32×32 for low-res pixel art, 64×64 or 128×128 for high-DPI or detailed art.
- **Tile inventory**: decide every tile type before drawing (floor, wall, corner, background, hazard, prop, etc.). Unused space is wasted canvas.
- **Color palette**: establish the full palette before drawing any tile. All tiles must share the same palette for consistency. If the user provides a palette (as hex codes, RGB values, or a palette file), use it exactly — do not generate or modify colors. If no palette is provided, derive one from the theme using `generate_palette`.
- **Visual language**: pick one set of conventions (edge highlight direction, shadow color, accent color, detail density) and apply them uniformly across all tiles. Consistency is what makes a tileset feel cohesive rather than assembled.

Steps:
1. `create_sprite` — canvas sized to fit the full grid
2. Palette setup — **if the user provided a palette**: apply it with `set_palette` (full replacement) or `load_palette` (from file); **otherwise**: use `generate_palette` to derive one from the theme. Either way, the palette must be locked before any pixel work begins.
3. For each tile, working left-to-right, top-to-bottom in the grid:
   - Use `draw_rectangle` for base fills and structural shapes
   - Use `draw_pixels_from_file` for detailed or irregular pixel work — generate the pixel array programmatically (Python/Go) rather than hand-coding coordinates
   - Use `draw_line` for edges, borders, and linear details
   - Use `draw_gradient` or `fill_checkerboard` for surface texture
   - Use `draw_circle` sparingly for rounded details or decorative elements
4. `outline_layer` — only if the art style calls for explicit outlines
5. `export_png` or `export_spritesheet` — export for game engine

### Create an animated character sprite
1. `create_sprite` — e.g. 32×32
2. Palette setup — use `set_palette` / `load_palette` if the user provided one; otherwise `generate_palette` to derive from the character's theme
3. `draw_pixels_from_file` — draw base frame (generate pixel data externally via Go/Python)
4. `duplicate_frame` — for each animation frame
5. `draw_pixels_from_file` per frame — paint frame-specific content
6. `create_tag` — define animation tags (idle, run, jump, …)
7. `set_frame_durations` — set timing per tag range
8. `export_gif` or `export_spritesheet` — export

### Recolor / variant generation
1. `open_sprite` — load source sprite
2. `duplicate_layer` — preserve original
3. `color_replace` — swap palette colors (with tolerance for anti-aliasing)
4. `generate_palette` — optionally install new palette
5. `save_sprite` or `export_png` — save variant

### Assemble tileset from individual tile sprites
1. `create_sprite` — blank tileset canvas
2. For each tile sprite: `stamp_tile` — copy tile region into the tileset at the correct grid position
3. `export_png` — final tileset image

### Copy and reuse regions
1. `get_pixels_region` — read a region from sprite A into a JSON file
2. `paste_region` — write that region into sprite B at an offset

---

## Adding New Tools

1. Pick or create a `tools/<domain>.go` file.
2. Write a `Register<Domain>Tools(register, exec)` function.
3. Define the `mcp.NewTool(...)` descriptor.
4. Implement a handler that validates args, builds a Lua script via `lua.Builder`, runs it, returns `mcp.NewToolResultText(...)` or `mcp.NewToolResultError(...)`.
5. Call `tools.Register<Domain>Tools(registerFn, exec)` in `server/server.go`.

## Build & Run

```bash
go build -o build/aseprite-mcp .
ASEPRITE_PATH=/Applications/Aseprite.app/Contents/MacOS/aseprite ./build/aseprite-mcp
```

## Dependencies

- `github.com/mark3labs/mcp-go` — MCP protocol implementation
- Standard library only for everything else

## Git

Never perform git operations unless explicitly instructed by the user.

## Code Standards
- All code and comments in English
- Document all exported symbols
- No TODOs left in committed code
- Use `golang-pro` agent when implementing new features
