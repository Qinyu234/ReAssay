package main

import (
	"sort"
	"strings"
	"sync"
	"unicode"
)

func WordCount(text string) map[string]int {
	chunks := make(chan string)
	partials := make(chan map[string]int)
	var workers sync.WaitGroup
	for index := 0; index < 4; index++ {
		workers.Add(1)
		go func() {
			defer workers.Done()
			local := make(map[string]int)
			for chunk := range chunks {
				for _, word := range strings.FieldsFunc(chunk, func(r rune) bool {
					return !unicode.IsLetter(r) && !unicode.IsDigit(r)
				}) {
					local[strings.ToLower(word)]++
				}
			}
			partials <- local
		}()
	}
	go func() {
		workers.Wait()
		close(partials)
	}()
	for _, line := range strings.Split(text, "\n") {
		chunks <- line
	}
	close(chunks)
	total := make(map[string]int)
	for partial := range partials {
		for word, count := range partial {
			total[word] += count
		}
	}
	return total
}

func Rank(counts map[string]int) []string {
	words := make([]string, 0, len(counts))
	for word := range counts {
		words = append(words, word)
	}
	sort.Slice(words, func(left, right int) bool {
		if counts[words[left]] != counts[words[right]] {
			return counts[words[left]] > counts[words[right]]
		}
		return words[left] < words[right]
	})
	return words
}
