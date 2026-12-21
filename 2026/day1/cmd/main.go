package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/skycoop/advent-of-code/2026/day1"
)

func main() {
	f, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()

	ids := make([]int, 0)
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		id, err := strconv.Atoi(line)
		if err != nil {
			log.Fatal(err)
		}
		ids = append(ids, id)
	}

	fmt.Printf("Solution #1: %d\n", day1.GetSolution1(ids))
	fmt.Printf("Solution #2: %d\n", day1.GetSolution2(ids))
}
