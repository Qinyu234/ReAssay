package main

import (
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
)

type pendingReg struct {
	Tier         string
	ID           string
	Version      string
	Params       string
	Abstraction  string
	InheritsFrom string
	Caps         string
	Channel      string
	Effect       string
	Target       string
	AuthRef      string
	Supersedes   string
}

func (s *Server) renderRegistry(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "GET only", http.StatusMethodNotAllowed)
		return
	}
	view := s.assayView()
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	tier := strings.TrimSpace(r.URL.Query().Get("tier"))
	store := strings.TrimSpace(r.URL.Query().Get("store"))
	if editID := strings.TrimSpace(r.URL.Query().Get("edit")); editID != "" {
		if m, ok := s.Registry.GetUser(editID); ok {
			view.RegistryEdit = &m
		}
	}
	view.RegistryList = s.Registry.Filter(q, tier, store)
	view.RegistryQuery = q
	view.RegistryTier = tier
	view.RegistryStore = store
	s.renderHTML(w, "registry", view)
}

func (s *Server) registerManifest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST only", http.StatusMethodNotAllowed)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	tier := r.FormValue("tier")
	channel := strings.TrimSpace(r.FormValue("channel"))
	authRef := strings.TrimSpace(r.FormValue("auth_ref"))

	if tier == "T3" && isExternalChannel(channel) {
		if authRef == "" {
			view := s.assayView()
			view.RegistryMsg = "external effect requires an explicit auth_ref — the system will not inject or invent a credential (spec §4.4)"
			view.RegistryOK = false
			s.renderHTML(w, "registry-msg", view)
			return
		}
		pending := &pendingReg{
			Tier:         tier,
			ID:           strings.TrimSpace(r.FormValue("id")),
			Version:      strings.TrimSpace(r.FormValue("version")),
			Params:       r.FormValue("params"),
			Abstraction:  strings.TrimSpace(r.FormValue("abstraction")),
			InheritsFrom: strings.TrimSpace(r.FormValue("inherits_from")),
			Caps:         r.FormValue("caps"),
			Channel:      channel,
			Effect:       strings.TrimSpace(r.FormValue("effect")),
			Target:       strings.TrimSpace(r.FormValue("target")),
			AuthRef:      authRef,
			Supersedes:   strings.TrimSpace(r.FormValue("supersedes")),
		}
		view := s.assayView()
		view.RegistryConfirm = pending
		s.renderHTML(w, "registry-msg", view)
		return
	}

	view := s.assayView()
	msg, ok, _ := s.doRegister(r, "")
	view.RegistryMsg = msg
	view.RegistryOK = ok
	w.Header().Set("HX-Retarget", "#registry")
	s.renderHTML(w, "registry", view)
}

func (s *Server) confirmRegister(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST only", http.StatusMethodNotAllowed)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	view := s.assayView()
	switch decision := r.FormValue("decision"); decision {
	case "cancel":
		view.RegistryMsg = "registration cancelled — nothing was added"
		view.RegistryOK = true
	case "authorize", "once":
		authConfirm := "preauthorized"
		if decision == "once" {
			authConfirm = "per_emission"
		}
		msg, ok, newID := s.doRegister(r, authConfirm)
		view.RegistryMsg = msg
		view.RegistryOK = ok
		if ok {
			s.appendConfirm(ConfirmRecord{
				Template: newID,
				Channel:  strings.TrimSpace(r.FormValue("channel")),
				Target:   strings.TrimSpace(r.FormValue("target")),
				AuthRef:  strings.TrimSpace(r.FormValue("auth_ref")),
				Decision: authConfirm,
				Note:     "registration",
			})
		}
	default:
		view.RegistryMsg = "unknown decision; nothing was added"
	}
	s.renderHTML(w, "registry", view)
}

const breakingCommitment = "I voluntarily waive trace and replay integrity and accept the consequences."

