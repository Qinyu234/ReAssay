package world

type Kind string

const (
	KindRedirect       Kind = "fs.redirect"
	KindRedirectAppend Kind = "fs.redirect_append"
	KindSedSubst       Kind = "fs.sed_subst"
	KindSedInsert      Kind = "fs.sed_insert"
	KindSedDelete      Kind = "fs.sed_delete"
	KindSedRestore     Kind = "fs.sed_restore"
	KindSplice         Kind = "fs.splice"
	KindSpliceRestore  Kind = "fs.splice_restore"
	KindRm             Kind = "fs.rm"
	KindRmUndo         Kind = "fs.rm_undo"
	KindUnlink         Kind = "fs.unlink"
	KindCp             Kind = "fs.cp"
	KindMv             Kind = "fs.mv"
	KindMkdir          Kind = "fs.mkdir"
	KindRmdir          Kind = "fs.rmdir"
	KindExtEffect      Kind = "ext.effect"
	KindExtEffectUndo  Kind = "ext.effect_undo"
)

func Kinds() []Kind {
	return []Kind{
		KindRedirect, KindRedirectAppend,
		KindSedSubst, KindSedInsert, KindSedDelete, KindSedRestore,
		KindSplice, KindSpliceRestore,
		KindRm, KindRmUndo, KindUnlink, KindCp, KindMv, KindMkdir, KindRmdir,
		KindExtEffect, KindExtEffectUndo,
	}
}
