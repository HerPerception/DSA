package main 

// 3ms runtime and 7.19MB memory use.
func toggleLightBulbs(bulbs []int) []int {
    bulbMap := make(map[int]bool)
    bulbList := []int{}
    for _, bulb := range bulbs {
        bulbMap[bulb] = !bulbMap[bulb]
    }
    for key, val := range bulbMap{
        if val {
            bulbList = append(bulbList, key)
        }
    }
    sort.Ints(bulbList)
    return bulbList
}