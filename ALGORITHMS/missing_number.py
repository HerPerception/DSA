class Solution:
    def missingNumber(self, nums: list[int]) -> int:
        numsArr = [0] * len(nums)
        for num in nums:
            if num == 0:
                continue 
            numsArr[num-1] = 1

        for i in range(len(numsArr)):
            if numsArr[i] == 0:
                return i + 1
        
        return 0