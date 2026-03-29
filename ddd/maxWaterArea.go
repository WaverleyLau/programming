package main 

import "fmt"

func min(a, b int) int {
	if (a>=b) {
		return b
	} 
	return a
}

func maxWaterArea(heights []int) int {
	l, r := 0, len(heights) - 1 
	maxArea := 0
	for l < r {
		area := (r - l) * min(heights[l], heights[r])
		if (area > maxArea) {
			maxArea = area
		}
		if (heights[l] < heights[r]) {
			l ++
		} else {
			r --
		}
	}
	return maxArea
}

func main() {
	arr := []int{6,4,3,1,4,6,99,62,1,2,6} 
	fmt.Println(maxWaterArea(arr))
}