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

// Second implementation. 0ms runtime and 4.76MB memory use.
func plusOne(digits []int) []int {
    for i := len(digits)-1; i >= 0; i-- {
        if digits[i] < 9 {
            digits[i] += 1
            return digits
        } else {
            digits[i] = 0
        }
    }  
    newDigits := make([]int, len(digits)+1)
    newDigits[0] = 1
    return newDigits
}
