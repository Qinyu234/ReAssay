// Package gate 是「代码—文档—证明」一致性的静态检查。
//
// 这里只有测试，没有生产代码：`go test ./gate` 与 tools/consistency.ps1
// 跑的是同一套断言。失败信息统一写成「文件 / 期望 / 实际 / 怎么修」，
// 让下一次修的人不用先读测试源码。
package gate

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"

	"reassay/world"
)

// skipDirs 是扫描时要整棵跳过的目录。必须在进入前跳过：.tools/.tmp
// 里是工具链与临时产物，递归进去既慢又会把第三方文档算进本仓库。
var skipDirs = map[string]bool{
	".git":         true,
	".tools":       true,
	".tmp":         true,
	".scratch":     true,
	"node_modules": true,
	// archive 是历史文档，不是当前规范：里面的旧链接与旧术语不应让 gate 红。
	"archive": true,
}

// textExts 是第 2 组「过时名字」扫描的扩展名，严格照任务约定。
var textExts = map[string]bool{
	".md":   true,
	".go":   true,
	".js":   true,
	".ps1":  true,
	".css":  true,
	".html": true,
}

// staleRangeExts 是第 4 组「旧 V 范围」的扫描范围。任务说的是「全仓文档」；
// 这里沿用第 2 组的扩展名并加上 .mjs（tools/js 下的注释同样是文档的一部分）。
// 旧范围出现在任何一处都算不一致，避免「文档改了、工具注释没改」。
var staleRangeExts = map[string]bool{
	".md":   true,
	".go":   true,
	".js":   true,
	".mjs":  true,
	".ps1":  true,
	".css":  true,
	".html": true,
}

// repoRoot 从当前测试的工作目录向上找「包含 go/go.mod 的目录」。
// go test ./gate 的 cwd 是 go/gate，所以会先经过 go/，再落到仓库根。
func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("找不到当前目录: %v", err)
	}
	for {
		if info, err := os.Stat(filepath.Join(dir, "go", "go.mod")); err == nil && !info.IsDir() {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatalf("从 %s 向上找不到包含 go/go.mod 的仓库根", dir)
		}
		dir = parent
	}
}

// relPath 把绝对路径变成稳定的仓库相对路径（用 /，Windows 上也可读）。
func relPath(t *testing.T, root, path string) string {
	t.Helper()
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return filepath.ToSlash(path)
	}
	return filepath.ToSlash(rel)
}

// gateFail 是统一的失败格式：文件 / 期望 / 实际 / 怎么修。
func gateFail(t *testing.T, file string, line int, expected, actual, fix string) {
	t.Helper()
	loc := file
	if line > 0 {
		loc = fmt.Sprintf("%s:%d", file, line)
	}
	t.Errorf("\n文件: %s\n期望: %s\n实际: %s\n怎么修: %s", loc, expected, actual, fix)
}

func readText(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("读文件失败 %s: %v", path, err)
	}
	return string(data)
}

// walkRepo 遍历仓库，但整棵跳过 skipDirs。fn 只收到普通文件。
func walkRepo(t *testing.T, root string, fn func(path string)) {
	t.Helper()
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if path != root && skipDirs[d.Name()] {
				return fs.SkipDir
			}
			return nil
		}
		fn(path)
		return nil
	})
	if err != nil {
		t.Fatalf("遍历仓库失败: %v", err)
	}
}

// eachLine 按 1 起始的行号回调，去掉 Windows 的 \r。
func eachLine(text string, fn func(lineNo int, line string)) {
	for i, line := range strings.Split(text, "\n") {
		fn(i+1, strings.TrimSuffix(line, "\r"))
	}
}

// --- 1. 分层 README 存在 ---------------------------------------------------

func Test01LayeredREADMEsExist(t *testing.T) {
	root := repoRoot(t)
	files := []string{
		"README.md",
		"core/README.md",
		"go/README.md",
		"go/cmd/README.md",
		"go/web/README.md",
		"spec/README.md",
		"tools/README.md",
	}
	for _, name := range files {
		path := filepath.Join(root, filepath.FromSlash(name))
		info, err := os.Stat(path)
		if err != nil {
			gateFail(t, name, 0, "文件存在", "不存在或不可读: "+err.Error(),
				"补写这一层的导航 README；它要说明「这一层放什么、从哪进入、下一步读什么」")
			continue
		}
		if info.IsDir() {
			gateFail(t, name, 0, "普通文件", "是目录", "把该路径改成 README 文件，或在测试里更正路径")
		}
	}
}

