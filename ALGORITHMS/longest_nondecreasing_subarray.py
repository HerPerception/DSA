#==============================================================
# First implementation. Did not pass all the test cases.
#==============================================================
class Solution:
    def longestSubarray(self, nums: List[int]) -> int:
        max_len = 0
        longest_sub = [nums[0]]
        replaced = False
        for i in range(1, len(nums)):
            if nums[i] >= longest_sub[-1]:
               longest_sub.append(nums[i]) 
            elif replaced is False and nums[i] < longest_sub[-1]:
                longest_sub.append(longest_sub[-1])
                replaced = True
            else:
                if max_len < len(longest_sub):
                    max_len = len(longest_sub)
                longest_sub = []
        
        n = len(longest_sub)
        return max(n, max_len)

#============================================================================
# Second implementation. AI assisted. 211ms runtime and 30.90MB memory use.
#============================================================================
    def longestSubarray2(self, nums: List[int]) -> int:
        if not nums:
            return 0
            
        max_len = 0
        longest_sub = [nums[0]]
        replaced = False
        drop_idx = -1
        
        for i in range(1, len(nums)):
            if nums[i] >= longest_sub[-1]:
                longest_sub.append(nums[i])
            else:
                if replaced:
                    max_len = max(max_len, len(longest_sub))
                    # Lower nums[drop_idx - 1] to nums[drop_idx] if nums[i] continues the streak
                    if nums[i] >= nums[i - 1]:
                        longest_sub = [nums[drop_idx]] + nums[drop_idx : i] + [nums[i]]
                        continue
                    longest_sub = nums[drop_idx : i]
                
                if len(longest_sub) == 1 or nums[i] >= longest_sub[-2]:
                    longest_sub[-1] = nums[i]
                    longest_sub.append(nums[i])
                else:
                    longest_sub.append(longest_sub[-1])
                
                replaced = True
                drop_idx = i

        return max(len(longest_sub), max_len)