func (s *Server) confirmBreaking(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST only", http.StatusMethodNotAllowed)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	view := s.assayView()
	if r.FormValue("action") == "disable" {
		s.Breaking.Store(false)
		s.appendConfirm(ConfirmRecord{Decision: "breaking-off"})
		view.RegistryMsg = "developer mode (breaking) disabled"
		view.RegistryOK = true
		s.renderHTML(w, "registry", view)
		return
	}
	typed := strings.TrimSpace(r.FormValue("commitment"))
	if typed != breakingCommitment {
		view.RegistryMsg = "commitment did not match verbatim — developer mode not enabled (spec §4.4.2)"
		view.RegistryOK = false
		s.renderHTML(w, "registry", view)
		return
	}
	s.Breaking.Store(true)
	s.appendConfirm(ConfirmRecord{Decision: "breaking", Note: typed})
	view.RegistryMsg = "developer mode (breaking / trace non-integrity) enabled for this session only — not persisted"
	view.RegistryOK = true
	s.renderHTML(w, "registry", view)
}

func (s *Server) emitEffect(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST only", http.StatusMethodNotAllowed)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	id := strings.TrimSpace(r.FormValue("id"))
	view := s.assayView()
	e, d, err := s.Registry.EmitTemplate(id, s.Settings, s.Breaking.Load())
	if err != nil {
		view.RegistryMsg = err.Error()
		view.RegistryOK = false
		s.renderHTML(w, "registry", view)
		return
	}
	emission := EmissionRecord{
		V: FormatVersion, Kind: KindEmission, Template: e.Template,
		Channel: e.Channel, Target: e.Target, AuthRef: e.AuthRef,
		Level: d.Level, Permit: d.Permit, Reason: d.Reason, Scope: "task", At: s.Now(),
	}
	if err := s.mutate(func() error { return s.Journal.Append(emission) }); err != nil {
		view.RegistryMsg = "emitted but failed to record: " + err.Error()
		view.RegistryOK = false
		s.renderHTML(w, "registry", view)
		return
	}
	if d.Permit {
		view.RegistryMsg = "emitted " + e.Template + " (level " + d.Level + "): " + d.Reason
		view.RegistryOK = true
	} else {
		view.RegistryMsg = "blocked " + e.Template + " (level " + d.Level + "): " + d.Reason
		view.RegistryOK = false
	}
	s.renderHTML(w, "registry", view)
}

func (s *Server) appendConfirm(rec ConfirmRecord) {
	rec.V = FormatVersion
	rec.Kind = KindConfirm
	rec.At = s.Now()
	if err := s.mutate(func() error { return s.Journal.Append(rec) }); err != nil {
		log.Printf("confirm record: %v", err)
	}
}

func (s *Server) tombstoneEntry(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST only", http.StatusMethodNotAllowed)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	id := strings.TrimSpace(r.FormValue("id"))
	view := s.assayView()
	s.Registry.persistMu.Lock()
	defer s.Registry.persistMu.Unlock()
	m, _ := s.Registry.GetUser(id)
	if err := s.mutate(func() error {
		if err := s.Registry.TombstoneUser(id); err != nil {
			return err
		}
		m.Tombstone = true
		return s.Journal.Append(RegisterRecord{
			V: FormatVersion, Kind: KindRegister, Action: "tombstone",
			Manifest: m, At: s.Now(),
		})
	}); err != nil {
		view.RegistryMsg = err.Error()
		view.RegistryOK = false
		s.renderHTML(w, "registry", view)
		return
	}
	if err := s.mutate(func() error { return s.Registry.SaveUser(s.RegistryPath) }); err != nil {
		view.RegistryMsg = "tombstoned but failed to persist: " + err.Error()
		view.RegistryOK = false
		s.renderHTML(w, "registry", view)
		return
	}
	s.appendConfirm(ConfirmRecord{Template: id, Decision: "tombstone", Note: "kept, not erased"})
	view.RegistryMsg = "tombstoned " + id + " (journal + registry.json; not erased)"
	view.RegistryOK = true
	s.renderHTML(w, "registry", view)
}

