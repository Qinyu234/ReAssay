package world

import (
	"bytes"
	"reflect"
	"strings"
	"testing"
)

// 非 UTF-8 字节也照样能切：splice 不做字符集假设。
func TestSpliceNonUTF8Bytes(t *testing.T) {
	prior := []byte{0x00, 0xFF, 'a', 0xFE, 0x80, '\n'}
	op := Op{Kind: KindSplice, Path: "p", Off: 2, Drop: 2, Content: []byte{0x81, 0x00}}
	spliceRoundTrip(t, prior, op)
}

// CRLF、无末尾换行、空文件、切到末尾、切开头：字节原样进、原样出。
func TestSplicePreservesBytes(t *testing.T) {
	cases := []struct {
		name    string
		prior   []byte
		off     uint64
		drop    uint64
		content []byte
		want    []byte
	}{
		{"crlf", []byte("a\r\nb\r\nc"), 3, 1, []byte("X"), []byte("a\r\nX\r\nc")},
		{"no trailing newline", []byte("abc"), 1, 1, []byte("X"), []byte("aXc")},
		{"empty file", nil, 0, 0, []byte("x"), []byte("x")},
		{"off zero", []byte("abc"), 0, 1, []byte("Z"), []byte("Zbc")},
		{"to end", []byte("abc"), 1, 2, []byte("Z"), []byte("aZ")},
		{"append at end", []byte("abc"), 3, 0, []byte("!"), []byte("abc!")},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := tempWorld(t)
			if err := w.WriteBytes("p", tc.prior); err != nil {
				t.Fatal(err)
			}
			op := Op{Kind: KindSplice, Path: "p", Off: tc.off, Drop: tc.drop, Content: tc.content}
			inverse, err := op.Inverse(w)
			if err != nil {
				t.Fatalf("inverse: %v", err)
			}
			if err := op.Apply(w); err != nil {
				t.Fatalf("apply: %v", err)
			}
			got, err := w.ReadBytes("p")
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(got, tc.want) {
				t.Fatalf("splice = %q，应当 = %q", got, tc.want)
			}
			if err := inverse.Apply(w); err != nil {
				t.Fatalf("undo: %v", err)
			}
			got, err = w.ReadBytes("p")
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(got, tc.prior) {
				t.Fatalf("撤销后 = %q，应当 = %q", got, tc.prior)
			}
		})
	}
}

func spliceRoundTrip(t *testing.T, prior []byte, op Op) {
	t.Helper()
	w := tempWorld(t)
	if err := w.WriteBytes("p", prior); err != nil {
		t.Fatal(err)
	}
	inverse, err := op.Inverse(w)
	if err != nil {
		t.Fatalf("inverse: %v", err)
	}
	if err := op.Apply(w); err != nil {
		t.Fatalf("apply: %v", err)
	}
	if err := inverse.Apply(w); err != nil {
		t.Fatalf("undo: %v", err)
	}
	got, err := w.ReadBytes("p")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, prior) {
		t.Fatalf("撤销后 = %q，应当 = %q", got, prior)
	}
}

// 越界是错误，不是截断到文件末尾。
func TestSpliceRejectsOutOfBounds(t *testing.T) {
	w := tempWorld(t)
	if err := w.WriteBytes("p", []byte("abc")); err != nil {
		t.Fatal(err)
	}
	for _, op := range []Op{
		{Kind: KindSplice, Path: "p", Off: 2, Drop: 2},
		{Kind: KindSplice, Path: "p", Off: 4},
	} {
		if err := op.Apply(w); err == nil {
			t.Fatalf("%+v 越界却成功了", op)
		}
	}
	got, err := w.ReadBytes("p")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "abc" {
		t.Fatalf("越界失败后文件变了：%q", got)
	}
}

