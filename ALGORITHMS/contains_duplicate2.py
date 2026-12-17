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


class Solution:
    def containsNearbyDuplicate(self, nums: list[int], k: int) -> bool:
        last_seen = {}
        for j, num in enumerate(nums):
            if num in last_seen and j - last_seen[num] <= k:
                return True
            last_seen[num] = j
        return False
