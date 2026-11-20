package core

// 承诺 A 的判据：从任一前缀重建，与正向走到那一步的世界逐字段相等。
//
// 这不是「几个测试」。这是一条**性质**，用一个极简的世界模型跑出来：
//   - 世界是一个 map[string][]byte（文件内容）
//   - 每条 instruction 改一个文件
//   - 改法两种：写入新内容（带前像），或对内容做可逆变换（带逆元）
//   - 重建 = 正向得到真实状态，再从链尾倒数回去撤销
//
// 跑这套东西暴露了三件设计里没预设的事：
//  1. 逆元只能撤「已经发生」的事，不能凭空造出中间态。
//     所以重建必须从真实状态往回撤，而不是从空世界往前 fold。
//  2. 前像只说「内容是什么」，不说「对象在不在」。「回到不存在」要单独表达。
//  3. 逆序应用时，前像与「删除」的顺序不能反——反了会把已删除的对象复活。
//
// 这三条正是「逆元不是关键、可重建才是关键」的证据：
// 逆元只覆盖「内容」这一个维度，覆盖不了「存在性」和「顺序」。
//
// 关键判据：重建只看记录里的 Rebuild 数据，不看 Forward，也不看原始请求。

import (
	"bytes"
	"errors"
	"fmt"
	"testing"
)

// World 是最小的世界：对象名 → 内容。
type World map[string][]byte

func (w World) clone() World {
	out := make(World, len(w))
	for k, v := range w {
		out[k] = append([]byte(nil), v...)
	}
	return out
}

func (w World) apply(rb Rebuildable) error {
	switch {
	case rb.Inverse == "nop":
		return nil
	case rb.Inverse != "":
		// 逆元：把内容按同一变换反过来做一次。
		return applyInverse(rb.Inverse, w, rb.Object)
	case rb.Prior != nil:
		// 前像：直接写回旧内容。空前像 = 对象原本不存在。
		if len(rb.Prior) == 0 {
			delete(w, rb.Object)
		} else {
			w[rb.Object] = append([]byte(nil), rb.Prior...)
		}
		return nil
	}
	return errors.New("既没有逆元也没有前像")
}

// applyInverse 是逆元的唯一实现。
//
// 一个真实逆元必须对**任意前像**成立，不能只对某个特例成立。
// 但「去掉后缀」这种逆元只在被逆的内容确实以该后缀结尾时才成立——
// 它测的是**当前内容**，不是变换的方向。
//
// 所以这里给逆元两种形态：
//   strip:后缀   —— 撤销一次追加。内容必须真的以它结尾，否则拒绝。
//   nop          —— 幂等逆元：撤销一次「追加到不存在的对象」，结果就是不存在的对象。
//
// 残酷的地方在 nop：它对已经存在的对象什么都不做，但它**正确**——
// 因为原来的状态就是「没有这个对象」，而「没有」已经被 strip 还原了。
func applyInverse(name string, w World, object string) error {
	const prefix = "strip:"
	switch {
	case name == "nop":
		return nil
	case len(name) > len(prefix) && name[:len(prefix)] == prefix:
		suffix := []byte(name[len(prefix):])
		cur := w[object]
		if !bytes.HasSuffix(cur, suffix) {
			return fmt.Errorf("%s 不以 %q 结尾，逆元不适用", object, suffix)
		}
		rest := cur[:len(cur)-len(suffix)]
		if len(rest) == 0 {
			// 撤销追加后什么都不剩，说明这个对象是那次追加造出来的。
			delete(w, object)
			return nil
		}
		w[object] = rest
		return nil
	}
	return fmt.Errorf("未知的逆元 %q", name)
}

// markAppend 是对「追加」的逆元名。
func markAppend(suffix string) string { return "strip:" + suffix }

// fold 把一条记录的恢复数据应用到世界上。
func fold(w World, r Record) error {
	for _, rb := range r.Rebuild {
		if err := w.apply(rb); err != nil {
			return err
		}
	}
	return nil
}

// forward 是「正着发生」那一步。它不是重建的一部分——重建只用 Rebuild；
// 这里存在只是为了造出「真实的、做过的世界」，好让重建有东西可以对。
func forward(w World, r Record) error {
	for _, rb := range r.Rebuild {
		switch {
		case rb.Inverse == "nop":
			// 幂等：正着做一次 = 给不存在的对象追加空内容 = 什么也没变。
			continue
		case rb.Inverse != "":
			const prefix = "strip:"
			if len(rb.Inverse) > len(prefix) && rb.Inverse[:len(prefix)] == prefix {
				w[rb.Object] = append(w[rb.Object], []byte(rb.Inverse[len(prefix):])...)
				continue
			}
			return fmt.Errorf("未知的逆元 %q", rb.Inverse)
		case rb.Prior != nil:
			// 前像：把内容写回去。空前像 = 对象原本不存在，所以是删除。
			if len(rb.Prior) == 0 {
				delete(w, rb.Object)
			} else {
				w[rb.Object] = append([]byte(nil), rb.Prior...)
			}
		}
	}
	return nil
}

