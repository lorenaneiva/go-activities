package main

import "fmt"

/*
	Create a program where a goroutine sends number from 1 to 5 through a channel
	main must receive all numbers and print them
	- use for range over the channel
	who closes the channel?
	-> with the close() function
*/

func sendNumbers(ch chan int) {
	for i := 1; i <= 5; i++ {
		ch <- i
	}
	close(ch)
}

func main() {
	numbersChannel := make(chan int)
	go sendNumbers(numbersChannel)
	for num := range numbersChannel {
		fmt.Println(num)
	}
}
