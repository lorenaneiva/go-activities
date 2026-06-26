package main

import "fmt"

/*
	create a program with one channel of string
		- a goroutine must send your name through the channel
		- the main must receive and print
	Goal -> understand basic channel and receive
*/

func sendMyName(ch chan string) {
	ch <- "Lorena"
}

func main() {
	myNameCh := make(chan string)

	go sendMyName(myNameCh)

	fmt.Println(<-myNameCh)
}
