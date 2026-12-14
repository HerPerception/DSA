package main 

func moveZeroes(nums []int)  {
    j := 0
    for j < len(nums) {
        for i := 0; i < len(nums)-1; i++{
            if nums[i] == 0 && nums[i+1] != 0 {
                temp := nums[i+1]
                nums[i+1] = nums[i]
                nums[i] = temp
            }
        }
        j++
    }
}