package main

import "fmt"

/*
Create a program where a goroutine prints "hello from goroutine", but main must wait correctly before exiting
  - Use a channel

Goal -> Understand that main can exit before a goroutine finishes
*/
func main() {
	signal := make(chan struct{})
	go sayHello(signal)
	<-signal
}

func sayHello(ch chan struct{}) {
	fmt.Println("hello from goroutine")
	ch <- struct{}{}
}
