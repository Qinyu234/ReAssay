package main

import "testing"

func TestWordCount(t *testing.T) {
	counts := WordCount("Go go GO gopher; go!")
	want := map[string]int{"go": 4, "gopher": 1}
	if len(counts) != len(want) {
		t.Fatalf("unique = %d, want %d: %v", len(counts), len(want), counts)
	}
	for word, count := range want {
		if counts[word] != count {
			t.Fatalf("%s = %d, want %d", word, counts[word], count)
		}
	}
}

func TestRank(t *testing.T) {
	counts := map[string]int{"beta": 2, "alpha": 2, "gamma": 3}
	got := Rank(counts)
	want := []string{"gamma", "alpha", "beta"}
	if len(got) != len(want) {
		t.Fatalf("rank length = %d, want %d: %v", len(got), len(want), got)
	}
	for index := range want {
		if got[index] != want[index] {
			t.Fatalf("rank[%d] = %s, want %s", index, got[index], want[index])
		}
	}
}
