package agent

// bash 之外的基础工具：读写文件、维护清单。
//
// 参数都是 JSON object，path 一律是世界根相对的路径，和 bash 里的 cd 无关。
// 写操作交给 FS manager，读走它的读路径；todo 属于会话，不碰世界。

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"reassay/filesystem"
	"reassay/llm"
	"reassay/store"
)

// TodoItem 是清单的一项。和会话日志里的是同一个类型。
type TodoItem = store.TodoItem

// maxTodoItems 是一张清单最多几项。
const maxTodoItems = 50

// Toolbox 是 bash 之外的基础工具：读写文件、维护清单。
type Toolbox interface {
	Read(ctx context.Context, path string, offset, limit int) Result
	Write(ctx context.Context, call, path, content string) Result
	Edit(ctx context.Context, call, path, old, new string) Result
	Todo(ctx context.Context, items []TodoItem) Result
}

// Files 是接 FS manager 的工具箱。写操作只把事件递过去；
// todo 连世界都不经过，它随着这一轮一起写进会话。
type Files struct {
	Manager *filesystem.Manager
}

// Read 读文本文件，不产生链记录。
func (f Files) Read(_ context.Context, path string, offset, limit int) Result {
	return fromReply(f.Manager.Read(path, offset, limit))
}

// Write 整文件写入。
func (f Files) Write(_ context.Context, call, path, content string) Result {
	return fromReply(f.Manager.Write(path, content, call))
}

// Edit 唯一替换。
func (f Files) Edit(_ context.Context, call, path, old, new string) Result {
	return fromReply(f.Manager.Edit(path, old, new, call))
}

// Todo 全量替换清单。
//
// 它不落世界，也**不立刻写会话**：一轮的事件是整批追加的，这里写会让时序
// 错位（清单跑到本轮提问前面）。调用方拿 Result.Todo 跟着这一轮一起写。
func (f Files) Todo(_ context.Context, items []TodoItem) Result {
	if len(items) > maxTodoItems {
		return Result{Output: fmt.Sprintf("todo: 最多 %d 项", maxTodoItems), ExitCode: 1}
	}
	fixed := make([]TodoItem, len(items))
	for index, item := range items {
		if strings.TrimSpace(item.Content) == "" {
			return Result{Output: "todo: content 不能为空", ExitCode: 1}
		}
		status, ok := normalizeStatus(item.Status)
		if !ok {
			return Result{Output: "todo: status 只能是 pending / in_progress / done", ExitCode: 1}
		}
		fixed[index] = TodoItem{Content: item.Content, Status: status}
	}
	return Result{Output: store.RenderTodo(fixed), Todo: fixed}
}

// normalizeStatus 把模型常用的同义写法折成三档。
//
// 模型写 `completed` 是习惯（PI 和 Claude 的清单都这么写）；为一个词让它
// 白跑一轮不值得，认下来、存成规范值就行。
func normalizeStatus(status string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "pending", "todo", "open":
		return "pending", true
	case "in_progress", "in-progress", "doing", "active":
		return "in_progress", true
	case "done", "completed", "complete", "finished":
		return "done", true
	}
	return "", false
}

// fromReply 把 FS manager 的回复接成工具结果。错误接在已有输出后面。
func fromReply(reply filesystem.Reply) Result {
	res := Result{
		Output:   reply.Output,
		ExitCode: reply.Exit,
		Wall:     reply.Wall,
		Seq:      reply.Seq,
		Changed:  reply.Changed,
		Group:    reply.Group,
		Atoms:    reply.Atoms,
		Cwd:      reply.Cwd,
		Reads:    reply.Reads,
	}
	if reply.Err != nil {
		if res.Output != "" && !strings.HasSuffix(res.Output, "\n") {
			res.Output += "\n"
		}
		res.Output += reply.Err.Error()
	}
	return res
}

// —— 参数解析：每个工具一个小结构体，坏了就交回给模型 ——

type readArgs struct {
	Path   string `json:"path"`
	Offset int    `json:"offset"`
	Limit  int    `json:"limit"`
}

type writeArgs struct {
	Path    string `json:"path"`
	Content string `json:"content"`
}

type editArgs struct {
	Path string `json:"path"`
	Old  string `json:"old"`
	New  string `json:"new"`
}

type todoArgs struct {
	Items []TodoItem `json:"items"`
}

func parseRead(raw string) (path string, offset, limit int, err error) {
	var args readArgs
	if err := json.Unmarshal([]byte(raw), &args); err != nil {
		return "", 0, 0, err
	}
	if strings.TrimSpace(args.Path) == "" {
		return "", 0, 0, fmt.Errorf("path 是空的")
	}
	return args.Path, args.Offset, args.Limit, nil
}

func parseWrite(raw string) (path, content string, err error) {
	var args writeArgs
	if err := json.Unmarshal([]byte(raw), &args); err != nil {
		return "", "", err
	}
	if strings.TrimSpace(args.Path) == "" {
		return "", "", fmt.Errorf("path 是空的")
	}
	return args.Path, args.Content, nil
}

