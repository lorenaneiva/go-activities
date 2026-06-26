package main

import "fmt"

func deleteIfNecessary(users map[string]user, name string) (deleted bool, err error) {
	foundUser, wasFound := users[name]
	if !wasFound {
		return false, fmt.Errorf("user %s not found", name)
	}
	if !foundUser.scheduledForDeletion {
		return false, nil
	}

	delete(users, name)

	return true, nil
}

type user struct {
	name                 string
	number               int
	scheduledForDeletion bool
}

func main() {
	users := map[string]user{
		"John": {
			name:                 "John",
			number:               1,
			scheduledForDeletion: true,
		},
		"Mary": {
			name:                 "Mary",
			number:               2,
			scheduledForDeletion: false,
		},
	}
	deleted, err := deleteIfNecessary(users, "Mary")
	fmt.Println(users, deleted, err)

	deleted, err = deleteIfNecessary(users, "Peter")
	fmt.Println(users, deleted, err)

	deleted, err = deleteIfNecessary(users, "John")
	fmt.Println(users, deleted, err)

}
