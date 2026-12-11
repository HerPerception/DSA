package main

package main

func canMakeSubsequence(s string, t string) bool {
	n, m := len(s), len(t)
	if n > m {
		return false
	}
	if n == 1 {
		return true
	}

	// pref[i]: earliest index in t where s[0..i] finishes matching
	pref := make([]int, n)
	for i := range pref {
		pref[i] = m
	}

	j := 0
	for i := 0; i < n; i++ {
		for j < m && t[j] != s[i] {
			j++
		}
		if j < m {
			pref[i] = j
			j++
		} else {
			break
		}
	}

	// Already a subsequence without any replacement
	if pref[n-1] < m {
		return true
	}

	// suff[i]: latest index in t where s[i..n-1] starts matching
	suff := make([]int, n)
	for i := range suff {
		suff[i] = -1
	}

	j = m - 1
	for i := n - 1; i >= 0; i-- {
		for j >= 0 && t[j] != s[i] {
			j--
		}
		if j >= 0 {
			suff[i] = j
			j--
		} else {
			break
		}
	}

	// Check replacing s[0] or s[n-1]
	if suff[1] >= 1 || pref[n-2] <= m-2 {
		return true
	}

	// Check replacing any middle character s[i]
	for i := 1; i < n-1; i++ {
		if pref[i-1]+1 < suff[i+1] {
			return true
		}
	}

	return false
}
