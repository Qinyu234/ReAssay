package greet

// Welcome 是给调用方的门面：固定用 "Hi, " 前缀。
func Welcome(name string) string {
	g := Greeter{Prefix: "Hi, "}
	return g.Greet(name)
}
