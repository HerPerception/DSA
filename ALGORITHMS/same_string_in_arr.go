package main 

// First implementation.
func arrayStringsAreEqual(word1 []string, word2 []string) bool {
    str1 := strings.Join(word1, "")
    str2 := strings.Join(word2, "")
    if len(str1) != len(str2) {
        return false
    }
    for i := 0; i < len(str1) && i < len(str2); i++ {
        if str1[i] != str2[i] {
            return false 
        }
    }
    return true
}


// Second implementation. 
func arrayStringsAreEqual(word1 []string, word2 []string) bool {
    str1 := strings.Join(word1, "")
    str2 := strings.Join(word2, "")
    return str1 == str2
}