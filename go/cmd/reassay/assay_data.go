package main

func sampleAssay() assayResponse {
	return assayResponse{
		Mode: "read-only", DataKind: "prototype", Locked: true, LockedBy: "assay.policy.v1",
		Configuration: configuration{
			ID: "cfg-local", Name: "Local workspace", Revision: 7, Fingerprint: "6e19a4d08b73c25f",
			Provider: "local", Model: "not connected", Persona: "engineer",
			Instructions: []string{"Keep edits inside the workspace.", "Create a recovery point before mutation.", "Preserve source provenance for every atom."},
		},
		Permissions: []permission{
			{ID: "workspace.read", Name: "Read workspace", Scope: "root", Effect: "allow", Locked: true, LockedBy: "assay.policy.v1"},
			{ID: "workspace.write", Name: "Write workspace", Scope: "root", Effect: "approval", Locked: true, LockedBy: "assay.policy.v1"},
			{ID: "shell.run", Name: "Run shell", Scope: "workspace", Effect: "approval", Locked: true, LockedBy: "assay.policy.v1"},
			{ID: "network.fetch", Name: "Fetch network", Scope: "none", Effect: "deny", Locked: true, LockedBy: "assay.policy.v1"},
		},
		Versions: []configurationVersion{
			{Revision: 7, At: "2026-11-25T09:20:00Z", Note: "Require recovery points", Fingerprint: "6e19a4d08b73c25f", Current: true, Changes: []string{"workspace.write: approval", "shell.run: approval"}},
			{Revision: 6, At: "2026-11-24T18:04:00Z", Note: "Narrow network scope", Fingerprint: "b7281cc39a40e6d2", Current: false, Changes: []string{"network.fetch: deny"}},
			{Revision: 5, At: "2026-11-24T15:41:00Z", Note: "Bind engineer persona", Fingerprint: "0a94f8b217d63ce1", Current: false, Changes: []string{"persona: engineer"}},
			{Revision: 4, At: "2026-11-23T11:26:00Z", Note: "Initial local policy", Fingerprint: "ff20d791ca836b04", Current: false, Changes: []string{"workspace.read: allow"}},
		},
	}
}
