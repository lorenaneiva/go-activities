package main

import "fmt"

/*
	Create a goroutine that sends numbers from 1 to 100
		- main receives all numbers and calculates the total sum
		- use a channel
*/

func sendNumbers(ch chan int) {
	for i := 1; i <= 100; i++ {
		ch <- i
	}
	close(ch)
}

func main() {
	numbersCh := make(chan int)

	go sendNumbers(numbersCh)

	var total int

	for num := range numbersCh {
		total += num
	}

	fmt.Println(total)
}
