package main 

// 0ms runtime and 4.7MB memory use.
func firstMatchingIndex(s string) int {
     i := 0
    j := len(s)-i-1
    for i <= j {
        if s[i] == s[j]{
            return i
        }
        i+=1
        j-=1
    }
    return -1
}