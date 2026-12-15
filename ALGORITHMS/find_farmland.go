class Solution:
    def findFarmland(self, land: list[list[int]]) -> list[list[int]]:
        m, n = len(land), len(land[0])
        ans = []

        for i in range(m):
            for j in range(n):
                if land[i][j] == 0:
                    continue
                # not top-left? skip - it's inside a group we already found
                if i > 0 and land[i-1][j] == 1:
                    continue
                if j > 0 and land[i][j-1] == 1:
                    continue

                # top-left found
                r1, c1 = i, j
                r2, c2 = i, j

                # expand down
                while r2 + 1 < m and land[r2+1][j] == 1:
                    r2 += 1
                # expand right
                while c2 + 1 < n and land[i][c2+1] == 1:
                    c2 += 1

                ans.append([r1, c1, r2, c2])

        return ans