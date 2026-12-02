package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"sort"
	"strconv"
)

// Input list has 1999 lines. Each number is a line.
// the list could be read line by line, as the simplest option.
// then the occurences are added into another data structure.
// Maybe a map with [int]int, where the key is the ID in the list,
// and value is the number of times it appears.

// initially everything is kept in main, only clean up once it grows
// too large or at the end.

// got this from stackoverflow
type kv struct {
	Key   string
	Value int
}

func main() {
	// define flags just so we can get answer for part 1 and 2
	// easily
	most := flag.Bool("most", false, "most common ids")
	least := flag.Bool("least", false, "least common ids")
	flag.Parse()

	file, err := os.Open("input.txt")
	if err != nil {
		fmt.Printf("failed to open file; %s", err)
	}
	defer file.Close()
	mapOfIDs := make(map[string]int)

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		// go through the map each iteration
		// if the ID doesn't exist in the map,
		// add it and give it a value of one.
		//
		// if it does exist, increment the value
		// by one.
		val, ok := mapOfIDs[scanner.Text()]
		if ok {
			mapOfIDs[scanner.Text()] = val + 1
		} else {
			mapOfIDs[scanner.Text()] = 1
		}
	}
	// when the file is read, the map should be
	// sorted somehow.
	var ss []kv
	for k, v := range mapOfIDs {
		ss = append(ss, kv{k, v})
	}

	sort.Slice(ss, func(i, j int) bool {
		return ss[i].Value > ss[j].Value
	})

	// when the results are sorted, multiple
	// the IDs together
	lenSlice := len(ss)

	if *most {
		one, _ := strconv.Atoi(ss[0].Key)
		two, _ := strconv.Atoi(ss[1].Key)
		three, _ := strconv.Atoi(ss[2].Key)

		fmt.Println(one * two * three)
	}

	if *least {
		one, _ := strconv.Atoi(ss[lenSlice-1].Key)
		two, _ := strconv.Atoi(ss[lenSlice-2].Key)
		three, _ := strconv.Atoi(ss[lenSlice-3].Key)

		fmt.Println(one * two * three)
	}

}
