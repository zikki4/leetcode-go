package easy

// LeetCode #268: Missing Number
// https://leetcode.com/problems/missing-number/
//
// Time: O(n), Space: O(1)

func missingNumber(nums []int) int {
    n := len(nums)
    sum := n * (n + 1) / 2

    for _, num := range nums {
        sum -= num
    }

    return sum
}