
# First implementation. Did not pass all the test cases.
class Solution:
    def isPrefixString(self, s: str, words: list[str]) -> bool:
        word = ''.join(words)

        if len(s) > len(word):
            return False

        for i in range(len(s)):
            if s[i] != word[i]:
                return False

        return True

# Second implementation. AI assisted. Passed all test cases.
class Solution:
    def isPrefixString(self, s: str, words: list[str]) -> bool:
        prefix = ""
        for word in words:
            prefix += word
            if prefix == s:
                return True
            if len(prefix) > len(s):
                return False
        return False