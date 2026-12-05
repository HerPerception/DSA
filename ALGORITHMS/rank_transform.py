class Solution:
    def arrayRankTransform(self, arr: list[int]) -> list[int]:
        arr_copy = sorted(arr)
        dict_arr = {}
        rank = 1

        for val in arr_copy:
            if val not in dict_arr:
                dict_arr[val] = rank
                rank += 1

        new_arr = []
        for val in arr:
            new_arr.append(dict_arr[val])

        return new_arr