package main 


func flipLights(n int, presses int) int {
    k := n
    if k > 6 {
        k = 6
    }

    // Build the 4 button masks for k bulbs
    // bulb i (0-indexed) is bulb number i+1
    masks := make([]int, 4)
    for i := 0; i < k; i++ {
        // Button 1: flips ALL
        masks[0] |= 1 << i
        // Button 2: flips EVEN labels (2,4,6...)
        if (i+1)%2 == 0 {
            masks[1] |= 1 << i
        }
        // Button 3: flips ODD labels (1,3,5...)
        if (i+1)%2 == 1 {
            masks[2] |= 1 << i
        }
        // Button 4: flips 1,4,7... => (i+1) % 3 == 1
        if (i+1)%3 == 1 {
            masks[3] |= 1 << i
        }
    }

    // Start: all ON
    cur := map[int]bool{(1<<k - 1): true}

    for p := 0; p < presses; p++ {
        next := map[int]bool{}
        for state := range cur {
            for _, m := range masks {
                next[state^m] = true
            }
        }
        cur = next
    }

    return len(cur)
}