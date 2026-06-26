package main

import "fmt"

func getMessageCosts(messages []string) []float64 {
	messagesCosts := make([]float64, len(messages))

	for i := 0; i < len(messages); i++ {
		messageSize := len(messages[i])
		messagesCosts[i] = float64(messageSize) * 0.01
	}
	return messagesCosts
}

func main() {
	messages := []string{"I", "really", "love", "golang"}
	fmt.Println(getMessageCosts(messages))
}
