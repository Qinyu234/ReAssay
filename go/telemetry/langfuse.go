package telemetry

import "encoding/json"

func langfuseAttributes(name string, attrs map[string]string) map[string]string {
	out := make(map[string]string)
	sessionID := firstNonEmpty(attrs["session.id"], attrs["reassay.session_id"])
	if sessionID != "" {
		out["langfuse.session.id"] = sessionID
		if attrs["session.id"] == "" {
			out["session.id"] = sessionID
		}
	}
	switch name {
	case "session.send":
		out["langfuse.trace.name"] = "session.send"
		out["langfuse.observation.type"] = "span"
	case "model.chat":
		out["langfuse.observation.type"] = "generation"
		out["gen_ai.operation.name"] = "chat"
		model := firstNonEmpty(attrs["gen_ai.response.model"], attrs["response.model"], attrs["gen_ai.request.model"])
		if model != "" {
			out["gen_ai.response.model"] = model
		}
		if details := langfuseUsageDetails(attrs); details != "" {
			out["langfuse.observation.usage_details"] = details
		}
	case "tool.execute":
		out["langfuse.observation.type"] = "tool"
		tool := firstNonEmpty(attrs["tool.name"], attrs["tool"])
		if tool != "" {
			if raw, err := json.Marshal(map[string]string{"tool": tool}); err == nil {
				out["langfuse.observation.input"] = string(raw)
			}
		}
	default:
		out["langfuse.observation.type"] = "span"
	}
	return out
}
