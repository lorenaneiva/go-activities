package main

import (
	"fmt"
	"time"
)

type email struct {
	body string
	date time.Time
}

func checkEmailAge(emails [3]email) [3]bool {
	isOldChan := make(chan bool)

	go sendIsOld(isOldChan, emails)

	isOld := [3]bool{}
	isOld[0] = <-isOldChan // the first value is the first out
	isOld[1] = <-isOldChan // sec
	isOld[2] = <-isOldChan // th
	return isOld
}

// don't touch below this line

func sendIsOld(isOldChan chan<- bool, emails [3]email) {
	for _, e := range emails {
		if e.date.Before(time.Date(2020, 0, 0, 0, 0, 0, 0, time.UTC)) {
			isOldChan <- true
			continue
		}
		isOldChan <- false
	}
}

func main() {
	firstEmail := email{
		body: "Luffy I love you",
		date: time.Date(2020, 3, 0, 0, 0, 0, 0, time.UTC),
	}
	secondEmail := email{
		body: "Naruto I love you",
		date: time.Date(2020, 3, 0, 0, 0, 0, 0, time.UTC),
	}
	thirdEmail := email{
		body: "Sasuke I love you",
		date: time.Date(2020, 3, 0, 0, 0, 0, 0, time.UTC),
	}

	sliceOfEmails := [3]email{firstEmail, secondEmail, thirdEmail}

	fmt.Println(checkEmailAge(sliceOfEmails))
}
