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