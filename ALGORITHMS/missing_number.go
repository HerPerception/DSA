package main 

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