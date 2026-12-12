package main
/*==================================================================
First implementation. 1ms runtime and 14.50MB memory use.
===================================================================*/
func maxProduct(nums []int) int64 {
	max1, max2 := 0, 0
	for _, num := range nums {
		if num < 0 {
			num *= -1
		}
		if num > max1 {
			max2 = max1
			max1 = num
		} else if num > max2 {
			max2 = num
		}
	}
	return int64(max1) * int64(max2) * 100000
}
