package day2_test

import (
	"fmt"
	"testing"

	"github.com/skycoop/advent-of-code/2026/day2"
	"github.com/stretchr/testify/assert"
)

func TestTravel(t *testing.T) {
	for _, tc := range []struct {
		current  rune
		next     rune
		expected int
	}{
		{'r', 'o', 1},
		{'o', 'b', 3},
		{'b', 'b', 6},
		{'b', 'v', 1},
		{'v', 'b', 5},
	} {
		t.Run(fmt.Sprintf("%c->%c", tc.current, tc.next), func(t *testing.T) {
			assert.Equal(t, tc.expected, day2.Travel(tc.current, tc.next))
		})
	}
}

func TestGetDistance(t *testing.T) {
	for _, tc := range []struct {
		program  string
		expected int
	}{
		{"roygbv", 11},
		{"vbgyor", 30},
		{"vvvvvv", 35},
	} {
		t.Run(tc.program, func(t *testing.T) {
			assert.Equal(t, tc.expected, day2.GetDistance(tc.program))
		})
	}
}

func TestMaximizeProgram(t *testing.T) {
	for _, tc := range []struct {
		program  string
		expected string
	}{
		{"rybryb", "rrbbyy"},
		{"vrvbvg", "rvvvbg"},
	} {
		t.Run(tc.program, func(t *testing.T) {
			assert.Equal(t, tc.expected, day2.MaximizeProgram(tc.program))
		})
	}
}

func TestGetMaxDistance(t *testing.T) {
	for _, tc := range []struct {
		program  string
		expected int
	}{
		{"rybryb", 32},
		{"vrvbvg", 33},
		{"groovyyoyo", 55},
		{"roygbvroygbvroygbv", 103},
	} {
		t.Run(tc.program, func(t *testing.T) {
			assert.Equal(t, tc.expected, day2.GetMaxDistance(tc.program))
		})
	}
}
