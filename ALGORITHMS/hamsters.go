package main 


func minimumBuckets(hamsters string) int {
        n := len(hamsters)
        buckets := 0
        // track where we placed buckets
        placed := make([]bool, n)

        for i := range hamsters{
            if hamsters[i] == 'H'{
                // check if already fed by left bucket
                if i > 0 && placed[i-1]{
                    continue
                // try right
                }
                if i + 1 < n && hamsters[i+1] == '.'{
                    placed[i+1] = true
                    buckets += 1
                // else try left
                }else if i - 1 >= 0 && hamsters[i-1] == '.'{
                    placed[i-1] = true
                    buckets += 1
                }else{
                    return -1
                }
            }
        }
        return buckets
}