// --- 2. 过时名字 -----------------------------------------------------------

var staleNameRE = regexp.MustCompile(`\b(?:modeld|contextd|hostd)\b`)

func Test02NoStaleServiceNames(t *testing.T) {
	root := repoRoot(t)
	gateDir := filepath.Join(root, "go", "gate") + string(os.PathSeparator)
	walkRepo(t, root, func(path string) {
		// gate 自己的测试文件必须写出被禁词才能定义检查；扫它只会自匹配。
		// 这是唯一的自指豁免，其余文件（包括 tools/README.md）一律照扫。
		if strings.HasPrefix(path, gateDir) {
			return
		}
		if !textExts[strings.ToLower(filepath.Ext(path))] {
			return
		}
		data, err := os.ReadFile(path)
		if err != nil {
			gateFail(t, relPath(t, root, path), 0, "文件可读", err.Error(), "检查文件权限或是否在扫描范围内")
			return
		}
		eachLine(string(data), func(lineNo int, line string) {
			hit := staleNameRE.FindString(line)
			if hit == "" {
				return
			}
			gateFail(t, relPath(t, root, path), lineNo,
				"不再出现独立单词 modeld / contextd / hostd",
				fmt.Sprintf("发现 %q：%s", hit, strings.TrimSpace(line)),
				"改成现在服务名 modelserver / contextserver / hostserver；若这行是在列举被禁词，改写措辞，不要留下字面量")
		})
	})
}

// --- 3. 指令数量 -----------------------------------------------------------

func Test03InstructionVocabularyCount(t *testing.T) {
	kinds := world.Kinds()
	total, fsKinds, extKinds := len(kinds), 0, 0
	for _, kind := range kinds {
		switch {
		case strings.HasPrefix(string(kind), "fs."):
			fsKinds++
		case strings.HasPrefix(string(kind), "ext."):
			extKinds++
		}
	}
	if total != 17 {
		gateFail(t, "go/world/instruction.go", 55,
			"world.Kinds() 返回 17 种指令",
			fmt.Sprintf("实际 %d 种：%v", total, kinds),
			"新增/删除 Kind 时同步改 world.Kinds()、core/FILESYSTEM.md、core/TOOLS.md 与逆元")
	}
	if fsKinds != 15 {
		gateFail(t, "go/world/instruction.go", 55,
			"15 种 fs.* 世界指令",
			fmt.Sprintf("实际 %d 种：%v", fsKinds, kinds),
			"世界指令的增删必须同时更新词表、证明与 docs 的「15 种世界指令」")
	}
	if extKinds != 2 {
		gateFail(t, "go/world/instruction.go", 55,
			"2 种 ext.* 世界外效果",
			fmt.Sprintf("实际 %d 种：%v", extKinds, kinds),
			"ext.effect / ext.effect_undo 必须成对；增删时同步更新 core/TOOLS.md 与 FILESYSTEM")
	}

	overviewPath := filepath.Join(repoRoot(t), "core", "FILESYSTEM.md")
	overview := readText(t, overviewPath)
	for _, want := range []string{"17", "15 种世界指令", "2 种世界外效果"} {
		if !strings.Contains(overview, want) {
			gateFail(t, "core/FILESYSTEM.md", 0,
				fmt.Sprintf("同时出现 %q（与 world.Kinds() 的 17 = 15 + 2 一致）", want),
				"未找到该字符串",
				"改 core/FILESYSTEM.md 的「指令种类」行：17：15 种世界指令 + 2 种世界外效果")
		}
	}
}

// --- 4. 界面不变量 V1–V15 --------------------------------------------------

