BAD_VERSION = 4
# The isBadVersion API is already defined for you.
def isBadVersion(version: int) -> bool:
    return version >= BAD_VERSION
  
# 44ms runtime and 19.04MB memory use.
class Solution:
    def firstBadVersion(self, n: int) -> int:
        left, right = 1, n
        while left < right:
            mid = (left+right)//2
            bad_version = isBadVersion(mid)
            if not bad_version:
                left = mid + 1
            elif bad_version:
                right = mid

        return left
            
