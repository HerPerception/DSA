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