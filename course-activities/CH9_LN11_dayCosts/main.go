package main

import "fmt"

type cost struct {
	day   int
	value float64
}

func getDayCosts(costs []cost, day int) []float64 {
	dayCosts := []float64{}

	for i := 0; i < len(costs); i++ {
		if day == costs[i].day {
			dayCosts = append(dayCosts, costs[i].value)
		}
	}

	return dayCosts
}

func main() {
	c1 := cost{10, 2.3}
	c2 := cost{2, 5.22}
	c3 := cost{10, 10.7}

	slice := []cost{c1, c2, c3}
	fmt.Println(getDayCosts(slice, 10))
	fmt.Println(getDayCosts(slice, 11))
}
