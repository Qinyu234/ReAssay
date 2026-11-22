package cases

// 指令词表的登记表：每种 op 都必须在这里出现，并说明它的逆元由什么保证。
//
// 这不是 M2 的正式注册表（那张表还要带版本的 schema、前置条件、认证证据）；
// 它是一条**卡口**：有人往 world 里加了新 op，却没有同时给出「逆元靠什么成立」，
// 这个包就会红。十二格用例实际用到的 op 也按这张表对账。

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"reassay/world"
)

// opLaw 是一种 op 的逆元依据。
type opLaw struct {
	// Spec 指到证明它的 Dafny 定理；空表示还没有形式化模型。
	Spec string
	// Proven 表示 spec/ 里已经证过。false 不一定是错，但必须在 Why 里写清
	// 靠什么（测试/构造方式）兜底，否则就是「没人知道它对不对」。
	Proven bool
	Why    string
}

// opLaws 覆盖 world.Kinds() 的全部条目。新增 op 必须在这里加一行。
var opLaws = map[world.Kind]opLaw{
	world.KindRedirect: {
		Spec: "spec/Inverse.dfy T2_Redirect", Proven: true,
		Why: "整文件写；逆元是前像本身，前像不存在则 unlink",
	},
	world.KindRedirectAppend: {
		Spec: "spec/Inverse.dfy T2_RedirectAppend", Proven: true,
		Why: "追加；逆元把追加的那段裁掉，长度不足则拒绝",
	},
	world.KindSedSubst: {
		Spec: "", Proven: false,
		Why: "替换；逆元记下原行并按行锚定。spec 的 Op 里没有建模 sed 四类，只有单测",
	},
	world.KindSedInsert: {
		Spec: "", Proven: false,
		Why: "插入；逆元删掉插入的行。spec 未建模，只有单测",
	},
	world.KindSedDelete: {
		Spec: "", Proven: false,
		Why: "删除；逆元把删掉的行按行号插回去。spec 未建模，只有单测",
	},
	world.KindSedRestore: {
		Spec: "", Proven: false,
		Why: "sed 的逆元；再取一次逆元即回到正向。spec 未建模，只有单测",
	},
	world.KindSplice: {
		Spec: "spec/Inverse.dfy T2_Splice", Proven: true,
		Why: "字节窗口替换；逆元 splice_restore 用 pre/post 锚定，空 post 拒绝",
	},
	world.KindSpliceRestore: {
		Spec: "spec/Inverse.dfy T2_SpliceRestore", Proven: true,
		Why: "splice 的逆元；内容锚定，窗口有歧义就拒绝",
	},
	world.KindRm: {
		Spec: "spec/Inverse.dfy T2_Rm", Proven: true,
		Why: "删除前把字节搬进隐藏集；逆元 rm_undo 从隐藏集取回并校验 digest",
	},
	world.KindRmUndo: {
		Spec: "", Proven: false,
		Why: "rm 的逆元本身；反向是 rm，由 spec/Inverse.dfy T2_Rm 覆盖。没有单独的模型",
	},
	world.KindUnlink: {
		Spec: "spec/Inverse.dfy T2_Unlink", Proven: true,
		Why: "真删除；逆元只能重建空文件，所以只用于「前像本来不存在」的路径",
	},
	world.KindCp: {
		Spec: "spec/Inverse.dfy T2_Cp", Proven: true,
		Why: "复制；逆元删掉目标（目标原本不存在）或写回目标前像",
	},
	world.KindMv: {
		Spec: "spec/Inverse.dfy T2_Mv", Proven: true,
		Why: "改名；逆元是反向改名",
	},
	world.KindMkdir: {
		Spec: "spec/Inverse.dfy T2_Mkdir", Proven: true,
		Why: "建目录；逆元是 rmdir（只能删空的）",
	},
	world.KindRmdir: {
		Spec: "spec/Inverse.dfy T2_Rmdir", Proven: true,
		Why: "删空目录；逆元是重建目录",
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

// checkSpecReferences 要求登记表里「已证」的每一条，都能在 Dafny 文件里找到
// 对应的 lemma 名字。
//
// 加这一条是因为：注册表写「靠 T2_Splice」而 spec 里那个 lemma 被改名/删掉时，
// 光看 Go 代码永远是绿的。证明和代码之间必须有一个会红的连接点。
func checkSpecReferences(specPath string) error {
	raw, err := os.ReadFile(specPath)
	if err != nil {
		return fmt.Errorf("读 %s：%w", specPath, err)
	}
	text := string(raw)
	kinds := make([]string, 0, len(opLaws))
	for kind := range opLaws {
		kinds = append(kinds, string(kind))
	}
	sort.Strings(kinds)
	for _, kind := range kinds {
		law := opLaws[world.Kind(kind)]
		if !law.Proven {
			continue
		}
		fields := strings.Fields(law.Spec)
		if len(fields) < 2 {
			return fmt.Errorf("%s 标了已证，却没写 lemma 名：%q", kind, law.Spec)
		}
		lemma := fields[len(fields)-1]
		if !strings.Contains(text, "lemma "+lemma) && !strings.Contains(text, "lemma "+lemma+"(") {
			return fmt.Errorf("%s 说靠 %s，但 %s 里找不到 lemma %s", kind, lemma, filepath.Base(specPath), lemma)
		}
	}
	return nil
}
