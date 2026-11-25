package kernel

type SyncReceipt struct {
	Created bool
	Time    int64
	Changed int
	Added   int
	Removed int
	Pairs   int
	Seq     int64
	Hash    string
	Stamp   string
}