func Test04UILabelsConsistent(t *testing.T) {
	root := repoRoot(t)

	checksPath := filepath.Join(root, "go", "web", "checks.js")
	checks := readText(t, checksPath)
	re := regexp.MustCompile(`function\s+checkV(\d+)\s*\(`)
	matches := re.FindAllStringSubmatch(checks, -1)
	if len(matches) == 0 {
		gateFail(t, "go/web/checks.js", 0, "至少定义 checkV1 … checkV15",
			"一个 function checkV<数字> 都没找到",
			"确认检查器还是 `function checkV<N>()` 的形状；改名后同步本测试")
	}
	numbers := make([]int, 0, len(matches))
	maxNum := 0
	for _, m := range matches {
		n, err := strconv.Atoi(m[1])
		if err != nil {
			continue
		}
		numbers = append(numbers, n)
		if n > maxNum {
			maxNum = n
		}
	}
	sort.Ints(numbers)
	if maxNum != 15 || len(matches) != 15 {
		gateFail(t, "go/web/checks.js", 0,
			"最大编号 15，且恰好 15 个 checkV*",
			fmt.Sprintf("最大 %d，共 %d 个：%v", maxNum, len(matches), numbers),
			"V14/V15 已扩进检查器；多一个少一个都要同步 docs 与 tools/ui-check.ps1，不能只改一边")
	}

	rangeFiles := []string{
		"core/UI.md",
		"core/README.md",
		"README.md",
		"tools/ui-check.ps1",
	}
	for _, name := range rangeFiles {
		path := filepath.Join(root, filepath.FromSlash(name))
		data := readText(t, path)
		if strings.Contains(data, "V1–V15") {
			continue
		}
		if strings.Contains(data, "V1-V15") {
			t.Logf("建议统一：%s 用了 ASCII 连字符 `V1-V15`，最好改成 en dash `V1–V15`（本 gate 两种都接受）", name)
			continue
		}
		gateFail(t, name, 0,
			"出现 V1–V15（en dash；ASCII 连字符 V1-V15 也接受）",
			"未找到 V1–V15 或 V1-V15",
			"把界面不变量范围更新成 V1–V15；若这一层不列范围，明确引用 core/UI.md")
	}

	oldRangeRE := regexp.MustCompile(`V1[–-]V13`)
	gateDir := filepath.Join(root, "go", "gate") + string(os.PathSeparator)
	walkRepo(t, root, func(path string) {
		// 同第 2 组：gate 源码要写出旧范围才能扫它，跳过自匹配。
		if strings.HasPrefix(path, gateDir) {
			return
		}
		if !staleRangeExts[strings.ToLower(filepath.Ext(path))] {
			return
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return
		}
		eachLine(string(data), func(lineNo int, line string) {
			if loc := oldRangeRE.FindString(line); loc != "" {
				gateFail(t, relPath(t, root, path), lineNo,
					"不再出现旧范围 V1–V13 / V1-V13",
					fmt.Sprintf("发现 %q：%s", loc, strings.TrimSpace(line)),
					"改成 V1–V15；注释、工具说明、测试注释都算文档，不能只改 Markdown")
			}
		})
	})
}

// --- 5. 依赖方向（go/parser，不跑 go list） --------------------------------

type depRule struct {
	pkg            string
	denyReassay    bool            // 任何 reassay/* 都不许
	allowedReassay map[string]bool // 非 nil：reassay/* 只许这些
	forbidden      map[string]bool // 精确禁止的 import
	desc           string
}

