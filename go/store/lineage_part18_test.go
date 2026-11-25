package store

func (__ractx *_racff9f2f7Ctx) _racff9f2f7Then5() {
	__ractx._racff9f2f7Step6()
}
func (__ractx *_racff9f2f7Ctx) _racff9f2f7If3() {
	if __ractx._racff9f2f7Cond4() {
		__ractx._racff9f2f7Then5()
	}
}
func (__ractx *_racff9f2f7Ctx) _racff9f2f7Step7() {
	__ractx.v4 = []string{"create table sessions(\n  id text primary key,\n  provider tex" +
		"t not null,\n  model text not null,\n  project text not null d" +
		"efault '',\n  cwd text not null default '',\n  created_at bigi" +
		"nt not null,\n  updated_at bigint not null default 0\n)",
		"create index sessions_combo on sessions(provider, model, pro" + "ject, updated_at desc)",
		"create table events(\n  session_id text not null,\n  seq bigin" +
			"t not null,\n  time bigint not null default 0,\n  type text no" +
			"t null default 'message',\n  dir text not null default '',\n  " +
			"role text not null default '',\n  fs_seq bigint not null defa" +
			"ult 0,\n  fs_group text not null default '',\n  payload text n" +
			"ot null default '{}',\n  primary key (session_id, seq)\n)",
		`create index events_by_fs on events(fs_group)`,
		"insert into sessions(id, provider, model, project, cwd, crea" +
			"ted_at, updated_at)\nvalues('s1', 'deepseek', 'flash', '--w--" + "', '/w', 1000, 1000)",
		"insert into events(session_id, seq, time, type, dir, role, f" +
			"s_seq, fs_group, payload)\nvalues('s1', 0, 1000, 'message', '" +
			"out', 'user', 0, '',\n'{\"seq\":0,\"type\":\"message\",\"time\":1000," +
			"\"dir\":\"out\",\"role\":\"user\",\"content\":\"legacy event\"}')",
	}
}
func (__ractx *_racff9f2f7Ctx) _racff9f2f7RangeValue9() {
	__ractx.t18 = __ractx.v4
}
func (__ractx *_racff9f2f7Ctx) _racff9f2f7Cond12() bool {
	return __ractx.v6 != nil
}
func (__ractx *_racff9f2f7Ctx) _racff9f2f7IfInit13() {
	_, __ractx.v6 = __ractx.v2.Exec(__ractx.v5)
}
func (__ractx *_racff9f2f7Ctx) _racff9f2f7Step15() {
	__ractx.v2.Close()
}
func (__ractx *_racff9f2f7Ctx) _racff9f2f7Step16() {
	__ractx.v0.Fatalf("create legacy database: %v\n%s", __ractx.v6, __ractx.v5)
}
func (__ractx *_racff9f2f7Ctx) _racff9f2f7Then14() {
	__ractx._racff9f2f7Step15()
	__ractx._racff9f2f7Step16()
}
func (__ractx *_racff9f2f7Ctx) _racff9f2f7If11() {
	__ractx._racff9f2f7IfInit13()
	if __ractx._racff9f2f7Cond12() {
		__ractx._racff9f2f7Then14()
	}
}
func (__ractx *_racff9f2f7Ctx) _racff9f2f7Loop10() {
	__ractx._racff9f2f7If11()
}
func (__ractx *_racff9f2f7Ctx) _racff9f2f7Range8() {
	__ractx._racff9f2f7RangeValue9()
	for _, __ractx.v5 = range __ractx.t18 {
		if _racff9f2f7RunLoop(1, func() {
			__ractx._racff9f2f7Loop10()
		}) {
			return
		}
	}
}
func (__ractx *_racff9f2f7Ctx) _racff9f2f7Cond18() bool {
	return __ractx.v7 != nil
}
func (__ractx *_racff9f2f7Ctx) _racff9f2f7IfInit19() {
	__ractx.v7 = __ractx.v2.Close()
}
func (__ractx *_racff9f2f7Ctx) _racff9f2f7Step21() {
	__ractx.v0.Fatal(__ractx.v7)
}
func (__ractx *_racff9f2f7Ctx) _racff9f2f7Then20() {
	__ractx._racff9f2f7Step21()
}
