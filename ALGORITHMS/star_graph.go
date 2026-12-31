package main

// Frst implementation. My logic. 31ms runtime and 21.4MB memory use.
func findCenter(edges [][]int) int {
    graphMap := make(map[int]int)
    for _, arr := range edges {
        for _, num := range arr {
            graphMap[num]++
        }
    }
    for key, val :=  range graphMap {
        if val == len(edges) {
            return key
        }
    }
    return 0
}

// Second implementation. 0ms runtime and 20MB meomory use.
func findCenter(edges [][]int) int {
    if edges[0][0] == edges[1][0] || edges[0][0] == edges[1][1] {
        return edges[0][0]
    }
    return edges[0][1]
}
