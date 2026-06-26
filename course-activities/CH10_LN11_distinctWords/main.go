package main

import (
	"fmt"
	"strings"
)

func countDistinctWords(messages []string) int {
	words := map[string]struct{}{}

	for _, msg := range messages {
		msgWords := strings.Fields(msg)
		for _, word := range msgWords {
			word = strings.ToLower(word)
			words[word] = struct{}{}
		}
	}

	return len(words)
}

func main() {
	messages := []string{"I love Naruto", "I LOVE Luffy"}
	fmt.Println(countDistinctWords(messages))
}
