package main

import "fmt"

/*
	Create a goroutine that sends these words through a channel [ "go", "channels", "are", "powerful"]
		- main must print each word
		- after the channel closes, main must print "no more words"
*/

func sendWords(ch chan string) {
	words := [4]string{"go", "channels", "are", "powerful"}
	for _, word := range words {
		ch <- word
	}
	close(ch)
}

func main() {
	wordsCh := make(chan string)

	go sendWords(wordsCh)

	for word := range wordsCh {
		fmt.Println(word)
	}
}