func Test05DependencyDirections(t *testing.T) {
	root := repoRoot(t)
	rules := []depRule{
		{
			pkg: "host",
			// fsman 是历史包名，filesystem 是当前包名；两个都挡住，
			// 避免改名后旧断言变成空转。
			forbidden: map[string]bool{
				"reassay/fsman":      true,
				"reassay/filesystem": true,
				"reassay/bash":       true,
			},
			desc: "host 不得 import reassay/fsman（历史名）/reassay/filesystem（现名）、reassay/bash（只走 kernel；允许 kernel/store/web/world）",
		},
		{
			pkg:         "world",
			denyReassay: true,
			desc:        "world 不得 import 任何 reassay/*（它是依赖图的最底层之一）",
		},
		{
			pkg:            "kernel",
			allowedReassay: map[string]bool{"reassay/world": true, "reassay/hlc": true},
			desc:           "kernel 的 reassay/* import 只允许 world、hlc",
		},
		{
			pkg:         "llm",
			denyReassay: true,
			desc:        "llm 不得 import 任何 reassay/*（厂商客户端不认识本工程）",
		},
		{
			pkg: "modelserver",
			// 同上：fsman 与 filesystem 都禁止，改名不影响这条边界。
			forbidden: map[string]bool{
				"reassay/world":      true,
				"reassay/store":      true,
				"reassay/fsman":      true,
				"reassay/filesystem": true,
				"reassay/bash":       true,
			},
			desc: "modelserver 不得 import world/store/fsman（历史名）/filesystem（现名）/bash（不碰世界、不执行命令）",
		},
		{
			pkg:         "store",
			denyReassay: true,
			desc:        "store 不得 import 任何 reassay/*（持久化不反向依赖上层）",
		},
	}

	for _, rule := range rules {
		dir := filepath.Join(root, "go", rule.pkg)
		imports := collectImports(t, dir)
		var reassayImports, bad []string
		for _, imp := range imports {
			if imp == "reassay" || strings.HasPrefix(imp, "reassay/") {
				reassayImports = append(reassayImports, imp)
			}
			switch {
			case rule.forbidden[imp]:
				bad = append(bad, imp)
			case rule.denyReassay && (imp == "reassay" || strings.HasPrefix(imp, "reassay/")):
				bad = append(bad, imp)
			case rule.allowedReassay != nil &&
				(imp == "reassay" || strings.HasPrefix(imp, "reassay/")):
				if !rule.allowedReassay[imp] {
					bad = append(bad, imp)
				}
			}
		}
		if len(bad) > 0 {
			sort.Strings(bad)
			gateFail(t, "go/"+rule.pkg, 0, rule.desc,
				fmt.Sprintf("违规 import：%v；该包全部 import：%v；其中 reassay/*：%v",
					bad, imports, reassayImports),
				"把跨层依赖移到 cmd/ 组装，或改成允许的方向；不要在库包里反向 import 上层")
		} else {
			t.Logf("%s: import 方向 OK（reassay/*: %v）", rule.pkg, reassayImports)
		}
	}
}

// collectImports 用 go/parser 只读 import，不执行 go list。
// 只扫非 _test.go：外部测试包（如 world_test）import 自己的包是正常写法，
// 把它算进依赖方向会制造假阳性。生产文件的 import 才是分层约束的对象。
func collectImports(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("读目录失败 %s: %v", dir, err)
	}
	set := map[string]bool{}
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		path := filepath.Join(dir, name)
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatalf("解析 import 失败 %s: %v", path, err)
		}
		for _, spec := range file.Imports {
			imp, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				t.Fatalf("import 路径不是合法字符串 %s: %v", path, err)
			}
			set[imp] = true
		}
	}
	imports := make([]string, 0, len(set))
	for imp := range set {
		imports = append(imports, imp)
	}
	sort.Strings(imports)
	return imports
}

// --- 6. 路由与 HOST-API 接口表 ---------------------------------------------

func Test06HostRoutesDocumented(t *testing.T) {
	root := repoRoot(t)
	hostPath := filepath.Join(root, "go", "host", "host.go")
	routes := hostRoutes(t, hostPath)
	if len(routes) == 0 {
		gateFail(t, "go/host/host.go", 0, "至少注册一个 /api/* 路由",
			"没解析到 mux.Handle / mux.HandleFunc 的 /api/* 字面量",
			"确认 buildRoutes 仍用 mux.Handle(\"/api/...\") 或 mux.HandleFunc(\"/api/...\") 注册")
	}
	doc := readText(t, filepath.Join(root, "core", "API.md"))
	for _, route := range routes {
		if route == "/api/" {
			// 这是「未知 /api/* 返回 404」的兜底，不是接口。
			continue
		}
		if !documentedInTable(doc, route) {
			gateFail(t, "core/API.md", 0,
				fmt.Sprintf("接口表里出现已注册路径 %s", route),
				"接口表中没有任何以 | 开头的表格行包含该路径",
				"在 core/API.md §1 接口表补一行（方法 + 路径 + 返回），或从 go/host/host.go 删除该注册")
		}
	}
	t.Logf("已注册 /api 路径：%v", routes)
}

