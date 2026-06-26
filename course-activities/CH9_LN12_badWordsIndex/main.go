package main

func isBadWord(word string, badWords []string) bool {
	for _, badWord := range badWords {
		if badWord == word {
			return true
		}
	}
	return false
}
func indexOfFirstBadWord(msg []string, badWords []string) int {
	for msgIndex, word := range msg {
		if isBadWord(word, badWords) {
			return msgIndex
		}
	}
	return -1
}

func main() {
	sliceOfBadWords := []string{"fuck", "bitch", "ass", "shit"}
	singleMessageSlice := []string{"anyone", "who", "does", "not", "like", "Go", "is", "shit"}

	println(indexOfFirstBadWord(singleMessageSlice, sliceOfBadWords))
}
