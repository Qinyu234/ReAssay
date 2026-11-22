package greet

import "testing"

func TestGreet(t *testing.T) {
	g := Greeter{Prefix: "Hi, "}
	if got := g.Greet("Ada"); got != "Hi, Ada" {
		t.Fatalf("Greet(Ada) = %q，想要 %q", got, "Hi, Ada")
	}
}

func TestGreetEmpty(t *testing.T) {
	var g Greeter = New("Hi, ")
	if got := g.Greet(""); got != "Hi, stranger" {
		t.Fatalf("Greet(空) = %q，想要 %q", got, "Hi, stranger")
	}
}

func TestWelcome(t *testing.T) {
	if got := Welcome("Ada"); got != "Hi, Ada" {
		t.Fatalf("Welcome(Ada) = %q，想要 %q", got, "Hi, Ada")
	}
}
