package cases

// 指令词表的登记表：每种 op 都必须在这里出现，并说明它的逆元由什么保证。
//
// 这不是 M2 的正式注册表（那张表还要带版本的 schema、前置条件、认证证据）；
// 它是一条**卡口**：有人往 world 里加了新 op，却没有同时给出「逆元靠什么成立」，
// 这个包就会红。十二格用例实际用到的 op 也按这张表对账。
//
// 逆元不要求和正向同构。登记表用 Law/Granularity/Residual 表达补偿定律：
//
//	pre(s, op) ⟹ apply(apply(s, op), comp) ≈_g s
//
// g 是 Granularity；g 之外没恢复的东西必须在 Residual 里明说。已证的条目还要
// 指到 spec/*.dfy 里真实存在的 lemma，不会因为改名而悄悄失联。

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"reassay/world"
)

// Law 是逆元的定律形状。
type Law string

const (
	// LawExact：逆元与正向在原子的状态上严格互逆（字节精确）。
	LawExact Law = "exact"
	// LawCompensate：逆元是补偿——只保证在 Granularity 上恢复，粒度外的差别
	// 是 Residual 里显式声明的残留。
	LawCompensate Law = "compensate"
)

// Granularity 是补偿定律承诺恢复的粒度。
type Granularity string

const (
	GranBytes Granularity = "bytes"
	GranLines Granularity = "lines"
	GranPaths Granularity = "paths"
	GranTree  Granularity = "tree"
)

// opLaw 是一种 op 的逆元依据。
type opLaw struct {
	Law         Law
	Granularity Granularity
	// Anchor 说明逆元靠什么定位：内容、行号、路径、前像摘要……
	Anchor string
	// Residual 是不被恢复、但被显式承认的东西（"none" 表示没有）。
	Residual string
	// Spec 指到证明它的 Dafny 定理；空表示还没有形式化模型。
	Spec string
	// Proven 表示 spec/ 里已经证过。false 不一定是错，但必须在 Why 里写清
	// 靠什么（测试/构造方式）兜底，否则就是「没人知道它对不对」。
	Proven bool
	// Test 是兜底测试的函数名（Proven=false 时必填）。非空就必须真的存在。
	Test string
	Why  string
}

