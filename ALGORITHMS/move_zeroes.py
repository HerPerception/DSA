# First implementation. Did not pass all the test cases.

class Solution:
    def moveZeroes(self, nums: list[int]) -> None:
        """
        Do not return anything, modify nums in-place instead.
        """
        j = 0
        while j < len(nums):
            for i in range (len(nums)-1):
                if nums[i] == 0 and nums[i+1] != 0:
                    temp = nums[i+1]
                    nums[i+1] = nums[i]
                    nums[i] = temp
        
            j += 1
        