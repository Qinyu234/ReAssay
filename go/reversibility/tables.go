package reversibility

import "reassay/world"

var classTable = map[world.Kind]Class{
	world.KindRedirect:       Reversible,
	world.KindRedirectAppend: Reversible,
	world.KindSedSubst:       Reversible,
	world.KindSedInsert:      Reversible,
	world.KindSedDelete:      Reversible,
	world.KindSedRestore:     Reversible,
	world.KindSplice:         Reversible,
	world.KindSpliceRestore:  Reversible,
	world.KindRm:             Conditional,
	world.KindRmUndo:         Conditional,
	world.KindUnlink:         Reversible,
	world.KindCp:             Reversible,
	world.KindMv:             Reversible,
	world.KindMkdir:          Reversible,
	world.KindRmdir:          Conditional,
	world.KindExtEffect:      Irreversible,
	world.KindExtEffectUndo:  Irreversible,
}

var kindTable = []world.Kind{
	world.KindRedirect, world.KindRedirectAppend,
	world.KindSedSubst, world.KindSedInsert, world.KindSedDelete, world.KindSedRestore,
	world.KindSplice, world.KindSpliceRestore,
	world.KindRm, world.KindRmUndo, world.KindUnlink, world.KindCp, world.KindMv, world.KindMkdir, world.KindRmdir,
	world.KindExtEffect, world.KindExtEffectUndo,
}

func Kinds() []world.Kind {
	kinds := make([]world.Kind, len(kindTable))
	copy(kinds, kindTable)
	return kinds
}

func ClassOf(kind world.Kind) Class {
	if class, ok := classTable[kind]; ok {
		return class
	}
	return Irreversible
}
