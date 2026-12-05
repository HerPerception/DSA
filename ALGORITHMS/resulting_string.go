package main 

func resultingString(s string) string {
    stack := []byte{}

    for i := 0; i < len(s); i++ {
        ch := s[i]

        if len(stack) > 0 {
            top := stack[len(stack)-1]
            diff := int(top) - int(ch)
            if diff < 0 {
                diff = -diff
            }
            if diff == 1 || diff == 25 {
                stack = stack[:len(stack)-1]
                continue
            }
        }
        stack = append(stack, ch)
    }

    return string(stack)
}