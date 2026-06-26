package main

import "fmt"

type Message interface {
	Type() string
}

type TextMessage struct {
	Sender  string
	Content string
}

func (tm TextMessage) Type() string {
	return "text"
}

type MediaMessage struct {
	Sender    string
	MediaType string
	Content   string
}

func (mm MediaMessage) Type() string {
	return "media"
}

type LinkMessage struct {
	Sender  string
	URL     string
	Content string
}

func (lm LinkMessage) Type() string {
	return "link"
}

// Don't touch above this line

func filterMessages(messages []Message, filterType string) []Message {
	filteredMessages := []Message{}

	for _, msg := range messages {
		if msg.Type() == filterType {
			filteredMessages = append(filteredMessages, msg)
		}
	}

	return filteredMessages
}

func main() {
	msg1 := TextMessage{Sender: "eduarda", Content: "text"}
	msg2 := TextMessage{Sender: "lorena", Content: "text"}
	msg3 := LinkMessage{Sender: "pedro", URL: "google.com", Content: "link"}
	msg4 := LinkMessage{Sender: "eduardo", URL: "youtube.com", Content: "link"}
	msg5 := MediaMessage{Sender: "beatriz", MediaType: "png", Content: "media"}
	msg6 := MediaMessage{Sender: "gabrielly", MediaType: "jpeg", Content: "media"}

	sliceMessages := []Message{msg1, msg2, msg3, msg4, msg5, msg6}
	fmt.Println(filterMessages(sliceMessages, "text"))
}
