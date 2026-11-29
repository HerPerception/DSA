package main

// First implementation. 2ms runtime and 4.62MB memory use.
package main

import "math"

func mySqrt(x int) int {
	if x <= 0 {
		return 0
	}

	target := float64(x)
	guess := target
	margin := 0.00001

	for math.Abs(guess*guess-target) > margin {
		guess = 0.5 * (guess + target/guess)
	}

	return int(guess)
}


// Second implementation. 0ms runtime and 4.67MB memory use.
func mySqrt(x int) int {
	if x <= 0 {
		return 0
	}

	guess := x
	for guess*guess > x {
		guess = (guess + x/guess) / 2
	}

	return guess
}
