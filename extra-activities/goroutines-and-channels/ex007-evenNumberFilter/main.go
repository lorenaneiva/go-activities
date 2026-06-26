package main

import "fmt"

/*
	Create two goroutines
		1 - sends numbers from 1 to 20
		2 - receives those numbers and sends only even numbers to another channel
		main prints the even numbers
	who closes the first channel and second channel?
	the sendNumbers closes the first when the loop ends, the isEven closes the second after the loop ends too
*/

func sendsNumbers(numbersCh chan int) {
	for i := 1; i <= 20; i++ {
		numbersCh <- i
	}
	close(numbersCh)
}

func isEven(numbersCh chan int, evenNumbersCh chan int) {
	for num := range numbersCh {
		if num%2 == 0 {
			evenNumbersCh <- num
		}
	}
	close(evenNumbersCh)
}

func main() {
	numbersCh := make(chan int)
	evenNumbersCh := make(chan int)

	go sendsNumbers(numbersCh)
	go isEven(numbersCh, evenNumbersCh)

	for num := range evenNumbersCh {
		fmt.Println(num)
	}
}
