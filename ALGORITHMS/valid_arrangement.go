package main

/*===========================================
First implementation. Originally implemented in Python.
============================================*/
func validArrangement(pairs [][]int) [][]int {
    result := [][]int{}
    used := make([]bool, len(pairs))

    // Find starting pair: its start never appears as an end
    // Keep your logic: if none, just use pairs[0]
    ends := make(map[int]bool)
    for _, p := range pairs {
        ends[p[1]] = true
    }

    startIdx := 0
    for idx := range pairs {
        cur := pairs[idx][0]
        if !ends[cur] {
            startIdx = idx
            break
        }
    }

    result = append(result, pairs[startIdx])
    used[startIdx] = true

    // YOUR LOGIC: keep chaining
    // For current last pair, find next pair whose start == last end
    for range len(pairs) - 1 {
        cur := result[len(result)-1][1] // last_val of last pair in result
        for i := range pairs {
            if !used[i] && pairs[i][0] == cur {
                result = append(result, pairs[i])
                used[i] = true
                break
            }
        }
    }

    return result
}