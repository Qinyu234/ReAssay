package filesystem

type Read struct {
	Path   string `json:"path"`
	Digest string `json:"digest"`
	Bytes  int    `json:"bytes,omitempty"`
	Lines  int    `json:"lines,omitempty"`
	Offset int    `json:"offset,omitempty"`
	Limit  int    `json:"limit,omitempty"`
	Via    string `json:"via"`
	Call   string `json:"call,omitempty"`
	Dir    bool   `json:"dir,omitempty"`
}

type atomResult struct {
	text    string
	exit    int
	seq     int64
	changed []string
	reads   []Read
	cwd     string
	err     error
}
