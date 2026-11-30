package main

// First implementation. 0ms runtime and 5.54MB memory use
func climbStairs(n int) int {
    if n <= 2{
        return n
    }

    stepOne := 1
    stepTwo := 2
    for i := 3; i <= n; i++ {
        current := stepOne + stepTwo
        stepOne = stepTwo
        stepTwo = current
    }
    return stepTwo

}
