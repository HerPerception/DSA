# First implementation. 55ms runtime and 53.1MB memory use.
class Solution:
    def findCenter(self, edges: list[list[int]]) -> int:
        graph_map = {}
        for arr in edges:
            for num in arr:
                graph_map[num] = graph_map.get(num, 0) + 1
            
        for key, val in graph_map.items():
            if val == len(edges):
                return key
        
        return 0

# Second implementation. 0ms runtime and 43.6MB memory use.
class Solution:
    def findCenter(self, edges: list[list[int]]) -> int:
        if edges[0][0] == edges[1][0] or edges[0][0] == edges[1][1]:
            return edges[0][0]
        
        return edges[0][1]
