package reversibility

type Class int

const (
	Reversible Class = iota
	Conditional
	Irreversible
)

func (c Class) String() string {
	switch c {
	case Reversible:
		return "reversible"
	case Conditional:
		return "conditional"
	case Irreversible:
		return "irreversible"
	default:
		return "unknown"
	}
}

type Plan struct {
	Class           Class
	NeedsCheckpoint bool
	Residuals       []string
	Reason          string
}
