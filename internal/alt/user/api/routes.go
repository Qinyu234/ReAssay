package api

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"reassay/internal/alt/kernel/access"
	"reassay/internal/alt/kernel/configuration"
	"reassay/internal/alt/kernel/provider"
	"reassay/internal/alt/kernel/tape"
	"reassay/internal/alt/user/project"
	"reassay/internal/alt/user/workspace"
)

func (s *Server) serveHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/" || r.URL.Path == "/index.html" {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			writeFailure(w, failure("not_found", http.StatusNotFound, "The requested resource was not found."))
			return
		}
		s.serveIndex(w, r)
		return
	}
	if strings.HasPrefix(r.URL.Path, "/api/") {
		s.routeAPI(w, r)
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		writeFailure(w, failure("not_found", http.StatusNotFound, "The requested resource was not found."))
		return
	}
	s.serveAsset(w, r)
}

func (s *Server) routeAPI(w http.ResponseWriter, r *http.Request) {
	for _, values := range r.URL.Query() {
		if len(values) > 1 {
			writeFailure(w, failure("invalid_input", http.StatusBadRequest, "Duplicate query parameters are not allowed."))
			return
		}
	}
	segments := strings.Split(strings.TrimPrefix(r.URL.Path, "/api/"), "/")
	caller := callerFromContext(r.Context())
	if len(segments) == 1 && segments[0] == "health" && r.Method == http.MethodGet {
		writeJSON(w, http.StatusOK, map[string]any{"status": "ok", "version": s.version, "time": time.Now().UTC().Format(time.RFC3339Nano)})
		return
	}
	if len(segments) == 1 && segments[0] == "system" && r.Method == http.MethodGet {
		writeJSON(w, http.StatusOK, map[string]any{"version": s.version, "token_required": true})
		return
	}
	if len(segments) >= 1 && segments[0] == "workspaces" {
		s.routeWorkspaces(w, r, segments, caller)
		return
	}
	if len(segments) >= 1 && segments[0] == "operations" {
		s.routeOperations(w, r, segments, caller)
		return
	}
	if len(segments) >= 1 && segments[0] == "projects" {
		s.routeProjects(w, r, segments, caller)
		return
	}
	if len(segments) >= 1 && segments[0] == "configurations" {
		s.routeConfigurations(w, r, segments, caller)
		return
	}
	if len(segments) >= 1 && segments[0] == "sessions" {
		s.routeSessions(w, r, segments, caller)
		return
	}
	writeFailure(w, failure("not_found", http.StatusNotFound, "The requested resource was not found."))
}

