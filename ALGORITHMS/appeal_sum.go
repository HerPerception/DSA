package main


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