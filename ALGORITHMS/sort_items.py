from collections import deque, defaultdict

class Solution:
    def sortItems(self, n: int, m: int, group: list[int], beforeItems: list[list[int]]) -> list[int]:
        # 1. Give every -1 item its own group
        group = group[:]
        next_group = m
        for i in range(n):
            if group[i] == -1:
                group[i] = next_group
                next_group += 1
        total_groups = next_group

        # 2. Build item graph + group graph
        item_graph = defaultdict(list)
        item_indegree = [0] * n

        group_graph = defaultdict(list)
        group_indegree = [0] * total_groups

        for i in range(n):
            for before in beforeItems[i]:
                # before -> i
                item_graph[before].append(i)
                item_indegree[i] += 1

                # if different groups, group dependency
                gb, gi = group[before], group[i]
                if gb != gi:
                    group_graph[gb].append(gi)
                    group_indegree[gi] += 1

        # 3. Topological sort helper (Kahn's)
        def topo_sort(graph, indegree, total):
            q = deque([i for i in range(total) if indegree[i] == 0])
            res = []
            indeg = indegree[:]  # copy
            while q:
                u = q.popleft()
                res.append(u)
                for v in graph[u]:
                    indeg[v] -= 1
                    if indeg[v] == 0:
                        q.append(v)
            return res if len(res) == total else []

        item_order = topo_sort(item_graph, item_indegree, n)
        group_order = topo_sort(group_graph, group_indegree, total_groups)

        if not item_order or not group_order:
            return []

        # 4. Group sorted items, then output in group order
        items_in_group = defaultdict(list)
        for item in item_order:
            items_in_group[group[item]].append(item)

        ans = []
        for g in group_order:
            ans.extend(items_in_group[g])

        return ans