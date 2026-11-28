package main

// First implementation. Did not pass all the test cases.
func plusOne(digits []int) []int {
    if digits[len(digits)-1] == 9 {
        if len(digits) == 1 {
            digits = []int{1, 0}
        } else {
        digits[len(digits)-2] += 1
        digits[len(digits)-1] = 0
        }
        
    } else {
        digits[len(digits)-1] += 1
    }
    return digits
}
