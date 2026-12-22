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



/*=====================================================================================================
AI assisted. 2ms runtime and 4.63MB memory use.
=======================================================================================================*/
package main

import "sort"

func minDeletion(s string, k int) int {
	freq := make([]int, 26)
	distinctCount := 0

	// 1. Count frequencies and distinct characters
	for _, ch := range s {
		idx := int(ch - 'a')
		if freq[idx] == 0 {
			distinctCount++
		}
		freq[idx]++
	}

	// 2. If we are already within the limit, 0 deletions are needed
	if distinctCount <= k {
		return 0
	}

	// 3. Sort frequencies in ascending order so smallest counts come first
	sort.Ints(freq)

	deletions := 0
	toRemove := distinctCount - k

	// 4. Delete all occurrences of the least frequent characters
	for _, f := range freq {
		if f > 0 {
			deletions += f
			toRemove--
			if toRemove == 0 {
				break
			}
		}
	}

	return deletions
}
