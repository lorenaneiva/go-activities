package main

import "fmt"

type formatter interface {
	format() (formatted string)
}
type bold struct {
	message string
}

func (b bold) format() (formatted string) {
	return b.message
}

type plainText struct {
	message string
}

func (p plainText) format() (formatted string) {
	return fmt.Sprintf("**" + p.message + "**")
}

type code struct {
	message string
}

func (c code) format() (formatted string) {
	return fmt.Sprintf("`" + c.message + "`")
}

func sendMessage(format formatter) string {
	return format.format() // Adjusted to call Format without an argument
}

func main() {
	var b bold
	b.message = "Hi, congratulations!"
	p := plainText{message: "Hello, Lorena!"}
	c := code{"if wanttoberich {study} else {go watch one piece}"}

	fmt.Println(sendMessage(b))
	fmt.Println(sendMessage(p))
	fmt.Println(sendMessage(c))
}
