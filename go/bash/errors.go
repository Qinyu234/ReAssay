package bash

// 宿主路径的出口只有一处：错误文本。
//
// world 建立在真实磁盘上，它的错误来自 os，天然带 `C:\...\世界根\...`。
// 按 N1/N4，agent 的可见面里不该出现宿主根：错误消息记世界相对路径，
// 所以在 bash 边界统一把根剥掉。errors.Is/As 仍然透传，调用方判断 ENOENT
// 不受影响。

import (
	"strings"

	"reassay/world"
)

// HideHostRoot 把错误文本里的世界根剥掉，留下世界相对路径。
//
// 只改显示，不改错误链：包装后的 err 仍然 Unwrap 到原错误。root 为空或
// 错误文本里没有宿主路径时原样返回，不做无谓的包装。
func HideHostRoot(err error, root string) error {
	if err == nil || root == "" || !strings.Contains(err.Error(), root) {
		return err
	}
	return hiddenPathError{err: err, root: root}
}

type hiddenPathError struct {
	err  error
	root string
}

func (e hiddenPathError) Error() string {
	text := e.err.Error()
	// 连根带它后面的分隔符一起去掉；剩下的就是世界相对路径。
	text = strings.ReplaceAll(text, e.root+`\`, "")
	text = strings.ReplaceAll(text, e.root+"/", "")
	text = strings.ReplaceAll(text, e.root, "")
	// 世界相对路径统一用 `/`：文本里的 `\` 只可能来自刚被剥掉的宿主路径。
	return strings.ReplaceAll(text, `\`, "/")
}

func (e hiddenPathError) Unwrap() error { return e.err }

// HideHostRootWorld 是给调用方少写一点：直接从世界里取根。
func HideHostRootWorld(w *world.World, err error) error {
	if w == nil {
		return err
	}
	return HideHostRoot(err, w.Root())
}
