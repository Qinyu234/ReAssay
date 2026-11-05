// Server-rendered UI. Pure html/template + html forms: no TypeScript, no npm,
// no build step, no client-side framework. Everything is embedded in the one
// binary. English only.
//
// Faces follow the roadmap order: Assay is the product; Edit and Brief are
// declared placeholders for stages 2 and 3, not half-built imitations.

package main

import (
	"html/template"
	"log"
	"net/http"
)

var uiTemplates = template.Must(template.New("ui").Funcs(template.FuncMap{
	"short": ShortID,
}).ParseFS(embedded,
	"static/assay.html", "static/edit.html", "static/brief.html",
	"static/report.html", "static/state.html"))

type assayView struct {
	FormatVersion int
	Stubs         []Stub
	Snapshots     []SnapshotRecord
	Runs          []RunRecord
	Variants      []Variant
	Baseline      string
	Report        *Report
	Error         string
}

func (s *Server) assayView() assayView {
	return assayView{
		FormatVersion: FormatVersion,
		Stubs:         Stubs,
		Snapshots:     s.Journal.Snapshots(),
		Runs:          s.Journal.Runs(),
		Variants:      Variants(),
		Baseline:      BaselineVariant,
	}
}

func (s *Server) renderHTML(w http.ResponseWriter, name string, view any) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := uiTemplates.ExecuteTemplate(w, name, view); err != nil {
		log.Printf("render %s: %v", name, err)
	}
}

func (s *Server) renderAssay(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	if r.Method != http.MethodGet {
		http.Error(w, "GET only", http.StatusMethodNotAllowed)
		return
	}
	s.renderHTML(w, "assay.html", s.assayView())
}

// runFromForm is the only write entry of the UI. It resolves a variant by name
// from the closed table; no code is ever accepted from the browser.
func (s *Server) runFromForm(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST only", http.StatusMethodNotAllowed)
		return
	}
	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	request := backtestRequest{
		Variant: r.FormValue("variant"),
		Mode:    r.FormValue("mode"),
	}
	view := s.assayView()
	report, err := s.runBacktest(request)
	if err != nil {
		view.Error = err.Error()
	} else {
		view.Report = &report
	}
	s.renderHTML(w, "report", view)
}

func (s *Server) renderState(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "GET only", http.StatusMethodNotAllowed)
		return
	}
	s.renderHTML(w, "state", s.assayView())
}

func (s *Server) renderEdit(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "GET only", http.StatusMethodNotAllowed)
		return
	}
	s.renderHTML(w, "edit.html", s.assayView())
}

func (s *Server) renderBrief(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "GET only", http.StatusMethodNotAllowed)
		return
	}
	s.renderHTML(w, "brief.html", s.assayView())
}
