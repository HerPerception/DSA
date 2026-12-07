class Solution:
    def minimumBuckets(self, hamsters: str) -> int:
        n = len(hamsters)
        buckets = 0
        # track where we placed buckets
        placed = [False] * n

        for i in range(n):
            if hamsters[i] == 'H':
                # already fed by left bucket?
                if i > 0 and placed[i-1]:
                    continue
                # try right
                if i + 1 < n and hamsters[i+1] == '.':
                    placed[i+1] = True
                    buckets += 1
                # else try left
                elif i - 1 >= 0 and hamsters[i-1] == '.':
                    placed[i-1] = True
                    buckets += 1
                else:
                    return -1
        return buckets