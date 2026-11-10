package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// Minimal agent: a planner produces registered instructions; each step goes
// through Admit + the single executor door. Scripted planner needs no model.
// Model planner asks the Network-event model for a JSON string array of
// instructions, then runs them the same way.

type agentRequest struct {
	Planner      string   `json:"planner"` // scripted | model
	Instructions []string `json:"instructions"`
	Prompt       string   `json:"prompt"`
	User         string   `json:"user"`
	MaxSteps     int      `json:"max_steps"`
}

type agentStep struct {
	Index       int            `json:"index"`
	Instruction string         `json:"instruction"`
	Manifest    string         `json:"manifest,omitempty"`
	Effect      string         `json:"effect"`
	CallID      string         `json:"call_id,omitempty"`
	Detail      string         `json:"detail,omitempty"`
	Out         string         `json:"out,omitempty"`
	Frame       string         `json:"frame,omitempty"`
	Error       string         `json:"error,omitempty"`
}

type agentReport struct {
	RunID    string      `json:"run_id"`
	Planner  string      `json:"planner"`
	Steps    []agentStep `json:"steps"`
	Stopped  int         `json:"stopped_at"` // -1 = finished
	OK       bool        `json:"ok"`
	Detail   string      `json:"detail,omitempty"`
}

const maxAgentSteps = 32

func (s *Server) handleAgentRuns(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "method_not_allowed"})
		return
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, maxRequestBody))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "unreadable_body"})
		return
	}
	var req agentRequest
	if err := json.Unmarshal(body, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "bad_json", "detail": err.Error()})
		return
	}
	report, status, err := s.runAgent(req)
	if err != nil {
		writeJSON(w, status, map[string]any{"error": err.Error(), "report": report})
		return
	}
	writeJSON(w, http.StatusOK, report)
}

func (s *Server) runAgent(req agentRequest) (agentReport, int, error) {
	planner := strings.TrimSpace(req.Planner)
	if planner == "" {
		planner = "scripted"
	}
	user := strings.TrimSpace(req.User)
	if user == "" {
		user = "local"
	}
	max := req.MaxSteps
	if max <= 0 || max > maxAgentSteps {
		max = maxAgentSteps
	}

	l, c := s.Clock.Next(s.Now())
	runID := "agent-" + FormatHLC(l, c)
	report := agentReport{RunID: runID, Planner: planner, Stopped: -1}

	var texts []string
	switch planner {
	case "scripted":
		texts = trimInstructionList(req.Instructions)
		if len(texts) == 0 {
			return report, http.StatusBadRequest, fmt.Errorf("scripted planner needs instructions")
		}
	case "model":
		prompt := strings.TrimSpace(req.Prompt)
		if prompt == "" {
			return report, http.StatusBadRequest, fmt.Errorf("model planner needs prompt")
		}
		planned, err := s.planWithModel(runID, user, prompt)
		if err != nil {
			report.Detail = err.Error()
			return report, http.StatusBadGateway, err
		}
		texts = planned
	default:
		return report, http.StatusBadRequest, fmt.Errorf("unknown planner %q (scripted|model)", planner)
	}
	if len(texts) > max {
		texts = texts[:max]
	}

	for i, text := range texts {
		inst, err := s.Admit(text)
		if err != nil {
			report.Steps = append(report.Steps, agentStep{
				Index: i, Instruction: text, Effect: "bad_instruction", Error: err.Error(),
			})
			report.Stopped = i
			report.Detail = err.Error()
			return report, http.StatusBadRequest, err
		}
		out, err := s.invoke(Invocation{
			User:       user,
			Capability: inst.Capability,
			Manifest:   inst.Manifest,
			Run:        runID,
			Step:       i + 1,
			Origin:     "agent",
		}, text, inst.Args, inst.Meta)
		step := agentStep{
			Index: i, Instruction: text, Manifest: inst.Manifest,
			Effect: string(out.Effect), CallID: out.CallID, Detail: out.Detail,
			Frame: out.Frame,
		}
		if len(out.Out) > 0 {
			step.Out = string(out.Out)
		}
		if err != nil {
			step.Error = err.Error()
			report.Steps = append(report.Steps, step)
			report.Stopped = i
			report.Detail = err.Error()
			return report, http.StatusOK, nil
		}
		report.Steps = append(report.Steps, step)
		if out.Effect != EffectOK {
			// deny/fail/closed stop the agent; history already holds the step
			report.Stopped = i
			report.Detail = out.Detail
			if out.Detail == "" {
				report.Detail = out.Effect
			}
			return report, http.StatusOK, nil
		}
	}
	report.OK = true
	return report, http.StatusOK, nil
}

func (s *Server) planWithModel(runID, user, prompt string) ([]string, error) {
	planPrompt := "You are a Reassay planner. Reply with ONLY a JSON array of instruction strings " +
		"in the Reassay grammar (e.g. [\"read a.md\", \"write b.md \\\"hi\\\"\"]). No markdown.\n\nTask:\n" + prompt
	quoted, err := QuoteArgument(planPrompt)
	if err != nil {
		return nil, err
	}
	text := "model " + quoted
	inst, err := s.Admit(text)
	if err != nil {
		return nil, err
	}
	out, err := s.invoke(Invocation{
		User: user, Capability: inst.Capability, Manifest: inst.Manifest,
		Run: runID, Step: 0, Origin: "agent-plan",
	}, text, inst.Args, inst.Meta)
	if err != nil {
		return nil, err
	}
	if out.Effect != EffectOK {
		return nil, fmt.Errorf("model plan %s: %s", out.Effect, out.Detail)
	}
	return parsePlannedInstructions(string(out.Out))
}

func parsePlannedInstructions(modelOut string) ([]string, error) {
	// Model capability prefixes a status header; take the last JSON array.
	start := strings.LastIndex(modelOut, "[")
	end := strings.LastIndex(modelOut, "]")
	if start < 0 || end <= start {
		return nil, fmt.Errorf("model reply has no JSON instruction array")
	}
	var texts []string
	if err := json.Unmarshal([]byte(modelOut[start:end+1]), &texts); err != nil {
		return nil, fmt.Errorf("model reply is not a string array: %w", err)
	}
	texts = trimInstructionList(texts)
	if len(texts) == 0 {
		return nil, fmt.Errorf("model returned no instructions")
	}
	return texts, nil
}

func trimInstructionList(in []string) []string {
	out := make([]string, 0, len(in))
	for _, line := range in {
		line = strings.TrimSpace(line)
		if line != "" {
			out = append(out, line)
		}
	}
	return out
}

