package ejercicios

import (
	"fmt"
	"sort"
)

func MedianOfTwoSortedArraysExec() {
	fmt.Println(findMedianSortedArrays([]int{1, 3}, []int{2}))
	fmt.Println(findMedianSortedArrays([]int{1, 2}, []int{3, 4}))
}

func findMedianSortedArrays(nums1 []int, nums2 []int) float64 {

	nums := append(nums1, nums2...)
	sort.Ints(nums)

	var median float64
	l := len(nums)

	if l%2 == 0 {
		median = float64((nums[l/2-1] + nums[l/2])) / 2
	} else {
		median = float64(nums[l/2])
	}

	return median
}