// hostRoutes 解析 host.go 里 mux.Handle / mux.HandleFunc 的字符串字面量。
func hostRoutes(t *testing.T, path string) []string {
	t.Helper()
	file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
	if err != nil {
		t.Fatalf("解析 %s 失败: %v", path, err)
	}
	set := map[string]bool{}
	ast.Inspect(file, func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if !ok {
			return true
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok {
			return true
		}
		ident, ok := sel.X.(*ast.Ident)
		if !ok || ident.Name != "mux" {
			return true
		}
		if sel.Sel.Name != "Handle" && sel.Sel.Name != "HandleFunc" {
			return true
		}
		if len(call.Args) == 0 {
			return true
		}
		lit, ok := call.Args[0].(*ast.BasicLit)
		if !ok || lit.Kind != token.STRING {
			return true
		}
		route, err := strconv.Unquote(lit.Value)
		if err != nil {
			return true
		}
		if strings.HasPrefix(route, "/api/") {
			set[route] = true
		}
		return true
	})
	routes := make([]string, 0, len(set))
	for route := range set {
		routes = append(routes, route)
	}
	sort.Strings(routes)
	return routes
}

// documentedInTable 要求路径出现在 Markdown 表格行里，而不是只在正文提过。
// 匹配到路径后还要看下一个字符：`/api/file` 不能被 `/api/files` 顶替，
// `/api/chain` 也不能被 `/api/chain/{seq}` 顶替。`?`、反引号、空格、`|`
// 都算路径结束。
func documentedInTable(doc, route string) bool {
	found := false
	isContinuation := func(b byte) bool {
		return b == '/' || b == '_' || b == '-' || b == '.' || b == '{' || b == '}' ||
			(b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9')
	}
	eachLine(doc, func(_ int, line string) {
		if found || !strings.HasPrefix(strings.TrimSpace(line), "|") {
			return
		}
		for start := 0; ; {
			i := strings.Index(line[start:], route)
			if i < 0 {
				return
			}
			end := start + i + len(route)
			if end >= len(line) || !isContinuation(line[end]) {
				found = true
				return
			}
			start = end
		}
	})
	return found
}

// --- 7. 命令存在 -----------------------------------------------------------

var goRunCmdRE = regexp.MustCompile(`go run \./cmd/([A-Za-z0-9_-]+)`)

func Test07CommandsExistAndDocumented(t *testing.T) {
	root := repoRoot(t)

	for _, name := range []string{"README.md", "go/README.md"} {
		path := filepath.Join(root, filepath.FromSlash(name))
		data := readText(t, path)
		eachLine(data, func(lineNo int, line string) {
			for _, m := range goRunCmdRE.FindAllStringSubmatch(line, -1) {
				cmd := m[1]
				dir := filepath.Join(root, "go", "cmd", cmd)
				if info, err := os.Stat(dir); err != nil || !info.IsDir() {
					gateFail(t, name, lineNo,
						fmt.Sprintf("go run ./cmd/%s 指向存在的目录 go/cmd/%s", cmd, cmd),
						"go/cmd/"+cmd+" 不存在",
						"改文档里的命令名，或在 go/cmd/"+cmd+" 补一个 main；不要让读者照抄后 404")
				}
			}
		})
	}

	cmdDir := filepath.Join(root, "go", "cmd")
	entries, err := os.ReadDir(cmdDir)
	if err != nil {
		t.Fatalf("读 go/cmd 失败: %v", err)
	}
	dirs := map[string]bool{}
	for _, entry := range entries {
		if entry.IsDir() {
			dirs[entry.Name()] = true
			continue
		}
		if entry.Name() != "README.md" {
			gateFail(t, "go/cmd", 0,
				"go/cmd 下只允许 README.md 与入口目录",
				"发现多余文件 "+entry.Name(),
				"把可执行产物/临时文件移出 go/cmd（或用 .gitignore 挡住），入口只留目录")
		}
	}

	table := cmdTableNames(t, filepath.Join(cmdDir, "README.md"))
	for name := range dirs {
		if !table[name] {
			gateFail(t, "go/cmd/README.md", 0,
				fmt.Sprintf("入口表包含现存目录 %q", name),
				"表里没有这一行",
				"在「入口一览」表补一行：入口、给谁用、关键参数、打开什么、备注；入口表是导航，漏一个就少一条路")
		}
	}
	for name := range table {
		if !dirs[name] {
			gateFail(t, "go/cmd/README.md", 0,
				fmt.Sprintf("入口表里的 %q 对应真实目录 go/cmd/%s", name, name),
				"该目录不存在（表外条目）",
				"删掉表中这一行，或补上 go/cmd/"+name+"；表与磁盘必须双向一致")
		}
	}
}

// cmdTableNames 解析 go/cmd/README.md「入口一览」表的第一列。
func cmdTableNames(t *testing.T, path string) map[string]bool {
	t.Helper()
	data := readText(t, path)
	names := map[string]bool{}
	inSection := false
	eachLine(data, func(_ int, line string) {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "## ") {
			if inSection {
				inSection = false
				return
			}
			if strings.Contains(trimmed, "入口一览") {
				inSection = true
			}
			return
		}
		if !inSection || !strings.HasPrefix(trimmed, "|") {
			return
		}
		cells := strings.Split(trimmed, "|")
		if len(cells) < 2 {
			return
		}
		cell := strings.TrimSpace(cells[1])
		if cell == "" || cell == "入口" || strings.HasPrefix(cell, "---") {
			return
		}
		name := strings.Trim(cell, "`")
		if name != "" {
			names[name] = true
		}
	})
	if len(names) == 0 {
		gateFail(t, "go/cmd/README.md", 0, "「入口一览」表至少有一行",
			"没解析到任何入口名",
			"检查表头是否仍叫「## 入口一览」，第一列是否用反引号包住入口名")
	}
	return names
}

