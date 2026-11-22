package main

import (
	"fmt"
	"os"
	"path/filepath"

	"reassay/world"
)

type step struct {
	forward world.Op
	inverse world.Op
}

func record(w *world.World, op world.Op) step {
	inv, err := op.Inverse(w)
	if err != nil {
		fmt.Printf("  ！算逆元失败：%v\n", err)
	}
	if err := op.Apply(w); err != nil {
		fmt.Printf("  ！应用失败：%v\n", err)
	}
	return step{forward: op, inverse: inv}
}

func undoAll(w *world.World, steps []step) error {
	for i := len(steps) - 1; i >= 0; i-- {
		if err := steps[i].inverse.Apply(w); err != nil {
			return fmt.Errorf("撤销 %s 失败：%w", steps[i].forward.Kind, err)
		}
	}
	return nil
}

func fresh() (*world.World, string) {
	root, err := os.MkdirTemp("", "reassay-probe-")
	if err != nil {
		panic(err)
	}
	w, err := world.Open(root)
	if err != nil {
		panic(err)
	}
	return w, root
}

func main() {
	fmt.Println("① rm p ; echo NEW > p ; undo 2")
	{
		w, root := fresh()
		defer os.RemoveAll(root)
		if err := w.WriteBytes("p", []byte("ORIGINAL")); err != nil {
			panic(err)
		}
		steps := []step{
			record(w, world.Op{Kind: world.KindRm, Path: "p"}),
			record(w, world.Op{Kind: world.KindRedirect, Path: "p", Content: []byte("NEW")}),
		}
		fmt.Printf("  期望：p = ORIGINAL；实际：")
		if err := undoAll(w, steps); err != nil {
			fmt.Printf("撤销报错 %v\n", err)
		} else if b, err := w.ReadBytes("p"); err != nil {
			fmt.Printf("p 不存在（%v）\n", err)
		} else {
			fmt.Printf("p = %q，且全程没有 error\n", string(b))
		}
	}

	fmt.Println("② rm d ; mv s d ; undo 2")
	{
		w, root := fresh()
		defer os.RemoveAll(root)
		if err := w.WriteBytes("d", []byte("OLD-D")); err != nil {
			panic(err)
		}
		if err := w.WriteBytes("s", []byte("S-BYTES")); err != nil {
			panic(err)
		}
		steps := []step{
			record(w, world.Op{Kind: world.KindRm, Path: "d"}),
			record(w, world.Op{Kind: world.KindMv, Src: "s", Dst: "d"}),
		}
		fmt.Printf("  期望：d = OLD-D；实际：")
		if err := undoAll(w, steps); err != nil {
			fmt.Printf("%v\n", err)
		} else if b, err := w.ReadBytes("d"); err != nil {
			fmt.Printf("d 不存在（%v）\n", err)
		} else {
			fmt.Printf("d = %q\n", string(b))
		}
	}

	fmt.Println("③ echo X > a/b/c（SEMANTICS 4.2 的前置是「父目录存在」）")
	{
		w, root := fresh()
		defer os.RemoveAll(root)
		op := world.Op{Kind: world.KindRedirect, Path: "a/b/c", Content: []byte("X")}
		inv, _ := op.Inverse(w)
		err := op.Apply(w)
		fmt.Printf("  写 a/b/c err=%v（父目录 a、a/b 都没建过）\n", err)
		if err == nil {
			_ = inv.Apply(w)
			for _, p := range []string{"a", "a/b", "a/b/c"} {
				_, statErr := os.Lstat(filepath.Join(root, filepath.FromSlash(p)))
				fmt.Printf("  undo 之后 %-6s 存在=%v\n", p, statErr == nil)
			}
		}
	}

	fmt.Println("④ mkdir p ; 外部往 p/ 里写文件 ; undo mkdir")
	{
		w, root := fresh()
		defer os.RemoveAll(root)
		steps := []step{record(w, world.Op{Kind: world.KindMkdir, Path: "p"})}
		if err := w.WriteBytes("p/foreign", []byte("EXT")); err != nil {
			panic(err)
		}
		err := undoAll(w, steps)
		fmt.Printf("  期望：p 被删掉；实际：err=%v（rmdir 非空目录）\n", err)
	}

	fmt.Println("⑤ mv d s，d 已存在（实现会拒绝吗）")
	{
		w, root := fresh()
		defer os.RemoveAll(root)
		if err := w.WriteBytes("d", []byte("OLD-D")); err != nil {
			panic(err)
		}
		if err := w.WriteBytes("s", []byte("S-BYTES")); err != nil {
			panic(err)
		}
		op := world.Op{Kind: world.KindMv, Src: "s", Dst: "d"}
		err := op.Apply(w)
		_, invErr := op.Inverse(w)
		fmt.Printf("  期望：拒绝；实际：err=%v（逆元 err=%v）\n", err, invErr)
	}
}
