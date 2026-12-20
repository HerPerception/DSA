class Solution:
    def subArrayRanges(self, nums: list[int]) -> int:
        total = 0
        n = len(nums)

        for i in range(n):
            cur_min = nums[i]
            cur_max = nums[i]

            for j in range(i, n):
                cur_min = min(cur_min, nums[j])
                cur_max = max(cur_max, nums[j])
                total += cur_max - cur_min

        return total