// --- 8. 相对 Markdown 链接 -------------------------------------------------

var markdownLinkRE = regexp.MustCompile(`\]\(([^)]+)\)`)

func Test08MarkdownLinksResolve(t *testing.T) {
	root := repoRoot(t)
	walkRepo(t, root, func(path string) {
		if strings.ToLower(filepath.Ext(path)) != ".md" {
			return
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return
		}
		eachLine(string(data), func(lineNo int, line string) {
			for _, m := range markdownLinkRE.FindAllStringSubmatch(line, -1) {
				raw := strings.TrimSpace(m[1])
				if raw == "" {
					continue
				}
				if strings.HasPrefix(raw, "<") && strings.HasSuffix(raw, ">") {
					raw = strings.TrimSpace(raw[1 : len(raw)-1])
				}
				// 去掉可选的链接标题：](path "title")
				if i := strings.IndexAny(raw, " \t"); i >= 0 {
					raw = raw[:i]
				}
				switch {
				case strings.HasPrefix(raw, "http://"),
					strings.HasPrefix(raw, "https://"),
					strings.HasPrefix(raw, "mailto:"),
					strings.HasPrefix(raw, "#"):
					continue
				}
				target := raw
				if i := strings.IndexByte(target, '#'); i >= 0 {
					target = target[:i]
				}
				if i := strings.IndexByte(target, '?'); i >= 0 {
					target = target[:i]
				}
				if target == "" {
					continue
				}
				target = strings.ReplaceAll(target, "%20", " ")
				if strings.HasPrefix(target, "/") {
					// 站内绝对路径不是本仓库相对链接，不在这里判。
					continue
				}
				dest := filepath.Join(filepath.Dir(path), filepath.FromSlash(target))
				if _, err := os.Stat(dest); err != nil {
					gateFail(t, relPath(t, root, path), lineNo,
						fmt.Sprintf("相对链接目标存在：%s", target),
						"目标不存在: "+err.Error(),
						"改链接到真实文件/目录，或把失效文件补回来；允许 ../，但不要让读者点进 404")
				}
			}
		})
	})
}

