package main

func minimumAverageDifference(nums []int) int {
    n := len(nums)
    total := 0
    for _, x := range nums {
        total += x
    }

    leftSum := 0
    minDiff := int(^uint(0) >> 1) // MaxInt
    ans := 0

    for i, x := range nums {
        leftSum += x
        leftAvg := leftSum / (i + 1)

        rightAvg := 0
        if i != n-1 {
            rightAvg = (total - leftSum) / (n - i - 1)
        }

        diff := leftAvg - rightAvg
        if diff < 0 {
            diff = -diff
        }

        if diff < minDiff {
            minDiff = diff
            ans = i
        }
    }

    return ans
}