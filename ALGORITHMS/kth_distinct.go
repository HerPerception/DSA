// 1ms runtime and 7.9MB memory use.
func kthDistinct(arr []string, k int) string {
  stringMap := make(map[string]int)
  for _, str := range arr {
    stringMap[str]++
  }
  count := 0
  for _, str := range arr {
    if val, _ := stringMap[str]; val == 1 {
        count++
        if count == k {
            return str
        }
    }
  }
  return ""  
}
