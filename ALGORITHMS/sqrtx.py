# 3ms runtime and 19.11MB memory use.
class Solution:
    def mySqrt(self, x: int) -> int:
        if x <= 0:
            return 0

        guess = x
        while guess*guess > x:
            guess = (guess + x//guess) // 2

        return guess

# 0ms runtime and 19.34MB memory use.
class Solution:
    def mySqrt(self, x: int) -> int:
        if x <= 0:
            return 0

        target = float(x)
        guess = target
        margin = 0.00001

        while abs(guess * guess - target) > margin:
            guess = 0.5 * (guess + target / guess)

        return int(guess)
