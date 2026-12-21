package main

import (
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/skycoop/advent-of-code/2026/day2"
)

func main() {
	f, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatal(err)
	}

	program := strings.TrimSpace(string(f))

	fmt.Printf("Solution #1: %d\n", day2.GetDistance(program))
	fmt.Printf("Solution #2: %d\n", day2.GetMaxDistance(program))
}
