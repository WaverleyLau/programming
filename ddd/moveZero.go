package main 
import "fmt"


func moveZero(nums []int) []int{
	slow := 0 // slow指针：指向「待填充非0元素」的位置
	// fast指针：遍历数组找非0元素
	for fast := 0; fast < len(nums); fast++ {
		if nums[fast] != 0 {
			// 交换快慢指针元素，slow后移（始终指向第一个0的位置）
			nums[slow], nums[fast] = nums[fast], nums[slow]
			slow++
		}
	}
	return nums
}

func main() {
	arr := []int{1,3,0,4,5,0,6,0,3,4}
	
	fmt.Println(moveZero(arr))
}