package world

import (
	"strings"
	"testing"
)

// 默认值就是「两万也放得下，二十万是护栏」。
func TestMaxFilesDefault(t *testing.T) {
	t.Setenv("REASSAY_MAX_FILES", "")
	got, err := MaxFiles()
	if err != nil {
		t.Fatal(err)
	}
	if got != 200000 {
		t.Fatalf("默认上限 = %d, want 200000", got)
	}
}

// 环境变量的正整数原样生效。
func TestMaxFilesFromEnv(t *testing.T) {
	t.Setenv("REASSAY_MAX_FILES", "7")
	got, err := MaxFiles()
	if err != nil {
		t.Fatal(err)
	}
	if got != 7 {
		t.Fatalf("上限 = %d, want 7", got)
	}
}

// 零、负数、乱写都要报错，而且错误里必须点名环境变量。
func TestMaxFilesRejectsBadValues(t *testing.T) {
	for _, value := range []string{"0", "-1", "abc", "1.5"} {
		t.Run(value, func(t *testing.T) {
			t.Setenv("REASSAY_MAX_FILES", value)
			got, err := MaxFiles()
			if err == nil {
				t.Fatalf("REASSAY_MAX_FILES=%q 被接受了，上限 = %d", value, got)
			}
			if !strings.Contains(err.Error(), "REASSAY_MAX_FILES") {
				t.Fatalf("错误没点名环境变量：%v", err)
			}
			if !strings.Contains(err.Error(), "正整数") {
				t.Fatalf("错误没说有效值长什么样：%v", err)
			}
		})
	}
}
