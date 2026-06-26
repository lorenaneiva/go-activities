package main

import "fmt"

func updateCounts(messagedUsers []string, validUsers map[string]int) {
	for _, userName := range messagedUsers {
		if _, onMap := validUsers[userName]; onMap {
			validUsers[userName]++
		}
	}
}
func main() {
	validUsers := map[string]int{
		"Lorena":  0,
		"Camila":  0,
		"Eduarda": 0,
	}
	messagedUsers := []string{"Lorena", "Lorena", "Eduarda"}

	updateCounts(messagedUsers, validUsers)
	fmt.Println(validUsers)
}
