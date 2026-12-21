package day2

import "strings"

var waypoints = map[rune]int{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

func Travel(current rune, next rune) int {
	d := waypoints[next] - waypoints[current]
	if d == 0 {
		return 6
	} else if d < 0 {
		return 6 + d
	} else {
		return d
	}
}

func GetDistance(program string) int {
	current := 'r'
	d := 0
	for _, next := range program {
		d += Travel(current, next)
		current = next
	}
	return d
}

func ChooseMaxNext(current rune, counts map[rune]int) rune {
	var maxNext rune
	maxDistance := 0
	for next, _ := range counts {
		d := Travel(current, next)
		if d > maxDistance {
			maxNext = next
			maxDistance = d
		}
	}

	return maxNext
}

func MaximizeProgram(program string) string {
	counts := make(map[rune]int, 6)
	for _, r := range program {
		counts[r] += 1
	}

	current := 'r'
	var builder strings.Builder
	for {
		next := ChooseMaxNext(current, counts)
		count := counts[next]
		if _, err := builder.WriteString(strings.Repeat(string(next), count)); err != nil {
			panic(err)
		}
		delete(counts, next)
		if len(counts) == 0 {
			return builder.String()
		}
	}
}

func GetMaxDistance(program string) int {
	return GetDistance(MaximizeProgram(program))
}
