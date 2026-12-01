#First implementation. Originally implemented in Golang.
def nth_ugly_number_bruteforce(n, a, b, c):
    count = 0
    i = 1
    while True:
        if i % a == 0 or i % b == 0 or i % c == 0:
            count += 1
            if count == n:
                return i
        i += 1

# nth_ugly_number_bruteforce(3, 2, 3, 5) -> 4


# Second implementation.
import math

def nth_ugly_number(n, a, b, c):
    def lcm(x, y):
        return x // math.gcd(x, y) * y

    ab = lcm(a, b)
    ac = lcm(a, c)
    bc = lcm(b, c)
    abc = lcm(ab, c)

    def count(mid):
        # how many numbers <= mid are divisible by a, b, or c
        return (mid // a + mid // b + mid // c
                - mid // ab - mid // ac - mid // bc
                + mid // abc)

    lo, hi = 1, n * min(a, b, c)
    while lo < hi:
        mid = (lo + hi) // 2
        if count(mid) < n:
            lo = mid + 1
        else:
            hi = mid
    return lo

# nth_ugly_number(3, 2, 3, 5) -> 4
# nth_ugly_number(1000000000, 2, 217983653, 336916467) -> works instantly