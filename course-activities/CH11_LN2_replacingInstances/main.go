package main

import (
	"fmt"
	"strings"
)

func removeProfanity(message *string) {
	msg := strings.ReplaceAll(*message, "fubb", "****")
	msg = strings.ReplaceAll(msg, "shiz", "****")
	msg = strings.ReplaceAll(msg, "witch", "*****")

	*message = msg
}

func main() {
	msg := "Hello witch, fubb"
	msgPtr := &msg
	fmt.Println(msgPtr, msg)
	removeProfanity(msgPtr)
	fmt.Println(msgPtr, msg)
}
