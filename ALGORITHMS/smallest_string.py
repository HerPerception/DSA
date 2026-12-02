from collections import defaultdict

def smallestStringWithSwaps(s: str, pairs: list[list[int]]) -> str:
    n = len(s)
    parent = list(range(n))

    def find(x):
        while parent[x] != x:
            parent[x] = parent[parent[x]]
            x = parent[x]
        return x

    def union(x, y):
        rx, ry = find(x), find(y)
        if rx != ry:
            parent[rx] = ry

    for a, b in pairs:
        union(a, b)

    # group indices by root
    groups = defaultdict(list)
    for i in range(n):
        groups[find(i)].append(i)

    res = list(s)
    for indices in groups.values():
        # sort positions, sort chars in those positions
        indices.sort()
        chars = sorted(s[i] for i in indices)
        for pos, ch in zip(indices, chars):
            res[pos] = ch

    return "".join(res)