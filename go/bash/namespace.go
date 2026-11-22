package bash

// 命名空间：agent 看到的虚拟根（core/NAMESPACE.md）。
//
// 磁盘上只有一条路径是真的：/<Owner>/<Project> 及其子树。虚拟根与账户层
// 是**合成**的——它们存在、能 cd、能 ls，但没有字节。其余一切（/etc、
// 兄弟项目、宿主盘符）按「不存在」处理：拒绝会泄露「那里有东西」(N1)。
//
// 链、快照、错误消息里仍然记世界相对路径（N4）。虚拟前缀对撤销没有信息
// 量，而宿主路径是硬泄漏。只有 pwd 与目录列表使用虚拟坐标（N5）。
//
// 这里只做三件事：词法规范化、虚拟路径 → (层级, 世界相对路径)、反向映射。
// 是否真的存在由调用方问世界；命名空间从不读盘。

import (
	"errors"
	"fmt"
	"strings"

	"reassay/world"
)

// ErrNotExist 是虚拟空间里的 ENOENT。
//
// 故意不叫「拒绝访问」：拒绝会告诉 agent 边界存在。根层与账户层合成出来，
// 挂载点之外根本没有对象。
var ErrNotExist = errors.New("No such file or directory")

// Layer 是虚拟路径落在哪一层。
type Layer int

const (
	// LayerRoot 是虚拟根 `/`。
	LayerRoot Layer = iota
	// LayerAccount 是账户层 `/<Owner>`。
	LayerAccount
	// LayerTree 是挂载点及以下，有真实字节。
	LayerTree
)

// Mount 是一次会话的挂载点：注册名 + 项目名。
//
// 两个名字都必须过世界的命名规则。零值或任一段非法**不是**「未挂载」：
// 没有「不挂载」这种模式。唯一的去处是拒绝启动（filesystem.New 负责），因为
// 退回宿主坐标系就等于把根以上的路径全部泄漏给 agent。
type Mount struct {
	Owner   string
	Project string
}

// Valid 报告挂载点能不能在虚拟空间里表达。
//
// 两个名字都要过世界命名规则：命名空间不能成为绕过 I3（Path 单射）的后门。
func (m Mount) Valid() bool {
	return world.ValidSegment(m.Owner) && world.ValidSegment(m.Project)
}

// Path 是挂载点的虚拟绝对路径。
func (m Mount) Path() string {
	return "/" + m.Owner + "/" + m.Project
}

// Start 是每次脚本执行的初始视角：挂载点。
func (m Mount) Start() string {
	return m.Path()
}

// Resolve 把参数拼到 cwd 上，折叠 `.` 与 `..`，返回虚拟绝对路径。
//
// 它只做词法运算，不判断存在性：`/etc` 也会得到 `/etc`，再由 Locate 判它
// 不在世界里。`..` 在虚拟根处夹住，与真 bash 在 `/` 上一致（N2）——不报
// 越界错误，那等于换一种说法承认边界。
//
// 参数为空时原样返回 cwd：`ls`/`find` 省略路径看的是当前目录，这个默认值
// 由调用方决定（`cd` 无参数则显式回 `/`）。
func (m Mount) Resolve(cwd, arg string) string {
	if arg == "" {
		if cwd == "" {
			return "/"
		}
		return cwd
	}
	path := arg
	if !strings.HasPrefix(path, "/") {
		base := cwd
		if base == "" {
			base = "/"
		}
		path = base + "/" + path
	}

	parts := make([]string, 0, strings.Count(path, "/")+1)
	for _, part := range strings.Split(path, "/") {
		switch part {
		case "", ".":
			// 连续斜杠与当前目录不产生新层。
		case "..":
			if len(parts) > 0 {
				parts = parts[:len(parts)-1]
			}
		default:
			parts = append(parts, part)
		}
	}
	return "/" + strings.Join(parts, "/")
}

