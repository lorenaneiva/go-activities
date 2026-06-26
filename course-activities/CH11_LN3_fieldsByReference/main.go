package main

import "fmt"

type Analytics struct {
	MessagesTotal     int
	MessagesFailed    int
	MessagesSucceeded int
}

type Message struct {
	Recipient string
	Success   bool
}

// don't touch above this line

func analyzeMessage(analytic *Analytics, msg Message) {
	analytic.MessagesTotal++
	if msg.Success {
		analytic.MessagesSucceeded++
	} else {
		analytic.MessagesFailed++
	}
}

func main() {
	analyticStruct := Analytics{}
	msg := Message{"recipient", false}

	fmt.Println(analyticStruct)

	analyzeMessage(&analyticStruct, msg)

	fmt.Println(analyticStruct)
}
