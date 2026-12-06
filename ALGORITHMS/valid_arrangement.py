# First implementation. Did not pass all the test cases. Logic is mine but implementation was AI assisted.
class Solution:
    def validArrangement(self, pairs: list[list[int]]) -> list[list[int]]:
        result = []
        used = [False] * len(pairs)

        # Find starting pair: its start never appears as an end
        # Keep your logic: if none, just use pairs[0]
        ends = set(v for u, v in pairs)
        start_idx = 0
        for idx in range(len(pairs)):
            cur = pairs[idx][0]
            if cur not in ends:
                start_idx = idx
                break

        result.append(pairs[start_idx])
        used[start_idx] = True

        # YOUR LOGIC: keep chaining
        # For current last pair, find next pair whose start == last end
        for _ in range(len(pairs) - 1):
            cur = result[-1][-1]  # last_val of last pair in result
            for i in range(len(pairs)):
                if not used[i] and pairs[i][0] == cur:
                    result.append(pairs[i])
                    used[i] = True
                    break

        return result