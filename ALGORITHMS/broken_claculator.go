package main

// 0ms runtime and 4.64MB memory use.
func brokenCalc(startValue int, target int) int {
    count := 0
  for target > startValue {
    if target%2 == 0 {
        target /= 2
    } else {
        target += 1
    }
    count++
  }
  return count + (startValue - target)
}
