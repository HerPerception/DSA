package main 

func fizzBuzz(n int) []string {
    fizzBuzz := []string{}
    for i := 1; i <= n; i++ {
        if i >= 15 && i % 15 == 0 {
            fizzBuzz = append(fizzBuzz, "FizzBuzz")
        } else if i%3 == 0 {
            fizzBuzz = append(fizzBuzz, "Fizz")
        } else if i%5 == 0 {
            fizzBuzz = append(fizzBuzz, "Buzz")
        } else {
            str := fmt.Sprintf("%d", i)
            fizzBuzz = append(fizzBuzz, str)
        }
    }
    return fizzBuzz
}