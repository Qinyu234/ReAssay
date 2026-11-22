// Package web 是打进 hostserver 的只读界面：骨架 + edit 视图，brief / assay 是桩。
//
// 它不 import 任何 reassay 包：这里只有静态字节，数据一律走 Host API。
package web

import "embed"

// FS 是界面的全部文件。host 在 Config.StaticDir 为空时用它服务 /。
//
//go:embed index.html style.css *.js views
var FS embed.FS
