package main

import "fmt"
func main() {
	nums := []int{1,2,3,4,2,4,4,4,4,4,5}
	val, cnt := nums[0],1
	for i:=1;i<len(nums);i++ {
		if (nums[i] == val) {
			cnt ++
		} else {
			cnt--
			if (cnt ==0) {
				val = nums[i]
				cnt= 1
			}
		}
	}
	fmt.Println(val)
}