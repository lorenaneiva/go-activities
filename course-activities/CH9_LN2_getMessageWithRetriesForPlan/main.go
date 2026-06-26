package main

import (
	"errors"
	"fmt"
)

const (
	planFree = "free"
	planPro  = "pro"
)

func getMessageWithRetriesForPlan(plan string, messages [3]string) ([]string, error) {
	if plan == planPro {
		sliceMessages := messages[:]
		return sliceMessages, nil
	}

	if plan == planFree {
		sliceMessages := messages[:2]
		return sliceMessages, nil
	}

	var nilSlice []string
	return nilSlice, errors.New("unsupported plan")
}
func main() {
	array := [3]string{"One", "Pie", "ce"}
	messages, err := getMessageWithRetriesForPlan(planPro, array)

	if err != nil {
		fmt.Println(err)
	}

	fmt.Println(messages)
}
