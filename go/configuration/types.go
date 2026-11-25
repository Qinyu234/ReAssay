package configuration

type Configuration struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	LatestRevision int64  `json:"latestRevision"`
	CreatedAt      int64  `json:"createdAt"`
	UpdatedAt      int64  `json:"updatedAt"`
}

type Revision struct {
	Revision     int64       `json:"revision"`
	CreatedAt    int64       `json:"createdAt"`
	Provider     string      `json:"provider"`
	Model        string      `json:"model"`
	Persona      string      `json:"persona"`
	Instructions []string    `json:"instructions"`
	Components   []Component `json:"components"`
	Budget       Budget      `json:"budget"`
	Params       Params      `json:"params"`
}

type Component struct {
	Kind    string `json:"kind"`
	ID      string `json:"id"`
	Version string `json:"version"`
}

type Budget struct {
	ContextTokens int64 `json:"contextTokens"`
	MaxSteps      int64 `json:"maxSteps"`
	Concurrency   int64 `json:"concurrency"`
}

type Params struct {
	Temperature float64 `json:"temperature"`
	MaxOutput   int64   `json:"maxOutput"`
	Thinking    string  `json:"thinking"`
}

type RevisionMeta struct {
	Revision  int64 `json:"revision"`
	CreatedAt int64 `json:"createdAt"`
}

const digestVersion = 1
