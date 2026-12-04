package day1

import (
	"cmp"
	"maps"
	"slices"
)

func CountIDS(ids []int) map[int]int {
	counts := make(map[int]int)
	for _, id := range ids {
		counts[id] += 1
	}
	return counts
}

func GetTopIDs(ids []int, n int, asc bool) []int {
	counts := CountIDS(ids)
	sortedIDs := slices.Collect(maps.Keys(counts))
	slices.SortFunc(sortedIDs, func(a, b int) int {
		if asc {
			return cmp.Compare(counts[b], counts[a])
		} else {
			return cmp.Compare(counts[a], counts[b])
		}
	})
	return sortedIDs[:n]
}

func GetSolution1(ids []int) int {
	topIDs := GetTopIDs(ids, 3, true)
	return topIDs[0] * topIDs[1] * topIDs[2]
}

func GetSolution2(ids []int) int {
	topIDs := GetTopIDs(ids, 3, false)
	return topIDs[0] * topIDs[1] * topIDs[2]
}
