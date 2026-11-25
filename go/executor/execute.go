package executor

import (
	"context"
	"strings"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"

	"reassay/agent"
	"reassay/llm"
	"reassay/perm"
	"reassay/telemetry"
)

func (e *Executor) Execute(ctx context.Context, capability perm.Capability, sessionID string, call Call) (Operation, Result) {
	ctx, span := telemetry.From(ctx).Start(ctx, "tool.execute", trace.SpanKindInternal,
		attribute.String("tool.name", call.Name),
		attribute.String("tool.call_id", call.ID),
		attribute.String("reassay.session_id", sessionID),
		attribute.String("session.id", sessionID),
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
		return agent.Result{Output: "executor has no filesystem", ExitCode: -1}
	}
	return agent.Execute(
		ctx, agent.FS{Manager: e.fs}, agent.Files{Manager: e.fs},
		llm.ToolCall{ID: call.ID, Name: call.Name, Arguments: call.Arguments},
	)
}

func deniedResult(op Operation) agent.Result {
	reason := op.Reason
	if strings.TrimSpace(reason) == "" {
		reason = "operation denied"
	}
	return agent.Result{Output: "permission denied: " + reason, ExitCode: -1}
}

func FormatResult(res agent.Result) string { return agent.FormatForModel(res) }
