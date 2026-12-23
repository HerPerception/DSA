package main

// First implementation.
func appealSum(s string) int64 {
    var total int64 = 0
    var cur int64 = 0
    last := [26]int{}
    for i := range last {
        last[i] = -1
    }

    for i := 0; i < len(s); i++ {
        idx := s[i] - 'a'
        cur += int64(i) - int64(last[idx])
        total += cur
        last[idx] = i
    }
    return total
}


// Second implementation.
func appealSum(s string) int64 {
    var total int64 = 0
    n := len(s)
    for i := 0; i < n; i++ {
        seen := [26]bool{}
        distinct := 0
        for j := i; j < n; j++ {
            idx := s[j] - 'a'
            if !seen[idx] {
                distinct++
                seen[idx] = true
            }
            total += int64(distinct)
        }
    }
    return total
}