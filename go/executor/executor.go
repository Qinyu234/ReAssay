package executor

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/user"
	"path/filepath"
	"strings"
	"time"

	"reassay/agent"
	"reassay/bash"
	"reassay/filesystem"
	"reassay/hlc"
	"reassay/kernel"
	"reassay/llm"
	"reassay/perm"
	"reassay/telemetry"
	"reassay/world"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

type Result = agent.Result

type Config struct {
	Root              string
	Owner             string
	Project           string
	AllowIrreversible bool
	Now               func() time.Time
	Capability        *perm.Capability
}

type Executor struct {
	world             *world.World
	chain             *world.Chain
	fs                *filesystem.Manager
	clock             *hlc.Clock
	now               func() time.Time
	allowIrreversible bool
	capability        *perm.Capability
}

type Tool struct {
	Name        string
	Description string
	Parameters  json.RawMessage
}

func Open(cfg Config) (*Executor, error) {
	if cfg.Root == "" {
		return nil, errors.New("executor: 必须给出世界根")
	}
	k, err := kernel.Open(cfg.Root)
	if err != nil {
		return nil, fmt.Errorf("executor: 打开内核：%w", err)
	}
	mount, err := resolveMount(cfg.Owner, cfg.Project, cfg.Root)
	if err != nil {
		return nil, fmt.Errorf("executor: %w", err)
	}
	manager, err := filesystem.New(k.World(), k.Chain(), mount)
	if err != nil {
		return nil, fmt.Errorf("executor: 起不了 FS manager：%w", err)
	}
	clock, err := hlc.Open(k.World().State())
	if err != nil {
		return nil, fmt.Errorf("executor: 打不开逻辑时钟：%w", err)
	}
	manager.Clock = clock
	now := cfg.Now
	if now == nil {
		now = time.Now
	}
	e := &Executor{
		world: k.World(), chain: k.Chain(), fs: manager, clock: clock,
		now: now, allowIrreversible: cfg.AllowIrreversible,
	}
	if cfg.Capability != nil {
		capability := *cfg.Capability
		e.capability = &capability
	}
	return e, nil
}

func (e *Executor) World() *world.World { return e.world }

func (e *Executor) Chain() *world.Chain { return e.chain }

func (e *Executor) Capability(sessionID string) (perm.Capability, error) {
	if e.capability != nil {
		return *e.capability, nil
	}
	return localCapability(sessionID)
}

func (e *Executor) Tools() []Tool {
	tools := agent.Tools()
	out := make([]Tool, 0, len(tools))
	for _, tool := range tools {
		out = append(out, Tool{
			Name: tool.Name, Description: tool.Description, Parameters: tool.Parameters,
		})
	}
	return out
}

func (e *Executor) Execute(ctx context.Context, capability perm.Capability, sessionID string, call Call) (Operation, Result) {
	ctx, span := telemetry.From(ctx).Start(ctx, "tool.execute", trace.SpanKindInternal,
		attribute.String("tool.name", call.Name),
		attribute.String("tool.call_id", call.ID),
		attribute.String("reassay.session_id", sessionID),
	)
	defer span.End()

	op, err := e.plan(capability, sessionID, call)
	op.TraceID, op.SpanID = telemetry.TraceIDs(ctx)
	span.SetAttributes(
		attribute.Bool("reassay.denied", op.Denied),
		attribute.String("reassay.reversibility", op.Reversibility),
	)
	if err != nil || op.Denied {
		if err != nil {
			span.RecordError(err)
		}
		span.SetStatus(codes.Error, op.Reason)
		return op, deniedResult(op)
	}
	result := e.run(ctx, call)
	span.SetAttributes(attribute.Int("reassay.exit_code", result.ExitCode))
	if result.ExitCode != 0 {
		span.SetStatus(codes.Error, "tool failed")
	}
	return op, result
}

func (e *Executor) run(ctx context.Context, call Call) agent.Result {
	if e.fs == nil {
		return agent.Result{Output: "执行器没有文件系统", ExitCode: -1}
	}
	return agent.Execute(
		ctx,
		agent.FS{Manager: e.fs},
		agent.Files{Manager: e.fs},
		llm.ToolCall{ID: call.ID, Name: call.Name, Arguments: call.Arguments},
	)
}

func deniedResult(op Operation) agent.Result {
	reason := op.Reason
	if strings.TrimSpace(reason) == "" {
		reason = "操作被拒绝"
	}
	return agent.Result{Output: "权限拒绝：" + reason, ExitCode: -1}
}

func FormatResult(res agent.Result) string { return agent.FormatForModel(res) }

func resolveMount(owner, project, root string) (bash.Mount, error) {
	if owner == "" {
		owner = defaultOwner()
	}
	if project == "" {
		absolute, err := filepath.Abs(root)
		if err != nil {
			absolute = filepath.Clean(root)
		}
		project = filepath.Base(absolute)
	}
	if !validMountName(owner) {
		return bash.Mount{}, fmt.Errorf("-owner %q 不合法：只允许字母数字、- 和 _，不能为空，也不能是 . 或 ..", owner)
	}
	if !validMountName(project) {
		return bash.Mount{}, fmt.Errorf("-project %q 不合法：只允许字母数字、- 和 _，不能为空，也不能是 . 或 ..", project)
	}
	return bash.Mount{Owner: owner, Project: project}, nil
}

func defaultOwner() string {
	if current, err := user.Current(); err == nil {
		name := current.Username
		if index := strings.LastIndexAny(name, `\/`); index >= 0 {
			name = name[index+1:]
		}
		if validMountName(name) {
			return name
		}
	}
	return "me"
}

func validMountName(name string) bool {
	if name == "" || name == "." || name == ".." {
		return false
	}
	for _, r := range name {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_':
		default:
			return false
		}
	}
	return true
}
