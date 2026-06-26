package main

import "fmt"

/*
	Create a goroutine that sends numbers from 10 down to 1
		- main receives and prints them
		- at the end print "done"
	-> Done must print only after all numbers are received
*/

func sendsNumbers(ch chan int) {
	for i := 10; i > 0; i-- {
		ch <- i
	}
	close(ch)
}

func main() {
	reverseNumbersChannel := make(chan int)

	go sendsNumbers(reverseNumbersChannel)

	for num := range reverseNumbersChannel {
		fmt.Println(num)
	}
	fmt.Println("Done")
}
