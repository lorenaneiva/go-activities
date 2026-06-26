package main

import "fmt"

func main() {
	numSentCh := make(chan int)
	numBatches := 10

	go sendReports(numBatches, numSentCh)

	fmt.Println(countReports(numSentCh))

}

func countReports(numSentCh chan int) int {
	var total int
	for {
		sentValue, isOpen := <-numSentCh

		if !isOpen {
			break
		}

		total += sentValue
	}
	return total
}

// don't touch below this line

func sendReports(numBatches int, ch chan int) {
	for i := 0; i < numBatches; i++ {
		numReports := i*23 + 32%17
		ch <- numReports
	}
	close(ch)
}
