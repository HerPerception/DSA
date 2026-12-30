# My logic. 3ms runtime and 19.01MB memory use.
class Solution:
    def kthDistinct(self, arr: list[str], k: int) -> str:
        stringMap = {}
        for strs in arr:
            stringMap[strs] = stringMap.get(strs, 0) + 1
        
        count = 0
        for  strin in arr:
            if stringMap[strin] == 1:
                count += 1
                if count == k:
                    return strin
               
        return ""  
