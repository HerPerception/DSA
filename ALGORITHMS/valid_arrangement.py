#=============================================
# First implementation. Did not pass all the test cases. Logic is mine but implementation was AI assisted.
#=============================================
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


#==============================================
Second implementation. AI assisted.
#=============================================
class Solution:
    def validArrangement(self, pairs: list[list[int]]) -> list[list[int]]:
        graph = {}
        in_deg = {}
        out_deg = {}

        for u, v in pairs:
            if u not in graph:
                graph[u] = []
            graph[u].append(v)
            out_deg[u] = out_deg.get(u, 0) + 1
            in_deg[v] = in_deg.get(v, 0) + 1
            if v not in graph:
                graph[v] = []
            if v not in out_deg:
                out_deg[v] = 0
            if u not in in_deg:
                in_deg[u] = 0

        # Start node: out - in == 1, else pairs[0][0]
        start = pairs[0][0]
        for node in out_deg:
            if out_deg[node] - in_deg.get(node, 0) == 1:
                start = node
                break

        # Your loop idea, but with stack for backtracking
        stack = [start]
        path = []

        while stack:
            node = stack[-1]
            if graph[node]:
                nxt = graph[node].pop()
                stack.append(nxt)
            else:
                path.append(stack.pop())

        path.reverse()

        result = []
        for i in range(len(path) - 1):
            result.append([path[i], path[i+1]])

        return result