func (s *Server) routeWorkspaces(w http.ResponseWriter, r *http.Request, segments []string, caller access.Caller) {
	if len(segments) == 1 && r.Method == http.MethodGet {
		items, err := s.workspaces.List(r.Context(), caller)
		if err != nil {
			writeFailure(w, err)
			return
		}
		if items == nil {
			items = []workspace.Workspace{}
		}
		writeJSON(w, http.StatusOK, map[string]any{"items": items})
		return
	}
	if len(segments) == 1 && r.Method == http.MethodPost {
		var input createWorkspaceInput
		if err := decodeJSON(w, r, &input, false); err != nil {
			writeFailure(w, err)
			return
		}
		item, err := s.workspaces.Register(r.Context(), caller, workspace.Registration{Name: input.Name, Root: input.Root})
		if err != nil {
			writeFailure(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, item)
		return
	}
	if len(segments) == 2 && r.Method == http.MethodGet {
		item, err := s.workspaces.Get(r.Context(), caller, segments[1])
		if err != nil {
			writeFailure(w, err)
			return
		}
		writeJSON(w, http.StatusOK, item)
		return
	}
	if len(segments) == 3 && segments[2] == "operations" && r.Method == http.MethodPost {
		var input workspaceOperationInput
		if err := decodeJSON(w, r, &input, false); err != nil {
			writeFailure(w, err)
			return
		}
		item, err := s.workspaces.Execute(r.Context(), caller, segments[1], input.Source)
		if err != nil {
			writeFailure(w, err)
			return
		}
		writeJSON(w, http.StatusOK, item)
		return
	}
	if len(segments) == 3 && segments[2] == "operations" && r.Method == http.MethodGet {
		after, limit, err := pagination(r, 0, 50, 200)
		if err != nil {
			writeFailure(w, err)
			return
		}
		page, err := s.workspaces.OperationPageCursor(r.Context(), caller, segments[1], after, limit)
		if err != nil {
			writeFailure(w, err)
			return
		}
		if page.Items == nil {
			page.Items = []workspace.Operation{}
		}
		writeJSON(w, http.StatusOK, page)
		return
	}
	if len(segments) >= 4 && segments[2] == "files" && r.Method == http.MethodGet {
		relPath := strings.Join(segments[3:], "/")
		if relPath == "" {
			writeFailure(w, failure("invalid_input", http.StatusBadRequest, "A file path is required."))
			return
		}
		view, err := s.workspaces.File(r.Context(), caller, segments[1], relPath)
		if err != nil {
			writeFailure(w, err)
			return
		}
		writeJSON(w, http.StatusOK, view)
		return
	}
	writeFailure(w, failure("not_found", http.StatusNotFound, "The requested resource was not found."))
}

func (s *Server) routeOperations(w http.ResponseWriter, r *http.Request, segments []string, caller access.Caller) {
	if len(segments) == 2 && r.Method == http.MethodGet {
		item, err := s.workspaces.GetOperation(r.Context(), caller, segments[1])
		if err != nil {
			writeFailure(w, err)
			return
		}
		writeJSON(w, http.StatusOK, item)
		return
	}
	if len(segments) == 3 && segments[2] == "eligibility" && r.Method == http.MethodGet {
		item, err := s.workspaces.Eligibility(r.Context(), caller, segments[1])
		if err != nil {
			writeFailure(w, err)
			return
		}
		writeJSON(w, http.StatusOK, item)
		return
	}
	if len(segments) == 3 && segments[2] == "undo" && r.Method == http.MethodPost {
		var input struct{}
		if err := decodeJSON(w, r, &input, true); err != nil {
			writeFailure(w, err)
			return
		}
		item, err := s.workspaces.Undo(r.Context(), caller, segments[1])
		if err != nil {
			writeFailure(w, err)
			return
		}
		writeJSON(w, http.StatusOK, item)
		return
	}
	writeFailure(w, failure("not_found", http.StatusNotFound, "The requested resource was not found."))
}

func (s *Server) routeProjects(w http.ResponseWriter, r *http.Request, segments []string, caller access.Caller) {
	if len(segments) == 1 && r.Method == http.MethodGet {
		items, err := s.projects.List(r.Context(), caller)
		if err != nil {
			writeFailure(w, err)
			return
		}
		if items == nil {
			items = []project.Project{}
		}
		writeJSON(w, http.StatusOK, map[string]any{"items": items})
		return
	}
	if len(segments) == 1 && r.Method == http.MethodPost {
		var input createProjectInput
		if err := decodeJSON(w, r, &input, false); err != nil {
			writeFailure(w, err)
			return
		}
		item, err := s.projects.Create(r.Context(), caller, project.ProjectInput{Name: input.Name, Description: input.Description})
		if err != nil {
			writeFailure(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, item)
		return
	}
	if len(segments) == 2 && r.Method == http.MethodGet {
		item, err := s.projects.Get(r.Context(), caller, segments[1])
		if err != nil {
			writeFailure(w, err)
			return
		}
		writeJSON(w, http.StatusOK, item)
		return
	}
	if len(segments) == 2 && r.Method == http.MethodPatch {
		var input createProjectInput
		if err := decodeJSON(w, r, &input, false); err != nil {
			writeFailure(w, err)
			return
		}
		item, err := s.projects.Update(r.Context(), caller, segments[1], project.ProjectInput{Name: input.Name, Description: input.Description})
		if err != nil {
			writeFailure(w, err)
			return
		}
		writeJSON(w, http.StatusOK, item)
		return
	}
	if len(segments) == 3 && segments[2] == "members" && r.Method == http.MethodPost {
		var input projectMemberInput
		if err := decodeJSON(w, r, &input, false); err != nil {
			writeFailure(w, err)
			return
		}
		item, err := s.projects.AddMember(r.Context(), caller, segments[1], input.WorkspaceID, input.Position)
		if err != nil {
			writeFailure(w, err)
			return
		}
		writeJSON(w, http.StatusOK, item)
		return
	}
	if len(segments) == 4 && segments[2] == "members" && r.Method == http.MethodDelete {
		item, err := s.projects.RemoveMember(r.Context(), caller, segments[1], segments[3])
		if err != nil {
			writeFailure(w, err)
			return
		}
		writeJSON(w, http.StatusOK, item)
		return
	}
	if len(segments) == 3 && segments[2] == "workflow" && r.Method == http.MethodPost {
		var input projectWorkflowInput
		if err := decodeJSON(w, r, &input, false); err != nil {
			writeFailure(w, err)
			return
		}
		item, err := s.projects.ReplaceWorkflow(r.Context(), caller, segments[1], input.ConfigurationID, input.Revision)
		if err != nil {
			writeFailure(w, err)
			return
		}
		writeJSON(w, http.StatusOK, item)
		return
	}
	writeFailure(w, failure("not_found", http.StatusNotFound, "The requested resource was not found."))
}

func (s *Server) routeConfigurations(w http.ResponseWriter, r *http.Request, segments []string, caller access.Caller) {
	if len(segments) == 1 && r.Method == http.MethodGet {
		items, err := s.configurations.List(r.Context(), caller)
		if err != nil {
			writeFailure(w, err)
			return
		}
		if items == nil {
			items = []configuration.Configuration{}
		}
		writeJSON(w, http.StatusOK, map[string]any{"items": items})
		return
	}
	if len(segments) == 1 && r.Method == http.MethodPost {
		var input createConfigurationInput
		if err := decodeJSON(w, r, &input, false); err != nil {
			writeFailure(w, err)
			return
		}
		item, err := s.configurations.Create(r.Context(), caller, input.Name, input.Revision)
		if err != nil {
			writeFailure(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, item)
		return
	}
	if len(segments) == 2 && r.Method == http.MethodGet {
		item, err := s.configurations.Get(r.Context(), caller, segments[1])
		if err != nil {
			writeFailure(w, err)
			return
		}
		writeJSON(w, http.StatusOK, item)
		return
	}
	if len(segments) == 3 && segments[2] == "revisions" && r.Method == http.MethodPost {
		var input configuration.RevisionInput
		if err := decodeJSON(w, r, &input, false); err != nil {
			writeFailure(w, err)
			return
		}
		item, err := s.configurations.AddRevision(r.Context(), caller, segments[1], input)
		if err != nil {
			writeFailure(w, err)
			return
		}
		writeJSON(w, http.StatusOK, item)
		return
	}
	writeFailure(w, failure("not_found", http.StatusNotFound, "The requested resource was not found."))
}

func (s *Server) routeSessions(w http.ResponseWriter, r *http.Request, segments []string, caller access.Caller) {
	if len(segments) == 1 && r.Method == http.MethodGet {
		projectIDs := make([]string, 0, 1)
		if values, exists := r.URL.Query()["project_id"]; exists {
			if len(values) != 1 {
				writeFailure(w, failure("invalid_input", http.StatusBadRequest, "The project filter is invalid."))
				return
			}
			projectID := values[0]
			if projectID != "" {
				if _, err := s.projects.Get(r.Context(), caller, projectID); err != nil {
					writeFailure(w, err)
					return
				}
			}
			projectIDs = append(projectIDs, projectID)
		}
		items, err := s.tapes.List(r.Context(), caller, projectIDs...)
		if err != nil {
			writeFailure(w, err)
			return
		}
		if items == nil {
			items = []tape.Session{}
		}
		writeJSON(w, http.StatusOK, map[string]any{"items": items})
		return
	}
	if len(segments) == 1 && r.Method == http.MethodPost {
		var input createSessionInput
		if err := decodeJSON(w, r, &input, false); err != nil {
			writeFailure(w, err)
			return
		}
		item, err := s.tapes.Create(r.Context(), caller, tape.CreateInput{Title: input.Title, ProjectID: input.ProjectID, WorkspaceID: input.WorkspaceID, ParentID: input.ParentID, LineageKind: input.LineageKind, LineageSeq: input.LineageSeq})
		if err != nil {
			writeFailure(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, item)
		return
	}
	if len(segments) == 2 && r.Method == http.MethodGet {
		item, err := s.tapes.Get(r.Context(), caller, segments[1])
		if err != nil {
			writeFailure(w, err)
			return
		}
		writeJSON(w, http.StatusOK, item)
		return
	}
	if len(segments) == 3 && segments[2] == "events" && r.Method == http.MethodGet {
		after, limit, err := pagination(r, 0, 100, 1000)
		if err != nil {
			writeFailure(w, err)
			return
		}
		item, err := s.tapes.Read(r.Context(), caller, segments[1], tape.EventRange{After: after, Limit: limit})
		if err != nil {
			writeFailure(w, err)
			return
		}
		writeJSON(w, http.StatusOK, item)
		return
	}
	if len(segments) == 3 && segments[2] == "grep" && r.Method == http.MethodGet {
		query := r.URL.Query().Get("q")
		limit, err := queryLimit(r, 100, 100)
		if err != nil {
			writeFailure(w, err)
			return
		}
		items, err := s.tapes.Grep(r.Context(), caller, segments[1], query, limit)
		if err != nil {
			writeFailure(w, err)
			return
		}
		if items == nil {
			items = []tape.Match{}
		}
		writeJSON(w, http.StatusOK, map[string]any{"items": items})
		return
	}
	if len(segments) == 3 && segments[2] == "append" && r.Method == http.MethodPost {
		var input appendSessionInput
		if err := decodeJSON(w, r, &input, false); err != nil {
			writeFailure(w, err)
			return
		}
		item, err := s.tapes.Append(r.Context(), caller, segments[1], tape.AppendInput{ExpectedSeq: input.ExpectedSeq, Kind: input.Kind, Content: input.Content})
		if err != nil {
			writeFailure(w, err)
			return
		}
		writeJSON(w, http.StatusOK, item)
		return
	}
	if len(segments) == 3 && segments[2] == "send" && r.Method == http.MethodPost {
		var input sendSessionInput
		if err := decodeJSON(w, r, &input, false); err != nil {
			writeFailure(w, err)
			return
		}
		session, err := s.tapes.Get(r.Context(), caller, segments[1])
		if err != nil {
			writeFailure(w, err)
			return
		}
		effectiveWorkspace := input.WorkspaceID
		if effectiveWorkspace == "" {
			effectiveWorkspace = session.WorkspaceID
		}
		ctx, cancel := context.WithTimeout(r.Context(), s.turnRunDeadline)
		defer cancel()
		ctx = tape.WithTraceparent(ctx, traceparentFromContext(r.Context()))
		ctx = context.WithValue(ctx, workspaceContextKey{}, effectiveWorkspace)
		item, err := s.tapes.SendWithExecutor(ctx, caller, segments[1], tape.SendInput{ExpectedSeq: input.ExpectedSeq, IdempotencyKey: input.IdempotencyKey, ConfigurationID: input.ConfigurationID, ConfigurationRevision: input.ConfigurationRevision, WorkspaceID: input.WorkspaceID, Content: input.Content}, s.executeTool)
		if err != nil {
			writeFailure(w, err)
			return
		}
		writeJSON(w, http.StatusOK, item)
		return
	}
	if len(segments) == 3 && segments[2] == "archive" && r.Method == http.MethodPost {
		var input struct{}
		if err := decodeJSON(w, r, &input, true); err != nil {
			writeFailure(w, err)
			return
		}
		item, err := s.tapes.Archive(r.Context(), caller, segments[1])
		if err != nil {
			writeFailure(w, err)
			return
		}
		writeJSON(w, http.StatusOK, item)
		return
	}
	writeFailure(w, failure("not_found", http.StatusNotFound, "The requested resource was not found."))
}

func (s *Server) executeTool(ctx context.Context, caller access.Caller, call provider.ToolCall) (tape.ToolResult, access.Decision, error) {
	denied := access.Decision{Outcome: access.OutcomeDenied, ReasonCode: "invalid_tool"}
	if call.Name != "workspace.execute" && call.Name != "filesystem.execute" {
		return tape.ToolResult{}, denied, nil
	}
	source, err := tape.ValidateToolArguments(call.Arguments)
	if err != nil {
		return tape.ToolResult{}, denied, nil
	}
	workspaceID := workspaceFromContext(ctx)
	if workspaceID == "" {
		return tape.ToolResult{}, denied, nil
	}
	operation, err := s.workspaces.Execute(ctx, caller, workspaceID, source)
	if err != nil {
		return tape.ToolResult{}, access.Decision{Outcome: access.OutcomeDenied, ReasonCode: "invalid_command"}, nil
	}
	data, _ := json.Marshal(operation)
	return tape.ToolResult{Content: string(data), OperationID: operation.ID}, operation.Decision, nil
}

func pagination(r *http.Request, defaultAfter uint64, defaultLimit, maximum int) (uint64, int, error) {
	query := r.URL.Query()
	after := defaultAfter
	limit := defaultLimit
	if values, exists := query["after"]; exists {
		if len(values) != 1 {
			return 0, 0, failure("invalid_input", http.StatusBadRequest, "The after cursor is invalid.")
		}
		value, err := strconv.ParseUint(values[0], 10, 64)
		if err != nil {
			return 0, 0, failure("invalid_input", http.StatusBadRequest, "The after cursor is invalid.")
		}
		after = value
	}
	if values, exists := query["limit"]; exists {
		if len(values) != 1 {
			return 0, 0, failure("invalid_input", http.StatusBadRequest, "The limit is invalid.")
		}
		value, err := strconv.Atoi(values[0])
		if err != nil || value < 1 {
			return 0, 0, failure("invalid_input", http.StatusBadRequest, "The limit is invalid.")
		}
		if value > maximum {
			value = maximum
		}
		limit = value
	}
	return after, limit, nil
}

func queryLimit(r *http.Request, defaultLimit, maximum int) (int, error) {
	_, limit, err := pagination(r, 0, defaultLimit, maximum)
	return limit, err
}

func traceparentFromContext(ctx context.Context) string {
	return traceparentValue(ctx)
}
