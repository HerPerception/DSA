# 6ms runtime and 19.64MB memory use.
class Solution:
    def secondHighest(self, s: str) -> int:
        first, second = -1, -1
        for ch in s:
            if ord(ch) >= ord('0') and ord(ch) <= ord('9'):
                val = int(ord(ch) - ord('0'))
                if val > first:
                    second = first
                    first = val
                elif val < first and val > second:
                    second = val

        return second
