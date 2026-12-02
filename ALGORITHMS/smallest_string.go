package main


// First implementation.
func smallestStringWithSwaps(s string, pairs [][]int) string {
    n := len(s)
    parent := make([]int, n)
    for i := range parent {
        parent[i] = i
    }

    var find func(x int) int
    find = func(x int) int {
        if parent[x] != x {
            parent[x] = find(parent[x])
        }
        return parent[x]
    }

    union := func(x, y int) {
        rx, ry := find(x), find(y)
        if rx != ry {
            parent[rx] = ry
        }
    }

    for _, p := range pairs {
        union(p[0], p[1])
    }

    // group indices by root
    groups := make(map[int][]int)
    for i := 0; i < n; i++ {
        root := find(i)
        groups[root] = append(groups[root], i)
    }

    res := []byte(s)
    for _, indices := range groups {
        sort.Ints(indices)
        chars := make([]byte, len(indices))
        for i, idx := range indices {
            chars[i] = s[idx]
        }
        sort.Slice(chars, func(i, j int) bool { return chars[i] < chars[j] })
        for i, idx := range indices {
            res[idx] = chars[i]
        }
    }

    return string(res)
}