// --- 9. fuzz 目标 ----------------------------------------------------------

var fuzzFuncRE = regexp.MustCompile(`(?m)^func\s+(Fuzz[A-Za-z0-9_]*)\s*\(`)

func Test09FuzzTargetsAndDocs(t *testing.T) {
	root := repoRoot(t)
	targets := make([]string, 0)
	walkRepo(t, root, func(path string) {
		if !strings.HasSuffix(path, "_test.go") {
			return
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return
		}
		eachLine(string(data), func(lineNo int, line string) {
			if m := fuzzFuncRE.FindStringSubmatch(line); m != nil {
				targets = append(targets, fmt.Sprintf("%s (%s:%d)", m[1], relPath(t, root, path), lineNo))
			}
		})
	})
	for _, target := range targets {
		t.Logf("fuzz 目标: %s", target)
	}
	if len(targets) < 3 {
		gateFail(t, "go/**/*_test.go", 0,
			"全仓至少 3 个 func Fuzz",
			fmt.Sprintf("只找到 %d 个：%v", len(targets), targets),
			"给解析器/路径/指令/链记录补 fuzz 目标；语料放 testdata/fuzz，回归要能重放")
	}

	toolsReadme := filepath.Join(root, "tools", "README.md")
	data := readText(t, toolsReadme)
	if !strings.Contains(data, "fuzz.ps1") {
		gateFail(t, "tools/README.md", 0,
			"提到 tools/fuzz.ps1（即使用户要跑 fuzz，也知道入口在哪）",
			"未找到 fuzz.ps1",
			"在工具表与「跑」小节补 tools/fuzz.ps1；脚本不存在时先让文档一致，再补脚本")
	}
}

// --- 10. 文档计数一致 ------------------------------------------------------

var (
	overviewUnitsRE = regexp.MustCompile(`(\d+)\s*个验证单元`)
	specUnitsRE     = regexp.MustCompile(`总计\s*(\d+)\s*个验证单元`)
)

func Test10VerificationUnitCountMatches(t *testing.T) {
	root := repoRoot(t)

	overviewPath := filepath.Join(root, "core", "FILESYSTEM.md")
	overview := readText(t, overviewPath)
	overviewNum, overviewLine := 0, 0
	eachLine(overview, func(lineNo int, line string) {
		if overviewNum != 0 {
			return
		}
		if m := overviewUnitsRE.FindStringSubmatch(line); m != nil {
			overviewNum, _ = strconv.Atoi(m[1])
			overviewLine = lineNo
		}
	})
	if overviewNum == 0 {
		gateFail(t, "core/FILESYSTEM.md", 0,
			"证据行含「N 个验证单元」",
			"没找到形如「99 个验证单元」的数字",
			"在形式化证明那一行写清验证单元数，例如「Dafny 6 个 .dfy，99 个验证单元」")
	}

	specPath := filepath.Join(root, "spec", "README.md")
	spec := readText(t, specPath)
	specNum, specLine := 0, 0
	eachLine(spec, func(lineNo int, line string) {
		if specNum != 0 {
			return
		}
		if m := specUnitsRE.FindStringSubmatch(line); m != nil {
			specNum, _ = strconv.Atoi(m[1])
			specLine = lineNo
		}
	})
	if specNum == 0 {
		gateFail(t, "spec/README.md", 0,
			"含「总计 N 个验证单元」",
			"没找到该句式",
			"在 spec/README.md 的总计段写「总计 N 个验证单元」")
	}

	if overviewNum != 0 && specNum != 0 && overviewNum != specNum {
		gateFail(t, fmt.Sprintf("core/FILESYSTEM.md:%d ↔ spec/README.md:%d", overviewLine, specLine), 0,
			fmt.Sprintf("两处验证单元数一致（core/FILESYSTEM.md = %d）", overviewNum),
			fmt.Sprintf("core/FILESYSTEM.md = %d，spec/README.md = %d", overviewNum, specNum),
			"先跑 spec/verify.ps1 确认实际通过数，再统一两处文档；不要只改一处把数字凑上")
	}
}