func (s *Server) doRegister(r *http.Request, authConfirm string) (string, bool, string) {
	tier := r.FormValue("tier")
	id := strings.TrimSpace(r.FormValue("id"))
	version := strings.TrimSpace(r.FormValue("version"))
	supersedes := strings.TrimSpace(r.FormValue("supersedes"))

	kind := map[string]string{"T0": "atomic", "T3": "event_template"}[tier]
	if supersedes != "" {
		old, ok := s.Registry.GetUser(supersedes)
		if !ok {
			return "cannot edit: " + supersedes + " is not in the user table", false, ""
		}
		if id == "" || id == supersedes {
			id = bumpVersion(supersedes)
		}
		if version == "" {
			if at := strings.LastIndex(id, "@v"); at >= 0 {
				if n, err := strconv.Atoi(id[at+2:]); err == nil {
					version = strconv.Itoa(n) + ".0.0"
				}
			}
		}
		kind = old.Body.Kind
	} else {
		if id == "" {
			return "id is required (e.g. my.tool@v1)", false, ""
		}
		if kind == "" {
			return "tier must be T0 or T3 (T1 plans are not implemented)", false, ""
		}
		if version == "" {
			version = "1.0.0"
		}
	}

	impl := strings.TrimSpace(r.FormValue("impl"))
	m := Manifest{
		ID:              id,
		ContractVersion: version,
		Store:           "user",
		InheritsFrom:    strings.TrimSpace(r.FormValue("inherits_from")),
		Caps:            parseCaps(r.FormValue("caps")),
		Supersedes:      supersedes,
		Body: Body{
			Kind:        kind,
			Impl:        impl,
			Params:      parseParams(r.FormValue("params")),
			Abstraction: strings.TrimSpace(r.FormValue("abstraction")),
			Channel:     strings.TrimSpace(r.FormValue("channel")),
			Effect:      strings.TrimSpace(r.FormValue("effect")),
			Target:      strings.TrimSpace(r.FormValue("target")),
			AuthRef:     strings.TrimSpace(r.FormValue("auth_ref")),
			AuthConfirm: authConfirm,
		},
	}
	if kind == "event_template" && isExternalChannel(m.Body.Channel) {
		m.Body.Channel = "external"
		if strings.TrimSpace(m.Body.AuthRef) == "" {
			return "external effect requires an explicit auth_ref", false, ""
		}
	}
	if err := s.Registry.ValidateInheritance(m); err != nil {
		return err.Error(), false, ""
	}
	s.Registry.persistMu.Lock()
	defer s.Registry.persistMu.Unlock()
	action := "register"
	if supersedes != "" {
		action = "supersede"
	}
	if err := s.mutate(func() error {
		if err := s.Registry.Commit(m, supersedes); err != nil {
			return err
		}
		return s.Journal.Append(RegisterRecord{
			V: FormatVersion, Kind: KindRegister, Action: action,
			Manifest: m, Supersedes: supersedes, At: s.Now(),
		})
	}); err != nil {
		return err.Error(), false, ""
	}
	if err := s.mutate(func() error { return s.Registry.SaveUser(s.RegistryPath) }); err != nil {
		return "committed but failed to persist: " + err.Error(), false, ""
	}
	if supersedes != "" {
		return "edited " + supersedes + " → " + id + " (old tombstoned, not erased)", true, id
	}
	return "registered " + id, true, id
}

func parseParams(raw string) map[string]any {
	params := map[string]any{}
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if i := strings.Index(line, "="); i > 0 {
			params[strings.TrimSpace(line[:i])] = strings.TrimSpace(line[i+1:])
		} else {
			params[line] = ""
		}
	}
	return params
}

func bumpVersion(id string) string {
	at := strings.LastIndex(id, "@v")
	if at < 0 {
		return id + "@v2"
	}
	n := 0
	if _, err := fmt.Sscanf(id[at+2:], "%d", &n); err != nil {
		return id + "@v2"
	}
	return id[:at+2] + strconv.Itoa(n+1)
}

func parseCaps(raw string) []string {
	var out []string
	for _, part := range strings.FieldsFunc(raw, func(r rune) bool {
		return r == ',' || r == '\n' || r == ' '
	}) {
		if p := strings.TrimSpace(part); p != "" {
			out = append(out, p)
		}
	}
	return out
}
