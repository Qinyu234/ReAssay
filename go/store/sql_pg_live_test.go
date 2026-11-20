package store

// 在真的 PostgreSQL 上跑同一组断言。默认跳过，设了才知道该连哪：
//
//	REASSAY_TEST_PG='postgres://user:pass@127.0.0.1:55432/reassay_test?sslmode=disable'
//	go test ./store/ -count=1
//
// 这个角色**不需要**超级用户：只要对那个数据库有 CREATE 权限就够，
// 因为每个用例都在自己新建的 schema 里建表。

import (
	"database/sql"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
)

// postgresTestURL 给一个用例开独立 schema，返回带 search_path 的连接串。
// 同一个 URL 可以开多个连接池——并发用例要的就是这个。
func postgresTestURL(t *testing.T, base string) string {
	t.Helper()

	schema := "t" + strconv.FormatInt(time.Now().UnixNano(), 36)
	admin, err := sql.Open(postgresDriver, base)
	if err != nil {
		t.Fatalf("连不上 PostgreSQL：%v", err)
	}
	if _, err := admin.Exec("create schema " + schema); err != nil {
		admin.Close()
		t.Fatalf("建 schema %s：%v（这个角色要对数据库有 CREATE 权限）", schema, err)
	}
	t.Cleanup(func() {
		if _, err := admin.Exec("drop schema " + schema + " cascade"); err != nil {
			t.Logf("清 schema %s 失败：%v", schema, err)
		}
		admin.Close()
	})

	sep := "?"
	if strings.Contains(base, "?") {
		sep = "&"
	}
	return base + sep + "search_path=" + schema
}

// openPostgresForTest 在独立 schema 上开一个库。
func openPostgresForTest(t *testing.T, base string) *Store {
	t.Helper()
	st, err := Open(postgresTestURL(t, base))
	if err != nil {
		t.Fatalf("开库：%v", err)
	}
	t.Cleanup(func() { st.Close() })
	return st
}

// TestPostgresPlaceholders 确认 rebind 真的把每条 SQL 都换了：
// 换漏一条，PostgreSQL 会报 "there is no parameter $0" 之类。
func TestPostgresPlaceholders(t *testing.T) {
	base := os.Getenv("REASSAY_TEST_PG")
	if base == "" {
		t.Skip("没设 REASSAY_TEST_PG")
	}
	for _, query := range Queries() {
		got := rebindDollar(query)
		if strings.Contains(got, "?") {
			t.Errorf("还有没换掉的占位符：%s", got)
		}
		want := strings.Count(query, "?")
		if n := strings.Count(got, "$"); n != want {
			t.Errorf("换了 %d 个，原文有 %d 个：%s", n, want, got)
		}
	}
}

// TestPostgresNeedsNoSuperuser 把「除了我都不是最高权限」落成断言：
// 连上来的角色不是超级用户，也不用 owner 身份，照样能把活干完。
func TestPostgresNeedsNoSuperuser(t *testing.T) {
	base := os.Getenv("REASSAY_TEST_PG")
	if base == "" {
		t.Skip("没设 REASSAY_TEST_PG")
	}
	st := openPostgresForTest(t, base)

	var user string
	var super bool
	if err := st.db.QueryRow(
		"select current_user, (select rolsuper from pg_roles where rolname = current_user)").
		Scan(&user, &super); err != nil {
		t.Fatal(err)
	}
	if super {
		t.Fatalf("%s 是超级用户，这条测试就没意义了", user)
	}

	session, err := st.Resume("/w", "deepseek", "flash")
	if err != nil {
		t.Fatalf("%s 不是超级用户就干不了活：%v", user, err)
	}
	if err := session.Append(Event{Role: "user", Content: "在非超级用户下写一轮"}); err != nil {
		t.Fatal(err)
	}
	again, err := st.Load(session.ID())
	if err != nil {
		t.Fatal(err)
	}
	if got := len(again.Messages()); got != 1 {
		t.Fatalf("读回 %d 条", got)
	}
	t.Logf("以 %s（rolsuper=false）跑通：%s", user, fmt.Sprint(session.ID()))
}
