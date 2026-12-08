# workspace

`workspace` is a virtual namespace over real source directories. A model sees only virtual paths such as `workspace/a/src/main.go`; it never sees `C:\a\src\main.go`. The host path exists only inside the workspace mount record and is never returned in a model-facing result or error.

## Model

```text
C:\a\          -> workspace/a/
C:\a\src\gen\  -> workspace/a/src/gen/
D:\shared\lib\ -> workspace/lib/
```

A mount maps one real `source_root` to one virtual `mount_path`. Mounts may overlap: a nested mount can sit inside another mount, and two mounts may contribute entries to the same virtual directory. Resolution is an ordered overlay.

## Mount and view

A workspace is a named ordered list of mounts.

| Operation | Contract |
|---|---|
| `workspace.create <name:char+>` | Create an empty named workspace. |
| `workspace.open <name:char+>` | Select an existing workspace for the current page. |
| `workspace.mount <virtual_path:path> <source_path:path>` | Add a mount. The default view is a snapshot. |
| `workspace.unmount <virtual_path:path>` | Remove that mount from the workspace. Does not delete the source. |
| `workspace.list [--after <cursor:path>] [--limit <count:line>]` | List mounts ordered by virtual path. |
| `workspace.refresh <virtual_path:path>` | Re-snapshot that mount from its source. |
| `workspace.resolve <virtual_path:path>` | Return an opaque `Root` handle plus relative path for `filesystem`. |

The default is **snapshot view**: mounting takes a copy at that moment and does not follow later source changes. `workspace.refresh` is the only operation that updates the snapshot. Live-follow mode is not the default and must be explicit if added later.

`workspace.resolve` is the only way a model-facing call obtains a filesystem root. It rejects a virtual path that is not under a mount. The returned host-side identity is not serialized into model output.

## Overlap

- The longest matching virtual prefix wins for a single path.
- If two mounts have the same virtual path, the later mount is on top.
- A read for a missing path falls through to the next overlapping mount, closest virtual prefix first.
- A directory listing merges names from all overlapping layers. A name is shown once, from the highest layer that owns it.
- If writes are later granted, a write targets only the top layer and never falls through. Today the model has no write registration.
- Overlap is arrangement, not a merge on disk. No layer rewrites another layer.

## Permissions

- `workspace` never grants permission. `authority` decides.
- The model currently receives a **read registration** for mounted virtual paths.
- The model currently receives **no write registration** for any workspace path. `tee`, `sed`, `mkdir`, `mv`, `rm`, `touch`, `truncate`, and `chmod` from a model call fail before touching the mount.
- Reads, `stat`, `ls`, `find`, `grep`, `diff`, and `sha256sum` may use mounted paths within the read registration.
- Errors report the virtual path. A source path may appear only in the host-side mount record and in explicit human administration, never in a model-visible error.

## Management

The management shape follows a VS Code multi-root workspace:

- The explorer shows one virtual root with mounts as top-level folders. The UI action "Add Folder" is `workspace.mount`; "Remove Folder" is `workspace.unmount`.
- Adding or removing a mount changes arrangement only; it does not copy files back to the source.
- The workspace is the active set of mounts for a page. Switching workspaces changes the visible root set, not file bytes.
- `refresh` is explicit. There is no hidden background sync and no default write-back.
- Discovery and ignore rules shape attention inside a mount; they are not ACLs.

## Not owned

- File bytes and file commands: `filesystem`.
- Permission grants and write registration: `authority`.
- Conflict and compensation: `concurrency`.
- Snapshots, effect records, diffs, and restore: `traceability`.
- Human page layout: `human_interface`.
- Model call syntax: `model_actuation`.