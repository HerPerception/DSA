package main

// My first implementation. 0ms runtime and 4.94MB memory use.
func replaceDigits(s string) string {
    str := ""
    for i := 1; i < len(s); i++ {
        if i%2 != 0 {
            num := s[i] - '0'
            val := rune(s[i-1] + num)
            str += string(val)
        } else {
            str += string(s[i])
        }
    }
    return string(s[0]) + str
}
