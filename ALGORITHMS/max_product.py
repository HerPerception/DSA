#===============================================================================================================
# First implementation. 43ms runtime and 31.66MB memory use.
#===============================================================================================================
class Solution:
    def maxProduct(self, nums: List[int]) -> int:
        max1, max2 = 0, 0
        for num in nums:
            if abs(num) > max1:
                max2 = max1
                max1 = abs(num)
            elif abs(num) > max2:
                max2 = abs(num)
        
        return max1 * max2 * 100000