// opLaws 覆盖 world.Kinds() 的全部条目。新增 op 必须在这里加一行。
var opLaws = map[world.Kind]opLaw{
	world.KindRedirect: {
		Law: LawExact, Granularity: GranBytes,
		Anchor:   "路径 + 前像字节",
		Residual: "只还原字节；WriteBytes 顺手建的父目录与 mode/mtime 不还原",
		Spec:     "spec/Inverse.dfy T2_Redirect", Proven: true,
		Test: "TestRedirectRoundTripExistingFile",
		Why:  "整文件写；逆元是前像本身，前像不存在则 unlink",
	},
	world.KindRedirectAppend: {
		Law: LawExact, Granularity: GranBytes,
		Anchor:   "路径 + 追加前的整段字节",
		Residual: "只还原字节；父目录副作用与 mode/mtime 不还原",
		Spec:     "spec/Inverse.dfy T2_RedirectAppend", Proven: true,
		Test: "TestRedirectAppendRoundTrip",
		Why:  "追加；逆元写回追加前的整段字节",
	},
	// sed 四类是**行粒度补偿**：字节层的 mode/mtime 不在定律里，但必须在这里
	// 被点名；不写就等于假装恢复了。
	world.KindSedSubst: {
		Law: LawCompensate, Granularity: GranLines,
		Anchor:   "行号 + 记录的行内容",
		Residual: "文件 mode/mtime",
		Spec:     "spec/Compensation.dfy T2_SedSubst", Proven: true,
		Test: "TestSedSubstRoundTrip",
		Why:  "替换；逆元记下原行并按行锚定，行粒度上恢复",
	},
	world.KindSedInsert: {
		Law: LawCompensate, Granularity: GranLines,
		Anchor:   "行号（插入的位置）",
		Residual: "文件 mode/mtime",
		Spec:     "spec/Compensation.dfy T2_SedInsert", Proven: true,
		Test: "TestSedInsertRoundTrip",
		Why:  "插入；逆元删掉插入的那一行，行号由正向确定",
	},
	world.KindSedDelete: {
		Law: LawCompensate, Granularity: GranLines,
		Anchor:   "行号 + 记录的行内容",
		Residual: "文件 mode/mtime",
		Spec:     "spec/Compensation.dfy T2_SedDelete", Proven: true,
		Test: "TestSedDeleteRoundTrip",
		Why:  "删除；逆元把删掉的行按行号插回去",
	},
	world.KindSedRestore: {
		Law: LawCompensate, Granularity: GranLines,
		Anchor:   "行号 + 锚点行内容必须等于 post",
		Residual: "文件 mode/mtime",
		Spec:     "spec/Compensation.dfy T2_SedRestore", Proven: true,
		Test: "TestSedRestoreIsContentAnchored",
		Why:  "sed 的补偿；把 post 行换回 pre，锚点对不上就拒绝",
	},
	world.KindSplice: {
		Law: LawExact, Granularity: GranBytes,
		Anchor:   "字节偏移 + post 内容",
		Residual: "只覆盖窗口内字节；mode/mtime 不还原",
		Spec:     "spec/Inverse.dfy T2_Splice", Proven: true,
		Test: "TestSpliceRejectsOutOfBounds",
		Why:  "字节窗口替换；逆元 splice_restore 用 pre/post 锚定，空 post 拒绝",
	},
	world.KindSpliceRestore: {
		Law: LawExact, Granularity: GranBytes,
		Anchor:   "post 内容在文件中的唯一位置（hint 消歧）",
		Residual: "内容锚点有歧义时拒绝，不猜；mode/mtime 不还原",
		Spec:     "spec/Inverse.dfy T2_SpliceRestore", Proven: true,
		Test: "TestSpliceRestoreIsContentAnchored",
		Why:  "splice 的逆元；内容锚定，窗口有歧义就拒绝",
	},
	world.KindRm: {
		Law: LawExact, Granularity: GranPaths,
		Anchor:   "路径 + 前像摘要（Pre）",
		Residual: "隐藏集必须完整，见 ErrNoHidden；mode/mtime 不还原",
		Spec:     "spec/Inverse.dfy T2_Rm", Proven: true,
		Test: "TestRmUndoRejectsTamperedHiddenPreImage",
		Why:  "删除前把字节搬进隐藏集；逆元 rm_undo 从隐藏集取回并校验 digest",
	},
	world.KindRmUndo: {
		Law: LawExact, Granularity: GranPaths,
		Anchor:   "路径 + 前像摘要（Pre）",
		Residual: "依赖 hidden 或对象库里的前像；摘要不符即拒绝（ErrHiddenDigestMismatch）",
		Spec:     "spec/Compensation.dfy T2_RmUndo", Proven: true,
		Test: "TestRmUndoAfterPathRecreated",
		Why:  "rm 的逆元本身；靠记录的摘要定位前像，反向是 rm",
	},
	world.KindUnlink: {
		Law: LawExact, Granularity: GranPaths,
		Anchor:   "路径 + 前像字节（不存在则空操作）",
		Residual: "真删除不进隐藏集；前像不存在时补偿是空操作；mode/mtime 不还原",
		Spec:     "spec/Inverse.dfy T2_Unlink", Proven: true,
		Test: "TestUnlinkLeavesNoHiddenCopy",
		Why:  "真删除；只当创建型写的逆元用，前像不存在时是空操作",
	},
	world.KindCp: {
		Law: LawExact, Granularity: GranBytes,
		Anchor:   "目标路径 + 目标前像",
		Residual: "只还原目标字节；目标父目录的副作用与 mode/mtime 不还原",
		Spec:     "spec/Inverse.dfy T2_Cp", Proven: true,
		Test: "TestCpRoundTripExistingTarget",
		Why:  "复制；逆元删掉目标（目标原本不存在）或写回目标前像",
	},
	world.KindMv: {
		Law: LawExact, Granularity: GranPaths,
		Anchor:   "源/目标路径成对",
		Residual: "会清掉目标路径的隐藏标记（spec/probe ②）；mode/mtime 不在模型里",
		Spec:     "spec/Inverse.dfy T2_Mv", Proven: true,
		Test: "TestMvRoundTrip",
		Why:  "改名；逆元是反向改名",
	},
	world.KindMkdir: {
		Law: LawExact, Granularity: GranTree,
		Anchor:   "路径",
		Residual: "目录不在 S 模型里，证明只覆盖 S 的恒等",
		Spec:     "spec/Inverse.dfy T2_Mkdir", Proven: true,
		Test: "TestMkdirRoundTrip",
		Why:  "建目录；逆元是 rmdir（只能删空的）",
	},
	world.KindRmdir: {
		Law: LawExact, Granularity: GranTree,
		Anchor:   "路径",
		Residual: "目录不在 S 模型里，证明只覆盖 S 的恒等",
		Spec:     "spec/Inverse.dfy T2_Rmdir", Proven: true,
		Test: "TestRmdirRoundTrip",
		Why:  "删空目录；逆元是重建目录",
	},
	// 世界之外的效果：S 是世界的字节，而这三种东西不在 S 里。为它们写字节级
	// 定理只会是假话，所以只登记补偿定律，不登记证明。
	world.KindExtEffect: {
		Law: LawCompensate, Granularity: GranPaths,
		Anchor:   "资源标识（HEAD / 镜像 id / 请求行）",
		Residual: "只记标识不记内容；补偿是动作，需要人或有执行器的撤销流程",
		Proven:   false,
		Test:     "TestEffectIsRecorded",
		Why:      "效果发生在世界之外（.git / docker daemon / 远端），S 是世界的字节；字节级定理在这里只能靠假设「门外面什么都没发生」，而那是假的",
	},
	world.KindExtEffectUndo: {
		Law: LawCompensate, Granularity: GranPaths,
		Anchor:   "同上：资源标识（HEAD / 镜像 id / 请求行）",
		Residual: "不执行任何动作；撤销到这里会大声拒绝并打印补偿命令",
		Proven:   false,
		Test:     "TestUndoRefusesAtEffect",
		Why:      "没有可执行的逆元：逆元是给人看的补偿命令，执行它要人判断（reset --hard 会吃掉未提交的改动），所以只能拒绝",
	},
}

