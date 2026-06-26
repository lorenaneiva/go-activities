package main

import "fmt"

func getUserMap(names []string, phoneNumbers []int) (map[string]user, error) {
	if len(names) != len(phoneNumbers) {
		return nil, fmt.Errorf("invalid sizes")
	}
	userMap := make(map[string]user)

	for i := 0; i < len(names); i++ {
		currentUser := user{names[i], phoneNumbers[i]}
		userMap[names[i]] = currentUser
	}

	return userMap, nil
}

type user struct {
	name        string
	phoneNumber int
}

func main() {
	userMap, err := getUserMap([]string{"Lorena", "Eduarda", "Camila"}, []int{123465789, 987654321, 111111111})

	if err != nil {
		fmt.Println(err.Error())
	} else {
		fmt.Println(userMap)
	}
}
