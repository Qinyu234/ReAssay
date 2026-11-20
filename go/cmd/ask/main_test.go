package main

import "testing"

func TestParseMessagesWithRoles(t *testing.T) {
	sys, msgs := parseMessages(`system: 你是助手
user: 第一问
assistant: 第一答
user: 第二问
续一行`)
	if sys != "你是助手" {
		t.Fatalf("system = %q", sys)
	}
	if len(msgs) != 3 {
		t.Fatalf("应当有 3 条消息，得到 %d", len(msgs))
	}
	if msgs[2].Role != "user" || msgs[2].Text != "第二问\n续一行" {
		t.Fatalf("续行没接上：%+v", msgs[2])
	}
}

// 没有角色前缀时，整份文件就是一条 user 消息。
func TestParseMessagesPlainText(t *testing.T) {
	sys, msgs := parseMessages("帮我看看这段代码\n有没有问题")
	if sys != "" {
		t.Fatalf("不该有 system，得到 %q", sys)
	}
	if len(msgs) != 1 || msgs[0].Text != "帮我看看这段代码\n有没有问题" {
		t.Fatalf("整份文件应当是一条消息：%+v", msgs)
	}
}

// 空段落不产生消息。
func TestParseMessagesSkipsBlank(t *testing.T) {
	_, msgs := parseMessages("user:\n\nuser: 有内容\n")
	if len(msgs) != 1 || msgs[0].Text != "有内容" {
		t.Fatalf("空段落应当被丢掉：%+v", msgs)
	}
}
