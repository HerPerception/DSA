First implementation. Did not pass all test cases.
class Solution:
    def appealSum(self, s: str) -> int:
        total = 0
        for i in range(len(s)):
            seen = [0] * 26
            distinct = 0
            for j in range(i, len(s)):
                idx = ord(s[j]) - ord('a')
                if seen[idx] == 0:
                    distinct += 1
                    seen[idx] = 1
                total += distinct
        return total
