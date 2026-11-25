package reversibility

import (
	"testing"

	"reassay/world"
)

func TestExternalPlanNeedsCheckpoint(t *testing.T) {
	for _, kind := range []world.Kind{world.KindExtEffect, world.KindExtEffectUndo} {
		t.Run(string(kind), func(t *testing.T) { (&reassayLitf707335cCapture{v0: kind, v1: t}).reassayLitf707335c(t) })
	}
}

func TestRmPlanIsConditional(t *testing.T) {
	for _, kind := range []world.Kind{world.KindRm, world.KindRmUndo, world.KindRmdir} {
		t.Run(string(kind), func(t *testing.T) { (&reassayLitdc70eaeaCapture{v0: kind, v1: t}).reassayLitdc70eaea(t) })
	}
}
