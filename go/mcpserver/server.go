package mcpserver

import (
	"net/http"
	"time"

	"reassay/configuration"
	"reassay/executor"
	"reassay/modelserver"
	"reassay/persona"
	"reassay/store"
	"reassay/telemetry"
	"reassay/world"
)

type Config struct {
	Root               string
	DB                 string
	Token              string
	ModelURL           string
	ModelToken         string
	Provider           string
	Model              string
	ConfigurationsPath string
	PersonasPath       string
	Executor           *executor.Executor
	Now                func() time.Time
}

type Server struct {
	executor *executor.Executor
	world    *world.World
	chain    *world.Chain
	store    *store.Store
	token    string
	now      func() time.Time

	model          *modelserver.Client
	modelProvider  string
	modelModel     string
	configurations *configuration.Store
	personas       *persona.Catalog

	recorder *telemetry.Recorder
	mux      *http.ServeMux
}
