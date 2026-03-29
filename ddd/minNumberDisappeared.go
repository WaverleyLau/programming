package main
import (
	"fmt"
)

func absInt(a int)int {
	if (a <= 0) {
		return -a
	} else {
		return a
	}
}


func minNumberDisappeared(nums []int) int{
	n := len(nums)
	for i:=0;i<n;i++{
		if nums[i] <= 0 {
			nums[i] = n + 1
		}
	}
	
	for i:=0;i<n;i++ {
		if absInt(nums[i]) <= n  {
			nums[absInt(nums[i]) -1] = -1 * absInt(nums[absInt(nums[i]) -1])
		} 
	}
	for i,v := range nums{
		if v > 0 {
			return i + 1
		}
	}
	return n +1
}

func main() {

	arr := []int{1,0,2}
	fmt.Println(minNumberDisappeared(arr))


}