package world

// 世界规模的上限：不是性能目标，而是「一次快照读不完时拒绝记账」的护栏。
// 上限可配，因为真实工程本来就能有几十万个文件；硬编码只会把大工程逼回
// 「不记账」的旧路。

import (
	"fmt"
	"os"
	"strconv"
)

// defaultMaxFiles 是一个快照默认能容纳的文件数。
const defaultMaxFiles = 200000

// MaxFiles 返回一次快照的文件数上限，来自环境变量 REASSAY_MAX_FILES。
//
// 每次调用都读环境变量：测试和嵌入方可以在进程内调整，不需要额外的配置
// 接缝。值必须能被 strconv.Atoi 解析且大于零；零、负数、乱写都报错，不
// 静默退回默认值——配置写错时拒绝运行，比猜一个上限安全。
func MaxFiles() (int, error) {
	text := os.Getenv("REASSAY_MAX_FILES")
	if text == "" {
		return defaultMaxFiles, nil
	}
	files, err := strconv.Atoi(text)
	if err != nil || files <= 0 {
		return 0, fmt.Errorf("环境变量 REASSAY_MAX_FILES=%q 无效：需要正整数（例如 200000）", text)
	}
	return files, nil
}
