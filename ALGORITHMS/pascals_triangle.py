class Solution:
    def generate(self, numRows: int) -> list[list[int]]:
        num_rows = [[1]]
        if numRows == 1:
            return num_rows

        for i in range(1, numRows):
            row = [1]
            prev_row = num_rows[-1]

            for j in range(1, len(prev_row)):
                val = prev_row[j-1] + prev_row[j]
                row.append(val)

            row.append(1)
            num_rows.append(row)

        return num_rows