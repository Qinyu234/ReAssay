package fsops

import (
	"context"
	"os"
)

// writeFileAtomic writes data to name via a sibling temp file and a rename, so a reader
// never observes a half-written file and a crash leaves either the old content or the new
// one.
//
// invariant: gate precedes bytes, unconditionally. Both the target name and the derived
// temp name are authorised before any Root call, so no name reaches Root unauthorised --
// which is what lets the ordering assertion be a single uniform rule instead of one rule
// per call shape.
//
// invariant: CAS-first, host-materialize-second (filesystem.md §1). The pre-image and
// post-image blobs are already durable before this runs, so the rename is the final step
// whose inverse is a pointer rebind rather than a byte restore.
//
// The temp file stays inside the target's directory, so the rename cannot cross devices.
// Every failure path removes it: a leftover would make the post-state differ from the
// pre-state in a way no Compensation describes.
func (o *Ops) writeFileAtomic(ctx context.Context, name string, data []byte, perm os.FileMode) error {
	if err := o.gateCheck(ctx, ActionWrite, name); err != nil {
		return err
	}
	dir, base := splitDirBase(name)
	tmp := joinName(dir, "."+base+".tmp-"+o.nextTempSuffix())
	if err := o.gateCheck(ctx, ActionWrite, tmp); err != nil {
		return err
	}
	f, err := o.root.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, perm)
	if err != nil {
		return ioError("create temp", tmp, err)
	}
	if err := writeAndSync(f, data); err != nil {
		o.root.Remove(tmp)
		return ioError("write temp", tmp, err)
	}
	if err := o.root.Rename(tmp, name); err != nil {
		o.root.Remove(tmp)
		return ioError("rename temp", name, err)
	}
	return nil
}

// writeAndSync writes the payload, flushes it to stable storage, and closes. The close
// error is reported because a buffered write can fail only at close.
func writeAndSync(f *os.File, data []byte) error {
	if _, err := f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}
