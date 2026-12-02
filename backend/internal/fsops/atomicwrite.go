package fsops

import (
	"context"
	"os"
)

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
		_ = o.root.Remove(tmp)
		return ioError("write temp", tmp, err)
	}
	if err := o.root.Rename(tmp, name); err != nil {
		_ = o.root.Remove(tmp)
		return ioError("rename temp", name, err)
	}
	return nil
}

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
