# First implementation. Did not pass all the test cases. My own implementation.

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


# Second implementation. passed all test cases. AI assisted.

class Solution:
    def moveZeroes(self, nums: list[int]) -> None:
        """
        Do not return anything, modify nums in-place instead.
        """
        insert_pos = 0

        for num in nums:
            if num != 0:
                nums[insert_pos] = num
                insert_pos += 1

        for i in range(insert_pos, len(nums)):
            nums[i] = 0
        