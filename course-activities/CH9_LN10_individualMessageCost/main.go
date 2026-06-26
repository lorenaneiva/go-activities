package main

import "fmt"

func sum(nums ...int) int {
	sum := 0
	for i := 0; i < len(nums); i++ {
		sum += nums[i]
	}
	return sum
}

func main() {
	fmt.Println(sum(9, 1, 5, 4, 5, 2, 2))
}
