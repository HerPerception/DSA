package main 

// First implementation using a preallocated slice of integers. 0ms runtime and 8.9MB memory use.
func missingNumber(nums []int) int {
    numsArr := make([]int, len(nums))
    for _, num := range nums {
        if num == 0 {
            continue 
        }
        numsArr[num-1] = 1
    }
    for i := range numsArr {
        if numsArr[i] == 0 {
            return i + 1
        }
    }
    return 0
}


// Second implementation using a bool map. 10s runtime and 9.2MB memory use.
func missingNumber(nums []int) int {
    numsMap := make(map[int]bool)
    for _, num := range nums {
        if num == 0 {
            continue 
        }
        numsMap[num] = true
    }
    for i := 1; i <= len(nums); i++ {
        if !numsMap[i] {
            return i
        }
    }
    return 0
}

/*=============================================
First implementation using a preallocated slice seemed more efficient. I would research more on why this is so.
=============================================*/