// 纯删除算不出逆元：空插入没有内容可定位。
func TestSpliceInverseRejectsEmptyInsert(t *testing.T) {
	w := tempWorld(t)
	if err := w.WriteBytes("p", []byte("abc")); err != nil {
		t.Fatal(err)
	}
	_, err := (Op{Kind: KindSplice, Path: "p", Off: 1, Drop: 1}).Inverse(w)
	if err == nil || !strings.Contains(err.Error(), "插入段为空") {
		t.Fatalf("inverse error = %v，应当拒绝空插入", err)
	}
}

// 同一个 Post 两处相同、Hint 对不上：拒绝猜。
func TestSpliceRestoreRejectsAmbiguousContent(t *testing.T) {
	w := tempWorld(t)
	if err := w.WriteBytes("p", []byte("ab--ab")); err != nil {
		t.Fatal(err)
	}
	op := Op{Kind: KindSpliceRestore, Path: "p", Pre: []byte("Z"), Post: []byte("ab"), Off: 2, Hint: 99}
	if err := op.Apply(w); err == nil || !strings.Contains(err.Error(), "拒绝猜") {
		t.Fatalf("apply error = %v，应当报歧义", err)
	}
	got, err := w.ReadBytes("p")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "ab--ab" {
		t.Fatalf("拒绝后文件变了：%q", got)
	}

	// Hint 指到第二处才动手。
	op.Hint = 4
	if err := op.Apply(w); err != nil {
		t.Fatalf("hint 定位失败：%v", err)
	}
	got, err = w.ReadBytes("p")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "ab--Z" {
		t.Fatalf("hint 定位结果 = %q", got)
	}

	// Post 恰在 Off 时用 Off，即使文件里还有第二处。
	if err := w.WriteBytes("p", []byte("ab--ab")); err != nil {
		t.Fatal(err)
	}
	exact := Op{Kind: KindSpliceRestore, Path: "p", Pre: []byte("Z"), Post: []byte("ab"), Off: 0, Hint: 99}
	if err := exact.Apply(w); err != nil {
		t.Fatalf("Off 精确命中失败：%v", err)
	}
	got, err = w.ReadBytes("p")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "Z--ab" {
		t.Fatalf("Off 精确命中结果 = %q", got)
	}
}

// Post 不见了、或者根本没有 Post：都拒绝，不允许退回用 Off 硬写。
func TestSpliceRestoreRejectsMissingAndEmptyPost(t *testing.T) {
	w := tempWorld(t)
	if err := w.WriteBytes("p", []byte("abc")); err != nil {
		t.Fatal(err)
	}
	if err := (Op{Kind: KindSpliceRestore, Path: "p", Pre: []byte("X"), Post: []byte("zz"), Off: 0}).Apply(w); err == nil ||
		!strings.Contains(err.Error(), "已经不在文件里") {
		t.Fatalf("missing post error = %v", err)
	}
	if err := (Op{Kind: KindSpliceRestore, Path: "p", Pre: []byte("X"), Off: 1}).Apply(w); err == nil ||
		!strings.Contains(err.Error(), "没有可定位的字节") {
		t.Fatalf("empty post error = %v", err)
	}
	got, err := w.ReadBytes("p")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "abc" {
		t.Fatalf("拒绝后文件变了：%q", got)
	}
}

// 逆元按内容锚定：前面插了别的东西，仍然改对地方。
func TestSpliceRestoreIsContentAnchored(t *testing.T) {
	w := tempWorld(t)
	if err := w.WriteBytes("p", []byte("abc")); err != nil {
		t.Fatal(err)
	}
	edit := Op{Kind: KindSplice, Path: "p", Off: 1, Drop: 1, Content: []byte("XY")}
	inverse, err := edit.Inverse(w)
	if err != nil {
		t.Fatal(err)
	}
	if err := edit.Apply(w); err != nil {
		t.Fatal(err)
	}
	if err := w.WriteBytes("p", []byte("zz-aXYc")); err != nil {
		t.Fatal(err)
	}
	if err := inverse.Apply(w); err != nil {
		t.Fatalf("inverse: %v", err)
	}
	got, err := w.ReadBytes("p")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "zz-abc" {
		t.Fatalf("内容锚定落错地方：%q", got)
	}
}

