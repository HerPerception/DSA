class Solution:
    def toLowerCase(self, s: str) -> str:
        str = ""
        for ch in s:
            if 'A' <= ch <= 'Z':
                str += chr(ord(ch)+32)
            else:
                str += ch
        return str