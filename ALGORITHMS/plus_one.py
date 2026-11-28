# 0ms runtime and 19.20MB memory use.
class Solution:
    def plusOne(self, digits: list[int]) -> list[int]:
        for i in range(len(digits)-1, -1, -1):
            if digits[i] < 9:
                digits[i] += 1
                return digits
            else:
                digits[i] = 0
  
        newDigits = ([1] + [0] * len(digits))
        newDigits[0] = 1
        return newDigits
