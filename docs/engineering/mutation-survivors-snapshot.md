# Original full-workspace mutation survivors snapshot

Snapshot: 2026-12-10. Source: saved cargo mutants --workspace output. This is historical, not current reconciliation.

Results at snapshot: 760 tested; 568 caught; 78 missed; 13 timeouts; 101 unviable.

`	ext
MISSED   crates/fsatoms/src/atoms.rs:39:5: replace is_exec -> bool with true in 1s build + 2s test
MISSED   crates/fsatoms/src/atoms.rs:39:5: replace is_exec -> bool with false in 1s build + 3s test
MISSED   crates/fsatoms/src/atoms.rs:40:43: replace != with == in is_exec in 1s build + 3s test
MISSED   crates/fsatoms/src/atoms.rs:40:35: replace & with | in is_exec in 1s build + 3s test
MISSED   crates/fsatoms/src/atoms.rs:40:35: replace & with ^ in is_exec in 1s build + 3s test
MISSED   crates/fsatoms/src/atoms.rs:45:5: replace is_exec -> bool with true in 1s build + 3s test
TIMEOUT  crates/fsatoms/src/atoms.rs:285:29: replace + with * in glob_match in 1s build + 77s test
MISSED   crates/fsatoms/src/atoms.rs:292:37: replace + with * in glob_match in 1s build + 2s test
TIMEOUT  crates/fsatoms/src/atoms.rs:293:21: replace += with *= in glob_match in 1s build + 77s test
TIMEOUT  crates/fsatoms/src/atoms.rs:304:25: replace + with * in glob_match in 1s build + 77s test
MISSED   crates/fsatoms/src/atoms.rs:365:27: replace || with && in find_inner in 1s build + 3s test
TIMEOUT  crates/fsatoms/src/diff.rs:15:16: replace += with *= in diff_text in 1s build + 77s test
TIMEOUT  crates/fsatoms/src/diff.rs:23:16: replace += with *= in diff_text in 1s build + 77s test
MISSED   crates/fsatoms/src/write.rs:16:5: replace guard_components -> Result<(), FsError> with Ok(()) in 1s build + 3s test
MISSED   crates/fsatoms/src/write.rs:21:26: replace && with || in guard_components in 1s build + 3s test
MISSED   crates/fsatoms/src/write.rs:21:12: delete ! in guard_components in 1s build + 3s test
MISSED   crates/fsatoms/src/write.rs:21:39: replace == with != in guard_components in 1s build + 3s test
MISSED   crates/fsatoms/src/write.rs:21:35: replace + with * in guard_components in 1s build + 3s test
MISSED   crates/fsatoms/src/write.rs:25:29: replace match guard metadata.file_type().is_symlink() with false in guard_components in 1s build + 3s test
MISSED   crates/fsatoms/src/write.rs:29:27: replace match guard error.kind() == std::io::ErrorKind::NotFound with true in guard_components in 1s build + 3s test
MISSED   crates/fsatoms/src/write.rs:37:5: replace reject_base_symlink -> Result<(), FsError> with Ok(()) in 1s build + 3s test
TIMEOUT  crates/fsatoms/src/write.rs:411:24: replace + with * in replace_bytes in 1s build + 77s test
MISSED   crates/fsatoms/src/write.rs:426:5: replace is_exec -> Result<bool, FsError> with Ok(true) in 1s build + 3s test
MISSED   crates/fsatoms/src/write.rs:426:5: replace is_exec -> Result<bool, FsError> with Ok(false) in 1s build + 3s test
MISSED   crates/fsatoms/src/write.rs:428:46: replace != with == in is_exec in 1s build + 3s test
MISSED   crates/fsatoms/src/write.rs:428:38: replace & with | in is_exec in 1s build + 3s test
MISSED   crates/fsatoms/src/write.rs:428:38: replace & with ^ in is_exec in 1s build + 3s test
MISSED   crates/fsatoms/src/write.rs:437:5: replace is_exec -> Result<bool, FsError> with Ok(true) in 1s build + 3s test
MISSED   crates/fsatoms/src/write.rs:442:5: replace set_exec -> Result<(), FsError> with Ok(()) in 1s build + 3s test
MISSED   crates/fsatoms/src/write.rs:445:39: replace | with & in set_exec in 1s build + 3s test
MISSED   crates/fsatoms/src/write.rs:445:39: replace | with ^ in set_exec in 1s build + 3s test
MISSED   crates/fsatoms/src/write.rs:447:39: replace & with | in set_exec in 1s build + 3s test
MISSED   crates/fsatoms/src/write.rs:447:39: replace & with ^ in set_exec in 1s build + 3s test
MISSED   crates/fsatoms/src/write.rs:447:41: delete ! in set_exec in 1s build + 3s test
MISSED   crates/fsatoms/src/write.rs:464:5: replace io_path -> FsError with Default::default() in 1s build + 3s test
MISSED   crates/hlc/src/lib.rs:18:9: replace <impl fmt::Display for Hlc>::fmt -> fmt::Result with Ok(Default::default()) in 0s build + 0s test
MISSED   crates/hlc/src/lib.rs:28:5: replace wall_ms -> u64 with 0 in 0s build + 0s test
MISSED   crates/hlc/src/lib.rs:28:5: replace wall_ms -> u64 with 1 in 0s build + 0s test
MISSED   crates/provider/src/ollama.rs:141:22: replace > with == in read_head in 1s build + 0s test
MISSED   crates/provider/src/ollama.rs:141:22: replace > with >= in read_head in 1s build + 0s test
TIMEOUT  crates/provider/src/ollama.rs:158:17: replace == with != in read_rest in 1s build + 77s test
MISSED   crates/provider/src/ollama.rs:162:22: replace > with == in read_rest in 1s build + 0s test
MISSED   crates/provider/src/ollama.rs:162:22: replace > with < in read_rest in 1s build + 0s test
MISSED   crates/provider/src/ollama.rs:162:22: replace > with >= in read_rest in 1s build + 0s test
MISSED   crates/rpc/src/state.rs:38:9: replace <impl std::fmt::Debug for AppState>::fmt -> std::fmt::Result with Ok(Default::default()) in 2s build + 2s test
MISSED   crates/rpc/src/state.rs:305:9: delete match arm "system" in message_from in 2s build + 2s test
MISSED   crates/rpc/src/wire.rs:117:25: replace > with == in read_request in 2s build + 2s test
MISSED   crates/rpc/src/wire.rs:117:25: replace > with >= in read_request in 3s build + 2s test
MISSED   crates/rpc/src/wire.rs:117:42: replace + with - in read_request in 3s build + 2s test
TIMEOUT  crates/rpc/src/wire.rs:128:5: replace take_request -> Option<Request> with None in 3s build + 77s test
TIMEOUT  crates/rpc/src/wire.rs:134:23: replace + with * in take_request in 2s build + 77s test
TIMEOUT  crates/rpc/src/wire.rs:135:21: replace + with * in take_request in 5s build + 77s test
TIMEOUT  crates/rpc/src/wire.rs:136:21: replace < with == in take_request in 2s build + 77s test
TIMEOUT  crates/rpc/src/wire.rs:136:21: replace < with <= in take_request in 2s build + 77s test
MISSED   crates/rpc/src/wire.rs:153:9: delete match arm 400 in respond in 3s build + 2s test
MISSED   crates/rpc/src/wire.rs:155:9: delete match arm 403 in respond in 3s build + 2s test
TIMEOUT  crates/rpc/src/wire.rs:171:5: replace find_header_end -> Option<usize> with None in 3s build + 77s test
MISSED   crates/rpc/src/wire.rs:222:31: replace match guard port.chars().all(|ch| ch.is_ascii_digit()) with true in host_allowed in 3s build + 2s test
MISSED   crates/rpc/src/wire.rs:232:35: replace != with == in origin_is_loopback in 2s build + 2s test
MISSED   crates/rpc/src/handlers/fs.rs:115:5: replace fs_find_instruction -> Result<Value, RpcError> with Ok(Default::default()) in 3s build + 2s test
MISSED   crates/store/src/lib.rs:37:9: replace <impl fmt::Display for StoreError>::fmt -> fmt::Result with Ok(Default::default()) in 0s build + 0s test
MISSED   crates/store/src/lib.rs:131:9: replace <impl fmt::Debug for Store>::fmt -> fmt::Result with Ok(Default::default()) in 1s build + 0s test
MISSED   crates/store/src/context.rs:7:9: replace Store::insert_context -> Result<(), StoreError> with Ok(()) in 1s build + 0s test
MISSED   crates/store/src/context.rs:22:9: replace Store::append_context_event -> Result<(), StoreError> with Ok(()) in 1s build + 0s test
MISSED   crates/store/src/context.rs:35:9: replace Store::read_context_events -> Result<Vec<ContextEventRow>, StoreError> with Ok(vec![]) in 0s build + 0s test
MISSED   crates/store/src/context.rs:55:9: replace Store::set_context_archived -> Result<(), StoreError> with Ok(()) in 0s build + 0s test
MISSED   crates/store/src/context.rs:64:9: replace Store::list_contexts -> Result<Vec<ContextRow>, StoreError> with Ok(vec![]) in 0s build + 0s test
MISSED   crates/store/src/context.rs:71:49: replace != with == in Store::list_contexts in 0s build + 0s test
MISSED   crates/store/src/mounts.rs:41:9: replace Store::list_workspaces -> Result<Vec<(String, String)>, StoreError> with Ok(vec![]) in 1s build + 0s test
MISSED   crates/store/src/mounts.rs:41:9: replace Store::list_workspaces -> Result<Vec<(String, String)>, StoreError> with Ok(vec![(String::new(), String::new())]) in 0s build + 0s test
MISSED   crates/store/src/mounts.rs:41:9: replace Store::list_workspaces -> Result<Vec<(String, String)>, StoreError> with Ok(vec![(String::new(), "xyzzy".into())]) in 1s build + 0s test
MISSED   crates/store/src/mounts.rs:41:9: replace Store::list_workspaces -> Result<Vec<(String, String)>, StoreError> with Ok(vec![("xyzzy".into(), String::new())]) in 1s build + 0s test
MISSED   crates/store/src/mounts.rs:41:9: replace Store::list_workspaces -> Result<Vec<(String, String)>, StoreError> with Ok(vec![("xyzzy".into(), "xyzzy".into())]) in 1s build + 0s test
MISSED   crates/store/src/sessions.rs:13:9: replace Store::insert_session -> Result<(), StoreError> with Ok(()) in 1s build + 0s test
MISSED   crates/store/src/sessions.rs:34:9: replace Store::append_session_message -> Result<(), StoreError> with Ok(()) in 1s build + 0s test
MISSED   crates/store/src/sessions.rs:47:9: replace Store::read_session_messages -> Result<Vec<SessionMessage>, StoreError> with Ok(vec![]) in 0s build + 0s test
MISSED   crates/store/src/sessions.rs:67:9: replace Store::list_sessions -> Result<Vec<SessionRow>, StoreError> with Ok(vec![]) in 0s build + 0s test
MISSED   crates/store/src/sessions.rs:74:49: replace != with == in Store::list_sessions in 0s build + 0s test
MISSED   crates/store/src/sessions.rs:86:9: replace Store::set_session_archived -> Result<(), StoreError> with Ok(()) in 1s build + 0s test
MISSED   crates/store/src/trace.rs:59:9: replace Store::latest_hlc -> Result<Option<Hlc>, StoreError> with Ok(None) in 1s build + 0s test
MISSED   crates/store/src/trace.rs:76:9: replace Store::read_trace -> Result<Option<TraceRow>, StoreError> with Ok(None) in 0s build + 0s test
MISSED   crates/trace/src/lib.rs:188:18: replace += with -= in project_symlink_entry in 1s build + 0s test
MISSED   crates/trace/src/lib.rs:188:18: replace += with *= in project_symlink_entry in 0s build + 0s test
MISSED   crates/trace/src/lib.rs:234:23: replace += with -= in project_file_entry in 1s build + 0s test
MISSED   crates/trace/src/lib.rs:234:23: replace += with *= in project_file_entry in 1s build + 0s test
MISSED   crates/trace/src/lib.rs:267:5: replace is_exec -> bool with true in 1s build + 0s test
MISSED   crates/trace/src/lib.rs:267:5: replace is_exec -> bool with false in 1s build + 0s test
MISSED   crates/trace/src/lib.rs:268:43: replace != with == in is_exec in 1s build + 0s test
MISSED   crates/trace/src/lib.rs:268:35: replace & with | in is_exec in 1s build + 0s test
MISSED   crates/trace/src/lib.rs:268:35: replace & with ^ in is_exec in 0s build + 0s test
MISSED   crates/trace/src/lib.rs:273:5: replace is_exec -> bool with true in 0s build + 0s test
`