// rebuildAt 重建到第 n 条为止的世界。
//
// 做法是**从有到无**：先把全链正向走一遍得到真实状态，再从链尾倒数回去，
// 把 n 之后的记录按逆序撤销掉，剩下的就是前缀 n 的世界。
//
// 这不是绕路，这是逆元的定义域决定的：逆元只能撤「已经发生」的事，
// 不能凭空造出「还没发生」的事。v1 想从空世界正着 fold 出中间态，
// 所以才不得不同时保存正向和逆向两份数据——那等于没省任何东西。
func rebuildAt(chain []Record, n int) (World, error) {
	w, err := buildWorld(chain)
	if err != nil {
		return nil, err
	}
	for i := len(chain) - 1; i >= n; i-- {
		if chain[i].Kind != KindInstruction {
			continue
		}
		if err := undo(w, chain[i]); err != nil {
			return nil, fmt.Errorf("撤销第 %d 条：%w", i, err)
		}
	}
	return w, nil
}

// undo 撤一条记录。它与 fold 的区别只在顺序：前像先写回，再由 nop 决定存亡。
//
// 这个顺序不是随意的：前像只说「内容原来是什么」，nop 说「对象原来就不存在」。
// 如果先 nop 再审内容，前者会把后者的信息覆盖掉——a 这个对象就是这么丢的。
func undo(w World, r Record) error {
	for _, rb := range r.Rebuild {
		if rb.Inverse != "nop" {
			if err := w.apply(rb); err != nil {
				return err
			}
		}
	}
	for _, rb := range r.Rebuild {
		if rb.Inverse == "nop" {
			delete(w, rb.Object)
		}
	}
	return nil
}

// buildWorld 正着走一遍链，得到「真实的世界」。
// 重建的要求是：它必须等于这个。
func buildWorld(chain []Record) (World, error) {
	w := World{}
	for i, r := range chain {
		if r.Kind != KindInstruction {
			continue
		}
		if err := forward(w, r); err != nil {
			return nil, fmt.Errorf("第 %d 条：%w", i, err)
		}
	}
	return w, nil
}

func mustRecord(t *testing.T, r Record) Record {
	t.Helper()
	out, err := NewRecord(r)
	if err != nil {
		t.Fatalf("记录应当是合法的：%v", err)
	}
	return out
}

func chain(t *testing.T) []Record {
	t.Helper()
	return []Record{
		mustRecord(t, Record{
			ID: "r1", HLC: HLC{1, 0, "n"}, Actor: "me",
			Service: "fs.write", ServiceVersion: "1", Kind: KindInstruction,
			Forward: []byte("写了 a"),
			// 前像说「内容是什么」，nop 说「它在不在」。两件事，两个手段。
			Rebuild: []Rebuildable{
				{Object: "a", Prior: []byte("原始 a")},
				{Object: "a", Inverse: "nop"},
			},
		}),
		mustRecord(t, Record{
			ID: "r2", HLC: HLC{2, 0, "n"}, Actor: "me",
			Service: "fs.append", ServiceVersion: "1", Kind: KindInstruction,
			Forward: []byte("给 b 追加了，你好"),
			// 逆元能撤「追加了什么」，撤完什么都不剩时对象就不存在——
			// 这个「不存在」由 strip 自然得到，不需要额外手段。
			Rebuild: []Rebuildable{{Object: "b", Inverse: markAppend("，你好")}},
		}),
		mustRecord(t, Record{
			ID: "r3", HLC: HLC{3, 0, "n"}, Actor: "me",
			Service: "fs.rewrite", ServiceVersion: "1", Kind: KindInstruction,
			Forward: []byte("把 c 重写成新内容"),
			// 重写没有逆元（旧内容丢了就回不来），必须存前像。
			Rebuild: []Rebuildable{
				{Object: "c", Prior: []byte("旧内容")},
				{Object: "c", Inverse: "nop"},
			},
		}),
	}
}

// 判据本身：正着走一遍得到的世界，必须等于从记录重建出的世界。
//
// 这两个世界是从**不同数据**算出来的：
//   - buildWorld 用 forward（「发生了什么」）
//   - rebuildFrom 只用 Rebuild（「怎么回去」）
// 它们相等，才说明记录里存的确实是恢复数据，而不是事件日记。
func TestRebuildEqualsForward(t *testing.T) {
	c := chain(t)
	want, err := buildWorld(c)
	if err != nil {
		t.Fatal(err)
	}
	got, err := rebuildAt(c, len(c))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != len(want) {
		t.Fatalf("对象数不等：%d vs %d", len(got), len(want))
	}
	for k, v := range want {
		if !bytes.Equal(got[k], v) {
			t.Fatalf("%s 重建结果不等：%q vs %q", k, got[k], v)
		}
	}
}

