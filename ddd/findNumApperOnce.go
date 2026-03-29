package main
import "fmt"

func FuncNumApperOnce(nums []int) []int {
	tmp := 0
	for _, val := range nums {
		tmp ^= val
	}

	mask := 1
	for mask &tmp == 0 {
		mask <<= 1
	}
	a, b := 0,0
	for _, val := range nums {
		if val & mask == 0 {
			a ^= val 
		} else {
			b ^= val
		}
	}
	if a >= b {
		return []int{b, a}
	} else {
		return []int{a,b}
	}
}

func main() {
	nums := []int{1,1,4,6,2,2}
	fmt.Println(FuncNumApperOnce(nums))
}