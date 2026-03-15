package main

import "fmt"

func missingNumber(nums []int) int {

	m := len(nums)
	sum := m * (m + 1) / 2

	for _, v := range nums {
		sum -= v
	}
	return sum
}

func main() {
	nums := []int{
		3, 0, 1,
	}
	fmt.Println(missingNumber(nums))
}
