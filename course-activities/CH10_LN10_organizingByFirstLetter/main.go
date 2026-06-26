package main

import "fmt"

func getNameCounts(names []string) map[rune]map[string]int {
	mapNameCounts := map[rune]map[string]int{}

	for _, name := range names {
		runes := []rune(name)
		char := runes[0]

		if _, ok := mapNameCounts[char]; !ok {
			mapNameCounts[char] = map[string]int{}
		}

		mapNameCounts[char][name]++
	}
	return mapNameCounts
}

func main() {
	names := []string{"Lorena", "Lorena", "Camila", "Eduarda", "Eduarda", "Elena"}
	fmt.Println(getNameCounts(names))
}