// 补账本身不重放：除了删除那条既有行为，磁盘上的可见状态原样不动。
func TestMergeExternalDoesNotRewriteFiles(t *testing.T) {
	w := tempWorld(t)
	if err := w.WriteBytes("a.txt", []byte("aaa")); err != nil {
		t.Fatal(err)
	}
	if err := w.WriteBytes("b.txt", []byte("bbb")); err != nil {
		t.Fatal(err)
	}
	before, err := w.Capture()
	if err != nil {
		t.Fatal(err)
	}
	if err := w.WriteBytes("a.txt", []byte("aaaX")); err != nil {
		t.Fatal(err)
	}
	if err := w.WriteBytes("c.txt", []byte("ccc")); err != nil {
		t.Fatal(err)
	}
	if err := w.Remove("b.txt"); err != nil {
		t.Fatal(err)
	}
	after, err := w.Capture()
	if err != nil {
		t.Fatal(err)
	}
	diskBefore, err := w.snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.MergeExternal(before, after); err != nil {
		t.Fatal(err)
	}
	diskAfter, err := w.snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(diskBefore, diskAfter) {
		t.Fatalf("补账动了磁盘：\nbefore %v\nafter  %v", keys(diskBefore), keys(diskAfter))
	}
}

// 改名记成一对 mv，撤销后文件名与内容都回来。
func TestMergeExternalRenameIsOneMvPair(t *testing.T) {
	w := tempWorld(t)
	if err := w.WriteBytes("old.txt", []byte("content\n")); err != nil {
		t.Fatal(err)
	}
	before, err := w.Capture()
	if err != nil {
		t.Fatal(err)
	}
	if err := w.Rename("old.txt", "new.txt"); err != nil {
		t.Fatal(err)
	}
	after, err := w.Capture()
	if err != nil {
		t.Fatal(err)
	}
	pairs, err := w.MergeExternal(before, after)
	if err != nil {
		t.Fatal(err)
	}
	if len(pairs) != 1 {
		t.Fatalf("pairs = %d，应当 = 1", len(pairs))
	}
	forward, inverse := pairs[0].Forward, pairs[0].Inverse
	if forward.Kind != KindMv || forward.Src != "old.txt" || forward.Dst != "new.txt" {
		t.Fatalf("forward = %+v", forward)
	}
	if inverse.Kind != KindMv || inverse.Src != "new.txt" || inverse.Dst != "old.txt" {
		t.Fatalf("inverse = %+v", inverse)
	}
	if err := inverse.Apply(w); err != nil {
		t.Fatal(err)
	}
	got, err := w.ReadBytes("old.txt")
	if err != nil {
		t.Fatalf("撤销后 old.txt 不在：%v", err)
	}
	if string(got) != "content\n" {
		t.Fatalf("撤销后内容 = %q", got)
	}
	if exists, err := w.ExistsFile("new.txt"); err != nil || exists {
		t.Fatalf("撤销后 new.txt 仍在：%v, %v", exists, err)
	}
}

