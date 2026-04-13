package tools

import (
	"context"
	"fmt"
	"strings"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/rfsbsb/aseprite-mcp/executor"
	"github.com/rfsbsb/aseprite-mcp/lua"
)

// RegisterAnimationTools registers all frame and animation tag management tools.
func RegisterAnimationTools(register func(mcp.Tool, func(context.Context, mcp.CallToolRequest) (*mcp.CallToolResult, error)), exec *executor.Executor) {
	register(
		mcp.NewTool("add_frame",
			mcp.WithDescription("Add a new empty frame at the end of the animation (or at a specific position)."),
			mcp.WithString("file_path", mcp.Required(), mcp.Description("Absolute path to the sprite file")),
			mcp.WithNumber("at", mcp.Description("Insert position 1-based (default: append at end)")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return handleAddFrame(exec, req)
		},
	)

	register(
		mcp.NewTool("duplicate_frame",
			mcp.WithDescription("Duplicate an existing frame, copying all cel content."),
			mcp.WithString("file_path", mcp.Required(), mcp.Description("Absolute path to the sprite file")),
			mcp.WithNumber("frame", mcp.Required(), mcp.Description("Frame index to duplicate (1-based)")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return handleDuplicateFrame(exec, req)
		},
	)

	register(
		mcp.NewTool("delete_frame",
			mcp.WithDescription("Delete a frame from the animation."),
			mcp.WithString("file_path", mcp.Required(), mcp.Description("Absolute path to the sprite file")),
			mcp.WithNumber("frame", mcp.Required(), mcp.Description("Frame index to delete (1-based)")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return handleDeleteFrame(exec, req)
		},
	)

	register(
		mcp.NewTool("set_frame_duration",
			mcp.WithDescription("Set the display duration of a frame in milliseconds."),
			mcp.WithString("file_path", mcp.Required(), mcp.Description("Absolute path to the sprite file")),
			mcp.WithNumber("frame", mcp.Required(), mcp.Description("Frame index (1-based)")),
			mcp.WithNumber("duration_ms", mcp.Required(), mcp.Description("Duration in milliseconds (e.g. 100 for 10fps)")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return handleSetFrameDuration(exec, req)
		},
	)

	register(
		mcp.NewTool("create_tag",
			mcp.WithDescription("Create an animation tag spanning a range of frames. Tags are used to name animation sequences (e.g. 'walk', 'idle', 'run')."),
			mcp.WithString("file_path", mcp.Required(), mcp.Description("Absolute path to the sprite file")),
			mcp.WithString("name", mcp.Required(), mcp.Description("Tag name (e.g. 'walk', 'idle')")),
			mcp.WithNumber("from_frame", mcp.Required(), mcp.Description("First frame of the tag (1-based)")),
			mcp.WithNumber("to_frame", mcp.Required(), mcp.Description("Last frame of the tag (1-based)")),
			mcp.WithString("ani_dir", mcp.Description("Animation direction: forward (default), reverse, or pingpong")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return handleCreateTag(exec, req)
		},
	)

	register(
		mcp.NewTool("delete_tag",
			mcp.WithDescription("Delete an animation tag by name."),
			mcp.WithString("file_path", mcp.Required(), mcp.Description("Absolute path to the sprite file")),
			mcp.WithString("name", mcp.Required(), mcp.Description("Tag name to delete")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return handleDeleteTag(exec, req)
		},
	)

	register(
		mcp.NewTool("get_frames",
			mcp.WithDescription("List all frames in a sprite with their duration in milliseconds."),
			mcp.WithString("file_path", mcp.Required(), mcp.Description("Absolute path to the sprite file")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return handleGetFrames(exec, req)
		},
	)

	register(
		mcp.NewTool("get_tags",
			mcp.WithDescription("List all animation tags in a sprite with their frame ranges and direction."),
			mcp.WithString("file_path", mcp.Required(), mcp.Description("Absolute path to the sprite file")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return handleGetTags(exec, req)
		},
	)
}

func handleAddFrame(exec *executor.Executor, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	filePath, err := requireString(req, "file_path")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	at := optInt(req, "at", 0)

	b := lua.NewBuilder()
	b.OpenSprite("spr", filePath)
	b.Line(`if not spr then error("failed to open sprite") end`)
	b.BeginTransaction("add frame")
	if at > 0 {
		b.Linef(`spr:newEmptyFrame(%d)`, at)
	} else {
		b.Line(`spr:newEmptyFrame()`)
	}
	b.EndTransaction()
	b.SaveAs("spr", filePath)
	b.Close("spr")

	if _, execErr := exec.RunScript(b.Build()); execErr != nil {
		return mcp.NewToolResultError(execErr.Error()), nil
	}

	return mcp.NewToolResultText("Frame added"), nil
}

func handleDuplicateFrame(exec *executor.Executor, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	filePath, err := requireString(req, "file_path")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	frame, err := requireInt(req, "frame")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	b := lua.NewBuilder()
	b.OpenSprite("spr", filePath)
	b.Line(`if not spr then error("failed to open sprite") end`)
	b.BeginTransaction("duplicate frame")
	b.Linef(`spr:newFrame(%d)`, frame)
	b.EndTransaction()
	b.SaveAs("spr", filePath)
	b.Close("spr")

	if _, execErr := exec.RunScript(b.Build()); execErr != nil {
		return mcp.NewToolResultError(execErr.Error()), nil
	}

	return mcp.NewToolResultText(fmt.Sprintf("Frame %d duplicated", frame)), nil
}

func handleDeleteFrame(exec *executor.Executor, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	filePath, err := requireString(req, "file_path")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	frame, err := requireInt(req, "frame")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	b := lua.NewBuilder()
	b.OpenSprite("spr", filePath)
	b.Line(`if not spr then error("failed to open sprite") end`)
	b.Line(`if #spr.frames <= 1 then error("cannot delete the only frame") end`)
	b.BeginTransaction("delete frame")
	b.Linef(`spr:deleteFrame(spr.frames[%d])`, frame)
	b.EndTransaction()
	b.SaveAs("spr", filePath)
	b.Close("spr")

	if _, execErr := exec.RunScript(b.Build()); execErr != nil {
		return mcp.NewToolResultError(execErr.Error()), nil
	}

	return mcp.NewToolResultText(fmt.Sprintf("Frame %d deleted", frame)), nil
}

func handleSetFrameDuration(exec *executor.Executor, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	filePath, err := requireString(req, "file_path")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	frame, err := requireInt(req, "frame")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	durationMs, err := requireInt(req, "duration_ms")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	if durationMs <= 0 {
		return mcp.NewToolResultError("duration_ms must be greater than 0"), nil
	}

	b := lua.NewBuilder()
	b.OpenSprite("spr", filePath)
	b.Line(`if not spr then error("failed to open sprite") end`)
	b.BeginTransaction("set frame duration")
	b.Linef(`spr.frames[%d].duration = %d`, frame, durationMs)
	b.EndTransaction()
	b.SaveAs("spr", filePath)
	b.Close("spr")

	if _, execErr := exec.RunScript(b.Build()); execErr != nil {
		return mcp.NewToolResultError(execErr.Error()), nil
	}

	return mcp.NewToolResultText(fmt.Sprintf("Frame %d duration set to %dms", frame, durationMs)), nil
}

func handleCreateTag(exec *executor.Executor, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	filePath, err := requireString(req, "file_path")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	name, err := requireString(req, "name")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	fromFrame, err := requireInt(req, "from_frame")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}
	toFrame, err := requireInt(req, "to_frame")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	aniDir := strings.ToLower(optString(req, "ani_dir", "forward"))
	var aniDirLua string
	switch aniDir {
	case "reverse":
		aniDirLua = "AniDir.REVERSE"
	case "pingpong":
		aniDirLua = "AniDir.PING_PONG"
	default:
		aniDirLua = "AniDir.FORWARD"
	}

	b := lua.NewBuilder()
	b.OpenSprite("spr", filePath)
	b.Line(`if not spr then error("failed to open sprite") end`)
	b.BeginTransaction("create tag")
	// Aseprite tags are 0-based internally but newTag takes 1-based frame numbers
	b.Linef(`local tag = spr:newTag(%d, %d)`, fromFrame, toFrame)
	b.Linef(`tag.name = "%s"`, lua.EscapeLua(name))
	b.Linef(`tag.aniDir = %s`, aniDirLua)
	b.EndTransaction()
	b.SaveAs("spr", filePath)
	b.Close("spr")

	if _, execErr := exec.RunScript(b.Build()); execErr != nil {
		return mcp.NewToolResultError(execErr.Error()), nil
	}

	return mcp.NewToolResultText(fmt.Sprintf("Tag %q created (frames %d-%d, dir: %s)", name, fromFrame, toFrame, aniDir)), nil
}

func handleDeleteTag(exec *executor.Executor, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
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
	b.BeginTransaction("delete tag")
	b.Linef(`spr:deleteTag("%s")`, lua.EscapeLua(name))
	b.EndTransaction()
	b.SaveAs("spr", filePath)
	b.Close("spr")

	if _, execErr := exec.RunScript(b.Build()); execErr != nil {
		return mcp.NewToolResultError(execErr.Error()), nil
	}

	return mcp.NewToolResultText(fmt.Sprintf("Tag %q deleted", name)), nil
}

func handleGetFrames(exec *executor.Executor, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	filePath, err := requireString(req, "file_path")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	scriptTemplate := fmt.Sprintf(`
local spr = app.open("%s")
if not spr then error("failed to open sprite") end
local result = { frames = {} }
for i, f in ipairs(spr.frames) do
  table.insert(result.frames, { index = i, duration_ms = f.duration })
end
spr:close()
`, lua.EscapeLua(filePath)) + `
local __f = io.open("{{RESULT_FILE}}", "w")
if __f then __f:write(json.encode(result)) __f:close() end
`

	var data struct {
		Frames []map[string]interface{} `json:"frames"`
	}
	if err := exec.RunScriptWithResult(scriptTemplate, &data); err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	var sb strings.Builder
	for _, f := range data.Frames {
		sb.WriteString(fmt.Sprintf("  [%.0f] %vms\n", f["index"], f["duration_ms"]))
	}

	return mcp.NewToolResultText(fmt.Sprintf("Frames (%d total):\n%s", len(data.Frames), sb.String())), nil
}

func handleGetTags(exec *executor.Executor, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
	filePath, err := requireString(req, "file_path")
	if err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	scriptTemplate := fmt.Sprintf(`
local spr = app.open("%s")
if not spr then error("failed to open sprite") end
local result = { tags = {} }
for i, tag in ipairs(spr.tags) do
  local dir = "forward"
  if tag.aniDir == AniDir.REVERSE then dir = "reverse"
  elseif tag.aniDir == AniDir.PING_PONG then dir = "pingpong"
  end
  table.insert(result.tags, {
    index      = i,
    name       = tag.name,
    from_frame = tag.fromFrame.frameNumber,
    to_frame   = tag.toFrame.frameNumber,
    ani_dir    = dir,
  })
end
spr:close()
`, lua.EscapeLua(filePath)) + `
local __f = io.open("{{RESULT_FILE}}", "w")
if __f then __f:write(json.encode(result)) __f:close() end
`

	var data struct {
		Tags []map[string]interface{} `json:"tags"`
	}
	if err := exec.RunScriptWithResult(scriptTemplate, &data); err != nil {
		return mcp.NewToolResultError(err.Error()), nil
	}

	if len(data.Tags) == 0 {
		return mcp.NewToolResultText("No tags found"), nil
	}

	var sb strings.Builder
	for _, t := range data.Tags {
		sb.WriteString(fmt.Sprintf("  %q  frames %.0f-%.0f  dir=%s\n",
			t["name"], t["from_frame"], t["to_frame"], t["ani_dir"]))
	}

	return mcp.NewToolResultText(fmt.Sprintf("Tags (%d):\n%s", len(data.Tags), sb.String())), nil
}
