package main

import "fmt"

func countConnections(groupSize int) int {
	counter := 0

	for numPeople := 1; numPeople < groupSize; numPeople++ {
		counter += numPeople
	}

	return counter
}
func main() {
	fmt.Println(countConnections(5))
}
