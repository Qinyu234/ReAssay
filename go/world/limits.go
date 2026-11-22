package world

import (
	"fmt"
	"os"
	"strconv"
)

const defaultMaxFiles = 200000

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
