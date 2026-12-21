package main 

func possiblyEquals(s1 string, s2 string) bool {
    n, m := len(s1), len(s2)
    // memo for failed states: (i, j, diff)
    failed := make(map[[3]int]bool)

    var dfs func(i, j, diff int) bool
    dfs = func(i, j, diff int) bool {
        // prune: diff can never be caught up if it's too large
        // max remaining decode is limited, 1000 is safe for constraints
        if diff > 1000 || diff < -1000 {
            return false
        }

        if i == n && j == m {
            return diff == 0
        }

        key := [3]int{i, j, diff}
        if failed[key] {
            return false
        }

        res := false

        // 1. s1 is at a digit -> try all splits (1, 2, 3 digits)
        // This makes s1 go ahead: diff + num
        if i < n && s1[i] >= '0' && s1[i] <= '9' {
            num := 0
            for k := 0; k < 3 && i+k < n && s1[i+k] >= '0' && s1[i+k] <= '9'; k++ {
                num = num*10 + int(s1[i+k]-'0')
                if dfs(i+k+1, j, diff+num) {
                    res = true
                    break
                }
            }
            if res {
                return true
            }
        }

        // 2. s2 is at a digit -> try all splits
        // This makes s2 go ahead: diff - num
        if j < m && s2[j] >= '0' && s2[j] <= '9' {
            num := 0
            for k := 0; k < 3 && j+k < m && s2[j+k] >= '0' && s2[j+k] <= '9'; k++ {
                num = num*10 + int(s2[j+k]-'0')
                if dfs(i, j+k+1, diff-num) {
                    res = true
                    break
                }
            }
            if res {
                return true
            }
        }

        // 3. s1 is behind (diff < 0), s1 has a letter to consume
        // It catches up by 1: diff + 1
        // Any letter works because s2 skipped it with a number
        if diff < 0 && i < n && s1[i] >= 'a' && s1[i] <= 'z' {
            if dfs(i+1, j, diff+1) {
                return true
            }
        }

        // 4. s2 is behind (diff > 0), s2 has a letter to consume
        if diff > 0 && j < m && s2[j] >= 'a' && s2[j] <= 'z' {
            if dfs(i, j+1, diff-1) {
                return true
            }
        }

        // 5. Even (diff == 0), both at letters -> must match
        if diff == 0 && i < n && j < m &&
            s1[i] >= 'a' && s1[i] <= 'z' &&
            s2[j] >= 'a' && s2[j] <= 'z' {
            if s1[i] == s2[j] {
                if dfs(i+1, j+1, 0) {
                    return true
                }
            }
        }

        failed[key] = true
        return false
    }

    return dfs(0, 0, 0)
}