# My logic. Originally implemented in Golang. AI assisted with debugging.
def minDeletion(s: str, k: int) -> int:
    distinct_slice = [0] * 26
    count = 0

    for ch in s:
        idx = ord(ch) - ord('a')
        if distinct_slice[idx] > 0:
            distinct_slice[idx] += 1
        else:
            count += 1
            distinct_slice[idx] += 1

    if count <= k:
        return 0

    distinct_slice.sort()
    deletions = 0
    extra = count - k

    for freq in distinct_slice:
        if freq > 0 and extra > 0:
            deletions += freq
            extra -= 1

    return deletions