// 改一个字符只记一两个字节，不退回整文件重写。
func TestMergeExternalSpliceIsMinimal(t *testing.T) {
	w := tempWorld(t)
	body := []byte(strings.Repeat("0123456789", 200) + "\n")
	if err := w.WriteBytes("big.txt", body); err != nil {
		t.Fatal(err)
	}
	before, err := w.Capture()
	if err != nil {
		t.Fatal(err)
	}
	changed := append([]byte(nil), body...)
	changed[1000] = 'X'
	if err := w.WriteBytes("big.txt", changed); err != nil {
		t.Fatal(err)
	}
	after, err := w.Capture()
	if err != nil {
		t.Fatal(err)
	}
	pairs, err := w.MergeExternal(before, after)
	if err != nil {
		t.Fatal(err)
	}
	if len(pairs) != 1 {
		t.Fatalf("pairs = %d，应当 = 1", len(pairs))
	}
	forward := pairs[0].Forward
	if forward.Kind != KindSplice {
		t.Fatalf("forward = %+v，应当是 splice", forward)
	}
	if len(forward.Content) > 2 || forward.Drop > 2 {
		t.Fatalf("切片不够小：content=%q drop=%d", forward.Content, forward.Drop)
	}
	if err := pairs[0].Inverse.Apply(w); err != nil {
		t.Fatal(err)
	}
	got, err := w.ReadBytes("big.txt")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, body) {
		t.Fatal("撤销后没有字节级还原")
	}
}

// 文件被删空时借不到邻居字节，退回整文件写；逆元照样还原。
func TestMergeExternalEmptiedFileFallsBackToRedirect(t *testing.T) {
	w := tempWorld(t)
	if err := w.WriteBytes("p.txt", []byte("abc")); err != nil {
		t.Fatal(err)
	}
	before, err := w.Capture()
	if err != nil {
		t.Fatal(err)
	}
	if err := w.WriteBytes("p.txt", nil); err != nil {
		t.Fatal(err)
	}
	after, err := w.Capture()
	if err != nil {
		t.Fatal(err)
	}
	pairs, err := w.MergeExternal(before, after)
	if err != nil {
		t.Fatal(err)
	}
	if len(pairs) != 1 || pairs[0].Forward.Kind != KindRedirect || len(pairs[0].Forward.Content) != 0 {
		t.Fatalf("pairs = %+v，应当是一条空内容 redirect", pairs)
	}
	if err := pairs[0].Inverse.Apply(w); err != nil {
		t.Fatal(err)
	}
	got, err := w.ReadBytes("p.txt")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "abc" {
		t.Fatalf("撤销后 = %q", got)
	}
}

