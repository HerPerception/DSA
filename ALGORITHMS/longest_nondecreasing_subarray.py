# First implementation. Did not pass all the test cases.
class Solution:
    def longestSubarray(self, nums: List[int]) -> int:
        max_len = 0
        longest_sub = [nums[0]]
        replaced = False
        for i in range(1, len(nums)):
            if nums[i] >= longest_sub[-1]:
               longest_sub.append(nums[i]) 
            elif replaced is False and nums[i] < longest_sub[-1]:
                longest_sub.append(longest_sub[-1])
                replaced = True
            else:
                if max_len < len(longest_sub):
                    max_len = len(longest_sub)
                longest_sub = []
        
        n = len(longest_sub)
        return max(n, max_len)
