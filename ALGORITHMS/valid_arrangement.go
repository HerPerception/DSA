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


/*==========================================
Second implementation.
===========================================*/
func validArrangement(pairs [][]int) [][]int {
    graph := make(map[int][]int)
    inDeg := make(map[int]int)
    outDeg := make(map[int]int)

    for _, p := range pairs {
        u, v := p[0], p[1]
        graph[u] = append(graph[u], v)
        outDeg[u]++
        inDeg[v]++
        if _, ok := graph[v]; !ok {
            graph[v] = []int{}
        }
        if _, ok := outDeg[v]; !ok {
            outDeg[v] = 0
        }
        if _, ok := inDeg[u]; !ok {
            inDeg[u] = 0
        }
    }

    // Start node: out - in == 1, else pairs[0][0]
    start := pairs[0][0]
    for node, out := range outDeg {
        if out-inDeg[node] == 1 {
            start = node
            break
        }
    }

    // Hierholzer with stack for backtracking
    stack := []int{start}
    path := []int{}

    for len(stack) > 0 {
        node := stack[len(stack)-1]
        if len(graph[node]) > 0 {
            nxt := graph[node][len(graph[node])-1]
            graph[node] = graph[node][:len(graph[node])-1]
            stack = append(stack, nxt)
        } else {
            path = append(path, stack[len(stack)-1])
            stack = stack[:len(stack)-1]
        }
    }

    // Reverse path
    for i, j := 0, len(path)-1; i < j; i, j = i+1, j-1 {
        path[i], path[j] = path[j], path[i]
    }

    result := make([][]int, 0, len(pairs))
    for i := 0; i < len(path)-1; i++ {
        result = append(result, []int{path[i], path[i+1]})
    }

    return result
}