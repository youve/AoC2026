package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"sort"
	"strconv"
)

func processFile(f string) error {
	sampleFile, err := os.Open(f)
	if err != nil {
		return err
	}
	defer sampleFile.Close()
	counts := make(map[int]int)
	scanner := bufio.NewScanner(sampleFile)
	for scanner.Scan() {
		number, err := strconv.Atoi(scanner.Text())
		if err == nil {
			counts[number] = counts[number] + 1
		}
	}
	err = scanner.Err()
	fmt.Println("File:\t", f)
	solve(counts)
	return err
}

type counter struct {
	value int
	count int
}

func solve(counts map[int]int) {
	var seen []counter
	for value, count := range counts {
		seen = append(seen, counter{
			value: value,
			count: count,
		})
	}
	sort.Slice(seen, func(i, j int) bool {
		a := seen[i]
		b := seen[j]
		return a.count < b.count
	})
	last := len(seen) - 1
	fmt.Println("Part 1:\t", seen[0].value*seen[1].value*seen[2].value)
	fmt.Println("Part 2:\t", seen[last].value*seen[last-1].value*seen[last-2].value)
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "This program requires and input file to be useful")
		os.Exit(1)
	}
	err := processFile(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
}
