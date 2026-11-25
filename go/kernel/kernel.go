package kernel

import (
	"reassay/hlc"
	"reassay/world"
)

type Actor string

const (
	ActorHuman    Actor = "human"
	ActorModel    Actor = "model"
	ActorExternal Actor = "external"
)

type Meta struct {
	Actor   Actor
	Owner   string
	Call    string
	Group   string
	Cmd     string
	TraceID string
	SpanID  string
}

type Receipt struct {
	Seq     int64
	Hash    string
	Stamp   string
	Changed []string
	TraceID string
	SpanID  string
}

type K struct {
	world *world.World
	chain *world.Chain
	clock *hlc.Clock
}

func (k *K) World() *world.World { return k.world }

func (k *K) Chain() *world.Chain { return k.chain }

func (k *K) Interrupted() (world.Interrupt, bool, error) { return k.chain.Interrupted() }