func parseEdit(raw string) (path, old, new string, err error) {
	var args editArgs
	if err := json.Unmarshal([]byte(raw), &args); err != nil {
		return "", "", "", err
	}
	if strings.TrimSpace(args.Path) == "" {
		return "", "", "", fmt.Errorf("path 是空的")
	}
	return args.Path, args.Old, args.New, nil
}

func parseTodo(raw string) ([]TodoItem, error) {
	var args todoArgs
	if err := json.Unmarshal([]byte(raw), &args); err != nil {
		return nil, err
	}
	return args.Items, nil
}

// —— 工具定义 ——

// ReadTool 是 read：带行号的正文，只读。
func ReadTool() llm.Tool {
	return llm.Tool{
		Name: "read",
		Description: "Read a text file from the workspace and return it with line numbers as '<line>\\t<text>'. " +
			"Paths are relative to the workspace root, with no cd: paths starting with a dot (.git, .env, .reassay), " +
			"absolute paths, drive letters and .. are rejected. " +
			"offset is the first line (1-based, default 1); limit defaults to 2000 lines and is capped at 2000. " +
			"At most 100KB is returned per call; a truncation note is appended when the file is longer. " +
			"Reading changes nothing and is not recorded in the reversible chain.",
		Parameters: json.RawMessage(`{
			"type": "object",
			"properties": {
				"path": {"type": "string", "description": "Workspace-relative path of the file to read"},
				"offset": {"type": "integer", "description": "First line to return, 1-based (default 1)"},
				"limit": {"type": "integer", "description": "Maximum number of lines (default 2000, max 2000)"}
			},
			"required": ["path"]
		}`),
	}
}

// WriteTool 是 write：整文件写入，一次调用就是一条可撤销的链记录。
func WriteTool() llm.Tool {
	return llm.Tool{
		Name: "write",
		Description: "Write a whole text file in the workspace, replacing it or creating it. " +
			"Content is written exactly as given: no newline is added and nothing is escaped. " +
			"Missing parent directories are created. " +
			"Paths are relative to the workspace root, with no cd: paths starting with a dot (.git, .env, .reassay), " +
			"absolute paths, drive letters and .. are rejected. " +
			"Each call is recorded in the reversible chain with its inverse: undo restores the old bytes, " +
			"or removes the file if it was newly created. Returns 'wrote <n> bytes to <path>'.",
		Parameters: json.RawMessage(`{
			"type": "object",
			"properties": {
				"path": {"type": "string", "description": "Workspace-relative path of the file to write"},
				"content": {"type": "string", "description": "Exact file content; written as-is"}
			},
			"required": ["path", "content"]
		}`),
	}
}

// EditTool 是 edit：唯一一处替换。
func EditTool() llm.Tool {
	return llm.Tool{
		Name: "edit",
		Description: "Replace the single occurrence of old with new in a text file in the workspace. " +
			"old must occur exactly once: if it is absent or occurs more than once, nothing is written and an error is returned. " +
			"Paths are relative to the workspace root, with no cd: paths starting with a dot (.git, .env, .reassay), " +
			"absolute paths, drive letters and .. are rejected. " +
			"Each call is recorded in the reversible chain with its inverse. Returns 'edited <path>'.",
		Parameters: json.RawMessage(`{
			"type": "object",
			"properties": {
				"path": {"type": "string", "description": "Workspace-relative path of the file to edit"},
				"old": {"type": "string", "description": "Exact text to replace; must occur exactly once"},
				"new": {"type": "string", "description": "Replacement text"}
			},
			"required": ["path", "old", "new"]
		}`),
	}
}

// TodoTool 是 todo：整张清单全量替换，只属于会话。
func TodoTool() llm.Tool {
	return llm.Tool{
		Name: "todo",
		Description: "Replace the whole todo list for this session. " +
			"items is the full list, not an increment: every call replaces the previous list and keeps the given order. " +
			"At most 50 items; content must be non-empty; status is pending, in_progress or done. " +
			"The list belongs to the session, not to the workspace: it is not undoable and creates no chain record. " +
			"Returns the rendered list, which is also shown to you again at the start of the next turn.",
		Parameters: json.RawMessage(`{
			"type": "object",
			"properties": {
				"items": {
					"type": "array",
					"description": "The full todo list; replaces the previous one",
					"items": {
						"type": "object",
						"properties": {
							"content": {"type": "string", "description": "What to do; must not be empty"},
							"status": {"type": "string", "enum": ["pending", "in_progress", "done"], "description": "Item status"}
						},
						"required": ["content", "status"]
					}
				}
			},
			"required": ["items"]
		}`),
	}
}

// Tools 是注册给模型的全部工具。
func Tools() []llm.Tool {
	return []llm.Tool{BashTool(), ReadTool(), WriteTool(), EditTool(), TodoTool()}
}
