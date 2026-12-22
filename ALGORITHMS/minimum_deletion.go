package main

import "sort"

// My logic. 1ms runtime and 4.76MB memory use.
func minDeletion(s string, k int) int {
	distinctSlice := make([]int, 26)
	count := 0

	for _, ch := range s {
		idx := int(ch - 'a')
		if distinctSlice[idx] > 0 {
			distinctSlice[idx]++
		} else {
			count++
			distinctSlice[idx]++
		}
	}

	if count <= k {
		return 0
	}

	sort.Ints(distinctSlice)
	deletions := 0
	extra := count - k

	for _, freq := range distinctSlice {
		if freq > 0 && extra > 0 {
			deletions += freq
			extra--
		}
	}

	return deletions
}
