package main

import "fmt"

/*
	Create two channels
	1 - for pings
	2 - for pongs
	Create two goroutines
	1 - called pinger
		- sends 5 pings
	2 - called ponger
		- receives each pinger and sends back one pong
	main
		- print every pong
		- at the end, print: "Game Over"
*/

func main() {
	pingsCh := make(chan struct{})
	pongsCh := make(chan struct{})
	go pinger(pingsCh)
	go ponger(pingsCh, pongsCh)

	for range pongsCh {
		fmt.Println("pong")
	}

	fmt.Println("Game Over")
}

func pinger(pingsCh chan struct{}) {
	for i := 1; i <= 5; i++ {
		pingsCh <- struct{}{}
	}
	close(pingsCh)
}

func ponger(pingsCh chan struct{}, pongsCh chan struct{}) {
	for range pingsCh {
		pongsCh <- struct{}{}
	}
	close(pongsCh)
}
