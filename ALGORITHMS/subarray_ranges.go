package main

func subArrayRanges(nums []int) int {
    total := 0
    n := len(nums)

    for i := 0; i < n; i++ {
        curMin := nums[i]
        curMax := nums[i]

        for j := i; j < n; j++ {
            if nums[j] < curMin {
                curMin = nums[j]
            }
            if nums[j] > curMax {
                curMax = nums[j]
            }
            total += curMax - curMin
        }
    }

    return total
}