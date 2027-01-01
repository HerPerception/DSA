/** 
 * Forward declaration of isBadVersion API.
 * @param   version   your guess about first bad version
 * @return 	 	      true if current version is bad 
 *			          false if current version is good
 */
 func isBadVersion(version int) bool {
     return version >= BADVERSION
 }
 

// 1ms runtime and 4.60MB memory use.
func firstBadVersion(n int) int {
     left, right := 1, n
    for left < right{
        mid := (left+right)/2
        bad_version := isBadVersion(mid)
        if !bad_version{
            left = mid + 1
    } else if bad_version {
        right = mid
    }
    }
    return left          
}