// Locate 把虚拟绝对路径映射成 (层级, 世界相对路径)。
//
// 挂载点本身的世界相对路径是空串——exec 与 world 都拿空串表示世界根。
// 第三个返回值 false 表示这条路径不在世界里；调用方一律报 ENOENT。
//
// 调用方必须先确认 Mount 有效（filesystem.New 拒绝无效挂载）。这里不再检查：
// 没有「无效挂载 = 未挂载」这种退路，也就没有需要兼容的分支。
func (m Mount) Locate(virtual string) (Layer, string, bool) {
	if !strings.HasPrefix(virtual, "/") {
		return LayerRoot, "", false
	}
	if virtual == "/" {
		return LayerRoot, "", true
	}

	parts := strings.Split(strings.TrimPrefix(virtual, "/"), "/")
	for _, part := range parts {
		// Locate 收到的是 Resolve 的输出，正常不会出现这些；防御性拒绝，
		// 免得手工构造的路径绕过层级判断。
		if part == "" || part == "." || part == ".." {
			return LayerRoot, "", false
		}
	}
	if len(parts) == 1 {
		if parts[0] == m.Owner {
			return LayerAccount, "", true
		}
		return LayerRoot, "", false
	}
	if parts[0] != m.Owner || parts[1] != m.Project {
		// 同一注册名下的兄弟项目也走这里：名字对不上就是不存在，
		// 哪怕它在磁盘上真实存在（N1）。
		return LayerRoot, "", false
	}
	// 挂载点之下仍然要过世界命名规则：`C:\`、`.git`、带控制字符的名字
	// 都不在坐标系里，按「不存在」处理而不是让世界报 invalid path（N1）。
	for _, part := range parts[2:] {
		if !world.ValidSegment(part) {
			return LayerRoot, "", false
		}
	}
	return LayerTree, strings.Join(parts[2:], "/"), true
}

// Virtual 是反向映射：世界相对路径 → 虚拟绝对路径（pwd、目录列表用）。
func (m Mount) Virtual(relative string) string {
	base := m.Path()
	if relative == "" {
		return base
	}
	return base + "/" + relative
}

// Relative 把一个命令参数落到世界相对路径上。
//
// 落在根层、账户层或挂载点之外都是 ENOENT：对 agent 来说那里没有对象，
// 而不是「有对象但你不能碰」（N1）。shown 是用户原样写的路径，报错要
// 指得回去。
func (m Mount) Relative(cwd, arg, shown string) (string, error) {
	layer, relative, ok := m.Locate(m.Resolve(cwd, arg))
	if !ok || layer != LayerTree {
		if shown == "" {
			shown = arg
		}
		return "", noSuch(shown)
	}
	return relative, nil
}

// Glob 把 grep 的路径模式落到世界相对路径上。
//
// 模式可以带 `*`/`?`/`**`；它们只是段名，Resolve 不会展开，只负责把相对
// 模式挂到当前 cwd 下面。挂在挂载点之外就是不存在。
func (m Mount) Glob(cwd, pattern string) (string, error) {
	layer, relative, ok := m.Locate(m.Resolve(cwd, pattern))
	if !ok || layer != LayerTree {
		return "", noSuch(pattern)
	}
	return relative, nil
}

// noSuch 是 ENOENT 的统一文案。
func noSuch(shown string) error {
	if shown == "" {
		shown = "/"
	}
	return fmt.Errorf("%s: %w", shown, ErrNotExist)
}

// missingDirError 保留 bash 的 cd 措辞，同时让 errors.Is(err, ErrNotExist)
// 成立：对 agent 来说这是「不存在」，不是「拒绝」。
type missingDirError struct {
	path string
}

func (e missingDirError) Error() string {
	return "cd: " + e.path + ": no such directory"
}

func (e missingDirError) Unwrap() error {
	return ErrNotExist
}

func cdNoSuch(path string) error {
	return missingDirError{path: path}
}