// 同一组快照两次补账，指令序列必须完全相同。
func TestMergeExternalIsDeterministic(t *testing.T) {
	w := tempWorld(t)
	for path, content := range map[string]string{
		"old1.txt": "one\n",
		"old2.txt": "two\n",
		"edit.txt": "before\n",
		"z.txt":    "gone\n",
	} {
		if err := w.WriteBytes(path, []byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	before, err := w.Capture()
	if err != nil {
		t.Fatal(err)
	}
	if err := w.Rename("old1.txt", "new1.txt"); err != nil {
		t.Fatal(err)
	}
	if err := w.Rename("old2.txt", "new2.txt"); err != nil {
		t.Fatal(err)
	}
	if err := w.WriteBytes("edit.txt", []byte("after\n")); err != nil {
		t.Fatal(err)
	}
	if err := w.WriteBytes("added.txt", []byte("added\n")); err != nil {
		t.Fatal(err)
	}
	if err := w.Remove("z.txt"); err != nil {
		t.Fatal(err)
	}
	after, err := w.Capture()
	if err != nil {
		t.Fatal(err)
	}
	first, err := w.MergeExternal(before, after)
	if err != nil {
		t.Fatal(err)
	}
	second, err := w.MergeExternal(before, after)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(first, second) {
		t.Fatalf("两次补账结果不同：\nfirst  %+v\nsecond %+v", first, second)
	}
}

// 删除按路径深度倒序：深的先删，同深度按路径排序。
func TestMergeExternalDeletesDeepPathsFirst(t *testing.T) {
	w := tempWorld(t)
	for path, content := range map[string]string{
		"a/b/c.txt": "c",
		"a/d.txt":   "d",
		"top.txt":   "t",
	} {
		if err := w.WriteBytes(path, []byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	before, err := w.Capture()
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"top.txt", "a/d.txt", "a/b/c.txt"} {
		if err := w.Remove(path); err != nil {
			t.Fatal(err)
		}
	}
	after, err := w.Capture()
	if err != nil {
		t.Fatal(err)
	}
	pairs, err := w.MergeExternal(before, after)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, pair := range pairs {
		got = append(got, pair.Forward.Path)
	}
	want := []string{"a/b/c.txt", "a/d.txt", "top.txt"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("删除顺序 = %v，应当 = %v", got, want)
	}
}

// 纯删除的正元要把邻居字节一起算进切片，逆元才锚得回来。
func TestMergeExternalPureDeletionBorrowsNeighborBytes(t *testing.T) {
	cases := []struct {
		name    string
		prior   string
		content string
	}{
		{"borrow left", "abcdef", "abdef"},
		{"borrow right", "xabc", "abc"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := tempWorld(t)
			if err := w.WriteBytes("p", []byte(tc.prior)); err != nil {
				t.Fatal(err)
			}
			before, err := w.Capture()
			if err != nil {
				t.Fatal(err)
			}
			if err := w.WriteBytes("p", []byte(tc.content)); err != nil {
				t.Fatal(err)
			}
			after, err := w.Capture()
			if err != nil {
				t.Fatal(err)
			}
			pairs, err := w.MergeExternal(before, after)
			if err != nil {
				t.Fatal(err)
			}
			if len(pairs) != 1 || pairs[0].Forward.Kind != KindSplice || len(pairs[0].Forward.Content) == 0 {
				t.Fatalf("pairs = %+v，应当是一条插入段非空的 splice", pairs)
			}
			// 正元按前像重放一遍应当得到后像；逆元再撤回来。
			forward, inverse := pairs[0].Forward, pairs[0].Inverse
			if err := w.WriteBytes("p", []byte(tc.prior)); err != nil {
				t.Fatal(err)
			}
			if err := forward.Apply(w); err != nil {
				t.Fatalf("forward: %v", err)
			}
			got, err := w.ReadBytes("p")
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != tc.content {
				t.Fatalf("正元重放 = %q，应当 = %q", got, tc.content)
			}
			if err := inverse.Apply(w); err != nil {
				t.Fatal(err)
			}
			got, err = w.ReadBytes("p")
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != tc.prior {
				t.Fatalf("逆元 = %q，应当 = %q", got, tc.prior)
			}
		})
	}
}

// 走真实的链：一条含 splice 的记录，Undo 之后字节完全回到 before。
func TestMergeExternalSpliceUndoThroughChain(t *testing.T) {
	w := tempWorld(t)
	chain, err := OpenChain(w.State())
	if err != nil {
		t.Fatal(err)
	}
	prior := []byte("line one\nline two\n")
	if err := w.WriteBytes("code.txt", prior); err != nil {
		t.Fatal(err)
	}
	before, err := w.Capture()
	if err != nil {
		t.Fatal(err)
	}
	if err := w.WriteBytes("code.txt", []byte("line 1\nline two\n")); err != nil {
		t.Fatal(err)
	}
	after, err := w.Capture()
	if err != nil {
		t.Fatal(err)
	}
	pairs, err := w.MergeExternal(before, after)
	if err != nil {
		t.Fatal(err)
	}
	if len(pairs) != 1 || pairs[0].Forward.Kind != KindSplice {
		t.Fatalf("pairs = %+v，应当是一条 splice", pairs)
	}
	if _, err := chain.AppendAtom("formatter", "", "g1", 1, pairs); err != nil {
		t.Fatal(err)
	}
	if _, err := chain.Undo(w); err != nil {
		t.Fatalf("undo: %v", err)
	}
	got, err := w.ReadBytes("code.txt")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, prior) {
		t.Fatalf("走链撤销后 = %q，应当 = %q", got, prior)
	}
	records, err := chain.Records()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 2 {
		t.Fatalf("链上有 %d 条记录，应当 = 2", len(records))
	}
}
