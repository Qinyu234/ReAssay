package mcpserver

import "reassay/store"

type sendRequest struct {
	Prompt        string             `json:"prompt,omitempty"`
	Provider      string             `json:"provider,omitempty"`
	Model         string             `json:"model,omitempty"`
	MaxSteps      int                `json:"max_steps,omitempty"`
	Configuration *sendConfiguration `json:"configuration,omitempty"`
}

type execution struct {
	Call      string           `json:"call"`
	Tool      string           `json:"tool"`
	Exit      int              `json:"exit"`
	FsSeq     int64            `json:"fs_seq,omitempty"`
	Output    string           `json:"output,omitempty"`
	Denied    bool             `json:"denied"`
	Operation *store.Operation `json:"operation,omitempty"`
}

type sendUsage struct {
	Input      int `json:"input"`
	Cached     int `json:"cached,omitempty"`
	CacheWrite int `json:"cache_write,omitempty"`
	Output     int `json:"output"`
	Reasoning  int `json:"reasoning,omitempty"`
}

type sendResponse struct {
	Session       string                    `json:"session"`
	Text          string                    `json:"text"`
	Steps         int                       `json:"steps"`
	Stopped       string                    `json:"stopped"`
	Records       int                       `json:"records"`
	Reads         int                       `json:"reads"`
	Executions    []execution               `json:"executions"`
	Usage         sendUsage                 `json:"usage"`
	Tps           float64                   `json:"tps"`
	TotalTps      float64                   `json:"total_tps"`
	Children      []string                  `json:"children,omitempty"`
	Ms            int                       `json:"ms"`
	Capability    string                    `json:"capability,omitempty"`
	Configuration *sendConfigurationBinding `json:"configuration,omitempty"`
	ContextDigest string                    `json:"context_digest,omitempty"`
}
