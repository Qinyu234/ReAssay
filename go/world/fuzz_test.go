package world_test

// 两个只碰导出面的 fuzz 目标：
//
//   - FuzzResolvePath：任意字符串走 ReadBytes（导出路径入口）。世界里只有
//     一个已知文件；读成功必须恰好是它，且内容必须是世界内的字节。世界根
//     外的哨兵文件内容不能被读出来，路径别名也不能偷偷成功。
//   - FuzzSpliceOp：SpliceOp 是纯函数；返回 ok 后把 op 应用到 before 必须
//     得到 after。应用需要世界，用 t.TempDir 下的固定小文件，输入总量
//     限制在 64 KiB。

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"reassay/world"
)

const fuzzMaxInput = 256 << 10

func FuzzResolvePath(f *testing.F) {
	parent := f.TempDir()

	// 世界根之外的哨兵：任何路径解析若逃出根，就可能读到这段字节。
	outside := filepath.Join(parent, "outside.txt")
	if err := os.WriteFile(outside, []byte("OUTSIDE-SENTINEL"), 0o644); err != nil {
		f.Fatalf("write outside sentinel: %v", err)
	}

	w, err := world.Open(filepath.Join(parent, "world"))
	if err != nil {
		f.Fatalf("open world: %v", err)
	}
	if err := w.WriteBytes("known.txt", []byte("INSIDE-KNOWN")); err != nil {
		f.Fatalf("write known file: %v", err)
	}

	seeds := []string{
		"known.txt",          // 正常
		"",                   // 空
		"../outside.txt",     // 恶意：父目录穿越
		`..\outside.txt`,     // 恶意：反斜杠穿越
		"/outside.txt",       // 恶意：绝对路径
		`C:\outside.txt`,     // 恶意：盘符路径
		"a/../outside.txt",   // 恶意：中间穿越
		"known.txt/",         // 别名：尾随斜杠
		".env",               // 世界之外的隐藏路径
		`\\?\C:\outside.txt`, // Win32 设备命名空间
	}
	for _, seed := range seeds {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, relative string) {
		if len(relative) > fuzzMaxInput {
			t.Skip()
		}

		got, err := w.ReadBytes(relative)
		if err != nil {
			// 拒绝路径的正确形态就是 error；不要求具体是哪个 error。
			return
		}

		// 世界是受控的：唯一可见文件是 known.txt。任何别的相对路径读成功，
		// 要么是静默夹取/别名，要么解析到了世界根之外。
		if relative != "known.txt" {
			t.Fatalf("ReadBytes(%q) succeeded; only known.txt may resolve in this world", relative)
		}
		if string(got) != "INSIDE-KNOWN" {
			t.Fatalf("ReadBytes(%q) = %q, want the known in-world bytes", relative, got)
		}
		files, err := w.List()
		if err != nil {
			t.Fatalf("List: %v", err)
		}
		found := false
		for _, file := range files {
			if file == relative {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("ReadBytes(%q) succeeded but the path is not in List(): %v", relative, files)
		}
	})
}

func FuzzSpliceOp(f *testing.F) {
	const maxTotal = 64 << 10

	w, err := world.Open(f.TempDir())
	if err != nil {
		f.Fatalf("open world: %v", err)
	}
	const path = "fuzz/splice.bin"

	f.Add([]byte("hello world"), []byte("hello brave world"))
	f.Add([]byte{}, []byte("brand new file"))
	f.Add([]byte("delete me"), []byte{})
	f.Add([]byte{0x00, 0x01, 0x02, 0x03}, []byte{0xff, 0x00, 0x02, 0x03, 0x04})

	f.Fuzz(func(t *testing.T, prior, content []byte) {
		if len(prior) > maxTotal || len(content) > maxTotal || len(prior)+len(content) > maxTotal {
			t.Skip()
		}

		if err := w.WriteBytes(path, prior); err != nil {
			t.Fatalf("reset file: %v", err)
		}
		op, ok := world.SpliceOp(path, prior, content)
		if !ok {
			// 借不到邻居字节（例如改空）：调用方应退回整文件写。
			return
		}
		if len(op.Content) == 0 {
			t.Fatalf("SpliceOp returned ok with an empty insertion; no locatable inverse")
		}
		again, okAgain := world.SpliceOp(path, prior, content)
		if !okAgain || !reflect.DeepEqual(op, again) {
			t.Fatalf("SpliceOp is not deterministic: %+v vs %+v", op, again)
		}
		if err := op.Apply(w); err != nil {
			t.Fatalf("apply splice: %v", err)
		}
		got, err := w.ReadBytes(path)
		if err != nil {
			t.Fatalf("read after splice: %v", err)
		}
		if !bytes.Equal(got, content) {
			t.Fatalf("splice roundtrip mismatch: len(prior)=%d len(content)=%d off=%d drop=%d len(insert)=%d len(got)=%d",
				len(prior), len(content), op.Off, op.Drop, len(op.Content), len(got))
		}
	})
}
