package main

import "fmt"

func addEmailsToQueue(emails []string) chan string {
	bufferedChannel := make(chan string, len(emails))
	for _, value := range emails {
		bufferedChannel <- value
	}

	close(bufferedChannel)

	return bufferedChannel
}

func main() {
	emails := []string{"hi", "goodbye", "professional", "really", "omg"}

	queue := addEmailsToQueue(emails)

	for value := range queue {
		fmt.Println(value)
	}
}
