class Solution:
    def containsNearbyDuplicate(self, nums: list[int], k: int) -> bool:
        i = 0
        j = i+1
        while i < j and j < len(nums):
            if nums[i] == nums[j] and i - j <= k:
                return True
            i += 1
            j += 1
        return False
