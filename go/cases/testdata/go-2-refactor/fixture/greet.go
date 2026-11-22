package greet

type Greeter struct {
	Prefix string
}

func (g Greeter) Greet(name string) string {
	if name == "" {
		return g.Prefix + "stranger"
	}
	return g.Prefix + name
}

func New(prefix string) Greeter {
	return Greeter{Prefix: prefix}
}
