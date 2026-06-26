package main

import "fmt"

func (e *email) setMessage(newMessage string) {
	e.message = newMessage
}

// don't edit below this line

type email struct {
	message     string
	fromAddress string
	toAddress   string
}

func main() {
	myEmail := email{"I'm going to be the king of pirates", "sunny", "world"}
	myEmail.setMessage("gomu gomu no")
	fmt.Println(myEmail)
}
