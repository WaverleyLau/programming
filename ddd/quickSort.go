package main

import "fmt"

func quickSort(arr []int) {
	length := len(arr)
	if length <= 1 || arr == nil {
		return 
	}

	quickSort1(arr, 0, length - 1)
}


func quickSort1(arr []int, i int, j int) { 
	pivot := findIndex(arr, i, j)

	quickSort1(arr, i, pivot -1)
	quickSort1(arr, pivot + 1, j)
}


func findIndex(arr []int, i int ,j int) int {
	left := i
	pivot := arr[left]
	for i < j {
		// 从右到左找到第一个比基准小的数字
		for i < j && arr[j] >= pivot {
			j--
		}
		// 从左到右找到第一个比基准大的数字
		for i <j && arr[i] <= pivot {
			i++
		}
		if (i < j) {
			arr[i], arr[j] = arr[j], arr[i]
		}
		
	}
	arr[left], arr[i] = arr[i], arr[left]
	return i
}


// 实现快排
func main() {
	arr := []int{2,3,1,5,2,6}
	quickSort(arr)
	for _, v := range arr {
		fmt.Println(v)
	}
}