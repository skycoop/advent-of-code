package day1_test

import (
	"testing"

	"github.com/skycoop/advent-of-code/2026/day1"
	"github.com/stretchr/testify/assert"
)

var ExampleIDs = []int{57, 57, 55, 57, 76, 78, 57, 45, 43, 78, 43, 76, 43, 78, 57, 45, 57, 76, 43, 43, 76}

func TestGetTopIDsAsc(t *testing.T) {
	assert.ElementsMatch(t, []int{76, 57, 43}, day1.GetTopIDs(ExampleIDs, 3, true))
}

func TestGetTopIDsDesc(t *testing.T) {
	assert.ElementsMatch(t, []int{45, 78, 55}, day1.GetTopIDs(ExampleIDs, 3, false))
}

func TestGetSolution1(t *testing.T) {
	assert.Equal(t, 186276, day1.GetSolution1(ExampleIDs))
}

func TestGetSolution2(t *testing.T) {
	assert.Equal(t, 193050, day1.GetSolution2(ExampleIDs))
}
