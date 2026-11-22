package store

import (
	"database/sql"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
)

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

func openPostgresForTest(t *testing.T, base string) *Store {
	t.Helper()
	st, err := Open(postgresTestURL(t, base))
	if err != nil {
		t.Fatalf("开库：%v", err)
	}
	t.Cleanup(func() { st.Close() })
	return st
}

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
