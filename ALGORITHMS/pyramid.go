package main 

func countPyramids(grid [][]int) int {
    m := len(grid)
    n := len(grid[0])
    ans := 0

    // pyramids: bottom-up
    next := make([]int, n)
    curr := make([]int, n)

    for i := m - 1; i >= 0; i-- {
        for j := 0; j < n; j++ {
            if grid[i][j] == 0 {
                curr[j] = 0
                continue
            }
            if i == m-1 || j == 0 || j == n-1 {
                curr[j] = 1
            } else {
                best := next[j]
                if next[j-1] < best {
                    best = next[j-1]
                }
                if next[j+1] < best {
                    best = next[j+1]
                }
                curr[j] = 1 + best
            }
            if curr[j] > 1 {
                ans += curr[j] - 1
            }
        }
        next, curr = curr, next
    }

    // inverse pyramids: top-down
    prev := make([]int, n)
    curr2 := make([]int, n)
    for i := 0; i < m; i++ {
        for j := 0; j < n; j++ {
            if grid[i][j] == 0 {
                curr2[j] = 0
                continue
            }
            if i == 0 || j == 0 || j == n-1 {
                curr2[j] = 1
            } else {
                best := prev[j]
                if prev[j-1] < best {
                    best = prev[j-1]
                }
                if prev[j+1] < best {
                    best = prev[j+1]
                }
                curr2[j] = 1 + best
            }
            if curr2[j] > 1 {
                ans += curr2[j] - 1
            }
        }
        prev, curr2 = curr2, prev
    }

    return ans
}