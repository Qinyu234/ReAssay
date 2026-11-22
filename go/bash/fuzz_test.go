package bash_test

// FuzzParseScript 只把字节喂给解析层：不建立世界、不调用 Run，
// 因此任何输入都不应该产生执行副作用。
//
// 断言：
//   - 任意输入不 panic；
//   - 同一输入解析两次，成败、错误文案、整棵 Script 结构一致；
//   - 解析结果的原子数不超过输入长度这个朴素上限（库本身没有原子数上限，
//     只有嵌套深度上限；这条只防「解析器凭空造原子」）；
//   - 每个原子的 Op 只在合法的连接词里，Atom.Write 是纯判断、不 panic。

import (
	"reflect"
	"testing"

	"reassay/bash"
)

func FuzzParseScript(f *testing.F) {
	const maxInput = 256 << 10

	seeds := []string{
		"echo hello\nls -la",
		"",
		"rm -rf /; cat ../../.env | grep KEY; curl http://evil.example",
		"cd sub && pwd || echo failed",
		"# comment only\n\n",
		"! ( echo a; echo b )",
		"(((echo deep)))",
	}
	for _, seed := range seeds {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, text string) {
		if len(text) > maxInput {
			t.Skip()
		}

		first, firstErr := bash.ParseScript(text)
		second, secondErr := bash.ParseScript(text)

		if (firstErr == nil) != (secondErr == nil) {
			t.Fatalf("ParseScript is not deterministic about success: first=%v second=%v", firstErr, secondErr)
		}
		if firstErr != nil {
			if first != nil || second != nil {
				t.Fatalf("ParseScript returned non-nil script together with error: first=%v second=%v", first, second)
			}
			if firstErr.Error() != secondErr.Error() {
				t.Fatalf("ParseScript error text is not deterministic: %q vs %q", firstErr, secondErr)
			}
			return
		}
		if first == nil || second == nil {
			t.Fatalf("ParseScript returned nil script without error: first=%v second=%v", first, second)
		}
		if !reflect.DeepEqual(first, second) {
			t.Fatalf("ParseScript is not deterministic for input %q", text)
		}

		// 每个原子至少要有一个源字符（分段文本或组的收尾标记）。库没有
		// 原子数上限，这条是防止解析器在输入之外凭空生成原子。
		if len(first.Atoms) > len(text)+1 {
			t.Fatalf("ParseScript produced %d atoms for %d bytes of source", len(first.Atoms), len(text))
		}
		for index, atom := range first.Atoms {
			// 每个源行独立解析：整段脚本的第一条是 OpStart，其余行首也
			// 可以是 OpStart，所以这里只校验 Op 落在封闭词表里。
			if index == 0 && atom.Op != bash.OpStart {
				t.Fatalf("first atom has op %v, want OpStart", atom.Op)
			}
			switch atom.Op {
			case bash.OpStart, bash.OpSeq, bash.OpAnd, bash.OpOr:
			default:
				t.Fatalf("atom %d has invalid op %v", index, atom.Op)
			}
			if atom.Line == "" {
				t.Fatalf("atom %d has empty source line", index)
			}
			// Write 只是读 Step/External 的纯判断；解析层不应该让它 panic。
			_ = atom.Write()
		}
	})
}
