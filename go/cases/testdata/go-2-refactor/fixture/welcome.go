package greet

func Welcome(name string) string {
	g := Greeter{Prefix: "Hi, "}
	return g.Greet(name)
}
