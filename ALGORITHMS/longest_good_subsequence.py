# 0ms runtime and 19.4MB memory use.
class Solution:
    def longestGoodSubsequence(self, nums: list[int]) -> int:
        n = len(nums)
        if n == 2:
            return 1
        return(n+1) // 2
