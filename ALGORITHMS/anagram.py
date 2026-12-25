# Using preallocated list.
class Solution:
    def isAnagram(self, s: str, t: str) -> bool:
        if len(s) != len(t):
            return False 
        str_list = [0]*26
        for i in range (len(s)):
            idx = int(ord(s[i]) - ord('a'))
            str_list[idx] += 1

        for i in range (len(t)):
            indx = int(ord(t[i]) - ord('a'))
            if str_list[indx] <= 0:
                return False
            str_list[indx] -= 1 

        return True