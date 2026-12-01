package main

// First implementation. Did not pass all the test cases.
func nthUglyNumber(n int, a int, b int, c int) int {
    maxNum := 100000000000
    count := 0
    for i := 1; i <= maxNum; i++{
        if i%a == 0 || i%b == 0 || i%c == 0 {
            count++
        }
        if count == n {
            return i
        }
    }
    return 0
}


// Second implementation. 0ms runtime and 4.66MB memory use.
func nthUglyNumber(n int, a int, b int, c int) int {
    gcd := func(x, y int) int {
        for y != 0 {
            x, y = y, x%y
        }
        return x
    }
    lcm := func(x, y int) int {
        return x / gcd(x, y) * y
    }

    ab := lcm(a, b)
    ac := lcm(a, c)
    bc := lcm(b, c)
    abc := lcm(ab, c)

    // count how many numbers <= mid are divisible by a, b, or c
    count := func(mid int) int {
        return mid/a + mid/b + mid/c - mid/ab - mid/ac - mid/bc + mid/abc
    }

    lo, hi := 1, n*min(a, min(b, c))
    for lo < hi {
        mid := lo + (hi-lo)/2
        if count(mid) < n {
            lo = mid + 1
        } else {
            hi = mid
        }
    }
    return lo
}

func min(x, y int) int {
    if x < y {
        return x
    }
    return y
}
