package main

import "fmt"

type notification interface {
	importance() int
}

type directMessage struct {
	senderUsername string
	messageContent string
	priorityLevel  int
	isUrgent       bool
}

func (d directMessage) importance() int {
	if d.isUrgent {
		return 50
	}

	return d.priorityLevel
}

type groupMessage struct {
	groupName      string
	messageContent string
	priorityLevel  int
}

func (g groupMessage) importance() int {
	return g.priorityLevel
}

type systemAlert struct {
	alertCode      string
	messageContent string
}

func (s systemAlert) importance() int {
	return 100
}

func processNotification(n notification) (string, int) {
	switch v := n.(type) {
	case directMessage:
		return v.senderUsername, v.importance()
	case groupMessage:
		return v.groupName, v.importance()
	case systemAlert:
		return v.alertCode, v.importance()
	default:
		return "", 0
	}
}

func main() {
	d := directMessage{"Lorena", "Hi", 30, false}
	g := groupMessage{"Friends", "Hi guys", 25}
	s := systemAlert{"205", "BE CAREFUL WITH THE RAIN!!"}

	_, imp0 := processNotification(d)
	fmt.Println(imp0)
	_, imp1 := processNotification(g)
	fmt.Println(imp1)
	_, imp2 := processNotification(s)
	fmt.Println(imp2)
}
