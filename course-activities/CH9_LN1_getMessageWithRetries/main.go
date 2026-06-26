package main

import "fmt"

func getMessageWithRetries(primary, secondary, tertiary string) ([3]string, [3]int) {

	originalMessages := [3]string{primary, secondary, tertiary}
	sendingCost := [3]int{len(primary), len(secondary), len(tertiary)}

	return originalMessages, sendingCost
}

func main() {
	msgs, costs := getMessageWithRetries("Hello!", "Hi", "ANSWER MY HELLO NOW!")

	fmt.Println(msgs)
	fmt.Println(costs)

}
