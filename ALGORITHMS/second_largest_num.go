package main
 
// 0ms runtime and 4.93MB memory use.
func secondHighest(s string) int {
	first, second := -1, -1

	for _, ch := range s {
		if ch >= '0' && ch <= '9' {
			val := int(ch - '0')
			if val > first {
				second = first
				first = val
			} else if val < first && val > second {
				second = val
			}
		}
	}

	return second
}
