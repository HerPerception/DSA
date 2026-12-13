# 0ms runtime and 18.90MB memory use.
class Solution:
    def replaceDigits(self, s: str) -> str:
        strs = ""
        for i in range(1, len(s)):
            if i%2 != 0:
                num = int(s[i])
                val = ord(s[i-1]) + num
                strs += chr(val)
            else:
                strs += s[i]
            
        return s[0] + strs
