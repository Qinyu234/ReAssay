package bash

// 读记录的路径推断：一条读原子实际点到了哪些世界路径。
//
// 这是**近似**观察，不是执行轨迹。解析层只留下写死的参数，展开与读取发生
// 在执行里：管道下游（sort/uniq/cut）不产生新路径，外部程序读了什么完全
// 看不见。宁可少记，也不要把写记成读——读记录只给上下文服务，不是可逆性
// 的一部分，漏一条不会让撤销出错。

import (
	"sort"
	"strings"

	"reassay/world"
)

// ReadPaths 返回一条读原子实际点到的世界路径（世界相对、`/` 分隔、去重、已排序）。
//
// 只记**现存**的路径：参数里的旗标、重定向目标、cd 的落点都不算路径；不存在
// 的参数、挂载点之外的路径、被隐藏集收走的路径都不要。目录读回目录本身，
// 由调用方标 Dir；grep 的 glob 只记匹配到的现有文件（通配符不记模式本身）。
//
// 已知的漏记：
//   - 重定向左侧的读（`cat a > b`）整条原子是写，不在这里出现；
//   - `grep` 不带路径会扫全世界，没有可枚举的单一目标，记零条；
//   - 外部程序（python/go/…）读了什么不可见；
//   - cd 只改视角、不读字节，不记。
//
// 已知的多记：`head`/`wc` 只看窗口，仍记整文件（读方要的是「看到了哪一版」，
// 不是哪一段）。参数按解析后的 step 取，旗标已在解析层丢掉。
func ReadPaths(w *world.World, atom Atom, cwd string) []string {
	if w == nil || atom.Step == nil {
		return nil
	}
	// 挂载点只能从视角反推：视角永远是 /<owner>/<project>[/...]，没有把
	// Mount 传进来的位置。落在根/账户层时没有世界路径。
	mount, ok := mountAt(cwd)
	if !ok {
		return nil
	}
	collector := &readPaths{world: w, mount: mount, cwd: cwd, seen: make(map[string]bool)}
	collector.step(atom.Step)
	if len(collector.seen) == 0 {
		return nil
	}
	out := make([]string, 0, len(collector.seen))
	for path := range collector.seen {
		out = append(out, path)
	}
	sort.Strings(out)
	return out
}

// mountAt 从虚拟视角的前两段拼出挂载点。
func mountAt(cwd string) (Mount, bool) {
	if !strings.HasPrefix(cwd, "/") {
		return Mount{}, false
	}
	parts := strings.Split(strings.TrimPrefix(cwd, "/"), "/")
	if len(parts) < 2 || parts[0] == "" || parts[1] == "" {
		return Mount{}, false
	}
	mount := Mount{Owner: parts[0], Project: parts[1]}
	return mount, mount.Valid()
}

type readPaths struct {
	world *world.World
	mount Mount
	cwd   string
	seen  map[string]bool
}

// step 按解析结果认读的路径。写动词与 echo 在这里保持沉默：调用方只对
// 非写原子调用，这里的分支只是防御，不是记账依据。
func (r *readPaths) step(s *step) {
	switch s.kind {
	case stepCat:
		for _, path := range s.paths {
			r.file(path)
		}
	case stepLs, stepFind:
		r.dir(s.path)
	case stepGrep:
		r.glob(s.glob)
	case stepHead, stepWc:
		r.file(s.path)
	case stepDiff:
		r.file(s.src)
		r.file(s.dst)
	case stepPwd:
		r.dir("")
	case stepPipe:
		if s.inner != nil {
			r.step(s.inner)
		}
	}
}

func (r *readPaths) file(arg string) {
	relative, err := r.mount.Relative(r.cwd, arg, arg)
	if err != nil {
		return
	}
	exists, err := r.world.ExistsFile(relative)
	if err != nil || !exists {
		return
	}
	r.seen[relative] = true
}

func (r *readPaths) dir(arg string) {
	relative, err := r.mount.Relative(r.cwd, arg, arg)
	if err != nil {
		return
	}
	isDir, err := r.world.IsDir(relative)
	if err != nil || !isDir {
		return
	}
	r.seen[relative] = true
}

// glob 把 grep 的路径模式落成实际匹配到的现有文件。
func (r *readPaths) glob(pattern string) {
	if pattern == "" {
		return
	}
	relative, err := r.mount.Glob(r.cwd, pattern)
	if err != nil {
		return
	}
	files, err := r.world.List()
	if err != nil {
		return
	}
	for _, path := range files {
		if globMatch(relative, path) {
			r.seen[path] = true
		}
	}
}
