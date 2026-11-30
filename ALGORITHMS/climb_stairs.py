# 0ms runtime and 19.03MB memory use.
class Solution:
    def climbStairs(self, n: int) -> int:
        if n <= 2:
            return n
        

        stepOne = 1
        stepTwo = 2
        for i in range(3, n+1):
            current = stepOne + stepTwo
            stepOne = stepTwo
            stepTwo = current
        
        return stepTwo

