package main

// First implementation. My logic. Exceeds time limit.
func bulbSwitch(n int) int {
    bulbSlice := make([]bool, n)
    for i := 1; i <= n; i++ {
        for j := i; j <= n; j+=i {
            if j%i == 0 {
                bulbSlice[j-1] = !bulbSlice[j-1]
            }
        }
    }
    count := 0
    for _, val := range bulbSlice {
        if val {
            count++
        }
    }
   return count 
}