// checkOpRegistry 要求登记表与 world 的词表一一对应。
//
// 两个方向都要查：表里多出来的条目是死条目，词表里漏登记的条目等于没人认领。
func checkOpRegistry(kinds []world.Kind) error {
	if len(opLaws) != len(kinds) {
		return fmt.Errorf("登记表有 %d 条，world 的词表有 %d 条", len(opLaws), len(kinds))
	}
	for _, kind := range kinds {
		if _, ok := opLaws[kind]; !ok {
			return fmt.Errorf("%s 在词表里，但登记表没有它：它的逆元靠什么成立？", kind)
		}
	}
	for kind := range opLaws {
		found := false
		for _, k := range kinds {
			if k == kind {
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("登记表里的 %s 不在 world 的词表里（死条目）", kind)
		}
	}
	return nil
}

// checkOpLaws 要求每条都写清补偿定律的五个要素，并拦住自相矛盾的标注。
func checkOpLaws() error {
	for _, kind := range sortedKinds() {
		law := opLaws[world.Kind(kind)]
		switch {
		case law.Law == "":
			return fmt.Errorf("%s 没写 Law：它的逆元是精确的，还是补偿？", kind)
		case law.Law != LawExact && law.Law != LawCompensate:
			return fmt.Errorf("%s 的 Law=%q 不是 %q 或 %q", kind, law.Law, LawExact, LawCompensate)
		case law.Granularity == "":
			return fmt.Errorf("%s 没写 Granularity：补偿承诺恢复到哪一层？", kind)
		case law.Anchor == "":
			return fmt.Errorf("%s 没写 Anchor：逆元靠什么定位？", kind)
		case law.Residual == "":
			return fmt.Errorf("%s 没写 Residual：没恢复的东西是声明残留，不能空着", kind)
		case law.Why == "":
			return fmt.Errorf("%s 没写 Why", kind)
		}
		switch law.Granularity {
		case GranBytes, GranLines, GranPaths, GranTree:
		default:
			return fmt.Errorf("%s 的 Granularity=%q 不在词表里", kind, law.Granularity)
		}
		// 字节粒度的「补偿」若没有残差，就等于精确逆元；标成补偿是在含糊其辞。
		if law.Law == LawCompensate && law.Granularity == GranBytes &&
			strings.EqualFold(law.Residual, "none") {
			return fmt.Errorf(
				"%s 标成字节粒度补偿，却没有声明残留：字节粒度无残差的补偿就是精确逆元，应标 %s",
				kind, LawExact)
		}
	}
	return nil
}

// checkOpCoverage 检查用例实际用到的 op：必须都登记过；没形式化模型的要能报出来。
//
// minimum 是这套用例必须覆盖到的 op：只要这几条还在，撤销路径就不是只测了
// 一种「整文件重写」。
func checkOpCoverage(used map[world.Kind]bool) (proven, unproven []string, err error) {
	minimum := []world.Kind{world.KindSplice, world.KindRedirect, world.KindRm}
	for _, kind := range minimum {
		if !used[kind] {
			return nil, nil, fmt.Errorf("十二格没有用到 %s：撤销路径覆盖不到它", kind)
		}
	}
	for kind := range used {
		law, ok := opLaws[kind]
		if !ok {
			return nil, nil, fmt.Errorf("用例用到了未登记的 %s", kind)
		}
		if law.Proven {
			proven = append(proven, string(kind))
		} else {
			unproven = append(unproven, string(kind))
		}
	}
	sort.Strings(proven)
	sort.Strings(unproven)
	return proven, unproven, nil
}

// checkSpecReferences 要求登记表里「已证」的每一条，都能在某个 Dafny 文件里
// 找到对应的 lemma 名字；未证的条目必须写明兜底理由。
//
// 加这一条是因为：注册表写「靠 T2_Splice」而 spec 里那个 lemma 被改名/删掉时，
// 光看 Go 代码永远是绿的。证明和代码之间必须有一个会红的连接点。
func checkSpecReferences(specDir string) error {
	text, err := readDafnyText(specDir)
	if err != nil {
		return err
	}
	for _, kind := range sortedKinds() {
		law := opLaws[world.Kind(kind)]
		if !law.Proven {
			if law.Why == "" {
				return fmt.Errorf("%s 没证，也没写 Why：没人知道它对不对", kind)
			}
			continue
		}
		fields := strings.Fields(law.Spec)
		if len(fields) < 2 {
			return fmt.Errorf("%s 标了已证，却没写 lemma 名：%q", kind, law.Spec)
		}
		lemma := fields[len(fields)-1]
		if !strings.Contains(text, "lemma "+lemma+"(") &&
			!strings.Contains(text, "lemma "+lemma+" ") {
			return fmt.Errorf("%s 说靠 %s，但 %s 里找不到 lemma %s",
				kind, lemma, specDir, lemma)
		}
	}
	return nil
}

// checkTestReferences 是「登记表 → 单测」的连接点：Test 写了名字，就必须真的
// 存在一个 func <name>(。否则改个测试名，兜底就从「有」变成「无」而没人发现。
func checkTestReferences(root string) error {
	found := make(map[string]bool)
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			// testdata 里是被测项目的测试，不是本仓库的 Test；不能拿来充数。
			if d.Name() == "testdata" || d.Name() == ".git" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(d.Name(), ".go") {
			return nil
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for _, m := range testFuncRE.FindAllStringSubmatch(string(raw), -1) {
			found[m[1]] = true
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("扫描 %s 里的测试：%w", root, err)
	}
	for _, kind := range sortedKinds() {
		name := opLaws[world.Kind(kind)].Test
		if name == "" {
			continue
		}
		if !found[name] {
			return fmt.Errorf("%s 说靠 %s，但 %s 下找不到 func %s(", kind, name, root, name)
		}
	}
	return nil
}

var testFuncRE = regexp.MustCompile(`(?m)^func\s+([A-Za-z_]\w*)\s*\(`)

// sortedKinds 让错误按 op 名稳定排序，测试输出可读。
func sortedKinds() []string {
	kinds := make([]string, 0, len(opLaws))
	for kind := range opLaws {
		kinds = append(kinds, string(kind))
	}
	sort.Strings(kinds)
	return kinds
}

// readDafnyText 把所有 .dfy 拼起来：lemma 可能定义在任何文件，不限于 Inverse.dfy。
func readDafnyText(specDir string) (string, error) {
	entries, err := os.ReadDir(specDir)
	if err != nil {
		return "", fmt.Errorf("读 %s：%w", specDir, err)
	}
	var b strings.Builder
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".dfy") {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(specDir, e.Name()))
		if err != nil {
			return "", fmt.Errorf("读 %s：%w", e.Name(), err)
		}
		b.Write(raw)
		b.WriteString("\n")
	}
	return b.String(), nil
}
