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
		return 0, fmt.Errorf("environment variable REASSAY_MAX_FILES=%q is invalid: a positive integer is required (for example 200000)", text)
	}
	return files, nil
}
