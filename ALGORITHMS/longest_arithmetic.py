#==========================================================================================
# First implementation. Did not pass all the test cases.
#==========================================================================================
from typing import List

class Solution:
    def longestArithmetic(self, nums: List[int]) -> int:
        n = len(nums)
        # Since n >= 4, we can always form an arithmetic subarray of at least length 3
        # by taking any 3 adjacent elements and changing one of them.
        if n <= 3:
            return n
            
        max_len = 3
        
        # Helper to run the single-pass state machine in one direction
        def solve_pass(arr: List[int]) -> int:
            best = 3
            curr_len = 2
            diff = arr[1] - arr[0]
            replaced = False
            drop_idx = -1
            prev_val = arr[1]
            
            for i in range(2, len(arr)):
                expected = prev_val + diff
                
                if arr[i] == expected:
                    # Streak continues naturally
                    curr_len += 1
                    prev_val = arr[i]
                else:
                    if not replaced:
                        # Use our 1 replacement to fix arr[i] to 'expected'
                        replaced = True
                        drop_idx = i
                        curr_len += 1
                        prev_val = expected
                    else:
                        # Already used replacement; record max and reset state
                        best = max(best, curr_len)
                        
                        # Restart from drop_idx (where the previous replacement happened)
                        # Case A: Keep drop_idx as the start of a new sequence
                        curr_len = 2
                        diff = arr[i] - arr[drop_idx]
                        prev_val = arr[i]
                        replaced = False
                        
                        # Case B: What if drop_idx was the 2nd element and we replaced drop_idx - 1?
                        # (Handled automatically when we run the reverse pass!)
                        if i - drop_idx > 1:
                            # If there were valid steps after drop_idx, check if changing 
                            # arr[drop_idx] bridges drop_idx - 1 and drop_idx + 1
                            bridge_diff = arr[drop_idx + 1] - arr[drop_idx - 1]
                            if bridge_diff % 2 == 0:
                                step = bridge_diff // 2
                                if arr[drop_idx + 1] + step == arr[i] and i == drop_idx + 2:
                                    curr_len = 4
                                    diff = step
                                    prev_val = arr[i]
                                    replaced = True
                                    drop_idx = drop_idx # The replaced element was drop_idx
                                    
            return max(best, curr_len)

        # 1. Forward pass handles replacing an element in the middle or at the right end
        max_len = max(max_len, solve_pass(nums))
        
        # 2. Reverse pass handles replacing an element at the left end (like Example 2)
        max_len = max(max_len, solve_pass(nums[::-1]))
        
        return max_len

#==========================================================================================
# Second implementation. AI assisted. 692ms runtime and 35.60MB memory use.
#==========================================================================================

class Solution:
    def longestArithmetic(self, nums: List[int]) -> int:
        n = len(nums)
        if n <= 3:
            return n
            
        def solve_pass(arr: List[int]) -> int:
            best = 3
            curr_len = 2
            diff = arr[1] - arr[0]
            replaced = False
            drop_idx = -1
            prev_val = arr[1]
            
            i = 2
            while i < len(arr):
                expected = prev_val + diff
                if arr[i] == expected:
                    curr_len += 1
                    prev_val = arr[i]
                    i += 1
                else:
                    if not replaced:
                        replaced = True
                        drop_idx = i
                        curr_len += 1
                        prev_val = expected
                        i += 1
                    else:
                        best = max(best, curr_len)
                        # Rewind to the pair ending at drop_idx so no valid start is skipped
                        curr_len = 2
                        diff = arr[drop_idx] - arr[drop_idx - 1]
                        prev_val = arr[drop_idx]
                        replaced = False
                        i = drop_idx + 1
                        
            return max(best, curr_len)

        return max(solve_pass(nums), solve_pass(nums[::-1]))

