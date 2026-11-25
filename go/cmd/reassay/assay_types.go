package main

type configuration struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	Revision     int      `json:"revision"`
	Fingerprint  string   `json:"fingerprint"`
	Provider     string   `json:"provider"`
	Model        string   `json:"model"`
	Persona      string   `json:"persona"`
	Instructions []string `json:"instructions"`
}

type permission struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Scope    string `json:"scope"`
	Effect   string `json:"effect"`
	Locked   bool   `json:"locked"`
	LockedBy string `json:"lockedBy"`
}

type configurationVersion struct {
	Revision    int      `json:"revision"`
	At          string   `json:"at"`
	Note        string   `json:"note"`
	Fingerprint string   `json:"fingerprint"`
	Current     bool     `json:"current"`
	Changes     []string `json:"changes"`
}

type assayResponse struct {
	Mode          string                 `json:"mode"`
	DataKind      string                 `json:"dataKind"`
	Configuration configuration          `json:"configuration"`
	Permissions   []permission           `json:"permissions"`
	Locked        bool                   `json:"locked"`
	LockedBy      string                 `json:"lockedBy"`
	Versions      []configurationVersion `json:"versions"`
}
