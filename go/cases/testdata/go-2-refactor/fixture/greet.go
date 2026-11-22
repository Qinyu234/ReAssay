package greet

// Greeter 是一个带固定前缀的问候器。
type Greeter struct {
	Prefix string
}

// Greet 返回前缀加名字；名字为空时用 stranger。
func (g Greeter) Greet(name string) string {
	if name == "" {
		return g.Prefix + "stranger"
	}
	return g.Prefix + name
}

// New 按前缀造一个 Greeter。
func New(prefix string) Greeter {
	return Greeter{Prefix: prefix}
}
