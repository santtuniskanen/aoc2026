package main

import (
	"bufio"
	"fmt"
	"os"
)

// Input list has 1999 lines. Each number is a line.
// the list could be read line by line, as the simplest option.
// then the occurences are added into another data structure.
// Maybe a map with [int]int, where the key is the ID in the list,
// and value is the number of times it appears.

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		fmt.Printf("failed to open file; %s", err)
	}
	defer file.Close()
	mapOfIDs := make(map[string]int)

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		val, ok := mapOfIDs[scanner.Text()]
		if ok {
			mapOfIDs[scanner.Text()] = val + 1
		} else {
			mapOfIDs[scanner.Text()] = 0
		}
	}

	fmt.Println(mapOfIDs)
}
