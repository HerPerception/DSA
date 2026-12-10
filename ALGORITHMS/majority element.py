package main 

func majorityElement(nums []int) int {
    numMap := make(map[int]int)
    for _, num := range nums {
        numMap[num]++
    }

    maxCount := 0
    result := nums[0]
    for num, count := range numMap {
        if count > maxCount {
            maxCount = count
            result = num
        }
    }
    return result
}