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

func GetTopIDs(ids []int, n int) []int {
	counts := CountIDS(ids)
	sortedIDs := slices.Collect(maps.Keys(counts))
	slices.SortFunc(sortedIDs, func(a, b int) int {
		return cmp.Compare(counts[b], counts[a])
	})
	return sortedIDs[:n]
}

func GetSolution(ids []int) int {
	topIDs := GetTopIDs(ids, 3)
	return topIDs[0] * topIDs[1] * topIDs[2]
}