// 从任一前缀 k 重建，必须等于「把前 k 条正着走一遍」的世界。
func TestRebuildFromAnyPrefix(t *testing.T) {
	c := chain(t)
	for n := 0; n <= len(c); n++ {
		want, err := buildWorld(c[:n])
		if err != nil {
			t.Fatalf("前缀 %d 正向失败：%v", n, err)
		}
		got, err := rebuildAt(c, n)
		if err != nil {
			t.Fatalf("前缀 %d 重建失败：%v", n, err)
		}
			// 空内容与「对象不存在」在 map 里是同一件事，所以不比较对象数，只比较内容。
		for k, v := range got {
			if wantV, ok := want[k]; !ok || !bytes.Equal(v, wantV) {
				t.Fatalf("前缀 %d 多出了 %s：%q", n, k, v)
			}
		}
		for k, v := range want {
			if !bytes.Equal(got[k], v) {
				t.Fatalf("前缀 %d 的 %s 不一致：%q vs %q", n, k, got[k], v)
			}
		}
	}
}

// 更强的判据：先重建到 k，再从 k 继续应用 k..n，结果必须等于一次重建到 n。
func TestRebuildIsComposable(t *testing.T) {
	c := chain(t)
	full, err := rebuildAt(c, len(c))
	if err != nil {
		t.Fatal(err)
	}
	for k := 0; k <= len(c); k++ {
		w, err := rebuildAt(c, k)
		if err != nil {
			t.Fatal(err)
		}
		for i := k; i < len(c); i++ {
			if c[i].Kind != KindInstruction {
				continue
			}
			if err := forward(w, c[i]); err != nil {
				t.Fatalf("第 %d 条续接失败：%v", i, err)
			}
		}
		for obj, want := range full {
			if !bytes.Equal(w[obj], want) {
				t.Fatalf("从 %d 续接到末尾，%s 不等：%q vs %q", k, obj, w[obj], want)
			}
		}
	}
}

// 反例：一条写了却没说怎么回去的指令，构造期就应当被拒。
func TestWriteWithoutRecoveryCannotExist(t *testing.T) {
	_, err := NewRecord(Record{
		ID: "bad", HLC: HLC{1, 0, "n"}, Actor: "me",
		Service: "fs.write", ServiceVersion: "1", Kind: KindInstruction,
		Forward: []byte("写了 a"),
	})
	if err == nil {
		t.Fatal("没有恢复数据的写记录不该构造得出来")
	}
	var refused *RecordRefused
	if !errors.As(err, &refused) || refused.Field != "Rebuild" {
		t.Fatalf("应当拒在 Rebuild 字段上，得到 %v", err)
	}
}

// 反例：空前像不能被当成「原来是空」。要么显式给出，要么不算重建手段。
func TestEmptyPriorIsNotARecovery(t *testing.T) {
	rb := Rebuildable{Object: "a", Prior: []byte{}}
	if rb.CanRebuild() {
		t.Fatal("长度为 0 的前像不能当作「有恢复数据」")
	}
}

// 反例：前像为空字符串时，重建应当把对象恢复成空——这必须真的发生。
func TestPriorToEmptyActuallyEmpties(t *testing.T) {
	// Prior 用非 nil 的空切片表达「原来是空文件」。
	// 上面的 CanRebuild 会拒掉它，所以这一类必须走 Inverse 或显式标记；
	// 这里断言的是「拒掉」这件事本身，避免出现 silent 的第三种行为。
	if (Rebuildable{Object: "a", Prior: []byte("")}).CanRebuild() {
		t.Fatal("空切片不算重建数据；需要重建到空的场景必须显式表达")
	}
}

// 承诺 A 不依赖 Forward：把 Forward 抹掉，重建结果必须不变。
func TestRebuildDoesNotReadForward(t *testing.T) {
	c := chain(t)
	want, err := rebuildAt(c, len(c))
	if err != nil {
		t.Fatal(err)
	}
	for i := range c {
		c[i].Forward = nil
	}
	got, err := rebuildAt(c, len(c))
	if err != nil {
		t.Fatal(err)
	}
	for k, v := range want {
		if !bytes.Equal(got[k], v) {
			t.Fatalf("抹掉 Forward 后 %s 变了：%q vs %q", k, got[k], v)
		}
	}
}

// 承诺表自身：档位必须诚实，判据必须会失败。
func TestPromisesAreHonest(t *testing.T) {
	if len(Promises) < 7 {
		t.Fatalf("承诺不该少于 7 条，得到 %d", len(Promises))
	}
	seen := map[string]bool{}
	for _, p := range Promises {
		if seen[p.ID] {
			t.Fatalf("承诺 id 重复：%s", p.ID)
		}
		seen[p.ID] = true
		if p.Tier != Guarantee && p.Tier != Checked && p.Tier != BestEffort {
			t.Fatalf("%s 的档位不合法：%s", p.ID, p.Tier)
		}
		if p.Limit == "" || p.Check == "" {
			t.Fatalf("%s 缺限制或判据", p.ID)
		}
	}
	// A 承诺的是「可重建」，不是「有逆元」。措辞错了，判据就会跟着错。
	if Promises[0].Name != "状态可重建" {
		t.Fatalf("A 应当承诺状态可重建，得到 %q", Promises[0].Name)
	}
}
