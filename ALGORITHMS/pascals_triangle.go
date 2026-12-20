package main 

func generate(numRows int) [][]int {
    num_rows := [][]int{{1}}
        if numRows == 1{
            return num_rows
        }
    for i := 1; i < numRows; i++ {
            row := []int{1}
            prev_row := num_rows[len(num_rows)-1]

        for j := 1; j < len(prev_row); j++ {
            val := prev_row[j-1] + prev_row[j]
            row = append(row, val)
            }     
            row = append(row, 1)
            num_rows = append(num_rows, row)
      }
        return num_rows
}