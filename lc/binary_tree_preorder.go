package main

import (
	"fmt"
)

// TreeNode 定义二叉树节点结构体
type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

// PreorderTraversalRecursive 递归方式实现前序遍历
func PreorderTraversalRecursive(root *TreeNode) []int {
	result := []int{}
	if root == nil {
		return result
	}
	result = append(result, root.Val)
	result = append(result, PreorderTraversalRecursive(root.Left)...)
	result = append(result, PreorderTraversalRecursive(root.Right)...)
	return result
}

// InorderTraversalRecursive 递归方式实现中序遍历
func InorderTraversalRecursive(root *TreeNode) []int {
	result := []int{}
	if root == nil {
		return result
	}
	result = append(result, InorderTraversalRecursive(root.Left)...)
	result = append(result, root.Val)
	result = append(result, InorderTraversalRecursive(root.Right)...)
	return result
}

// PostorderTraversalRecursive 递归方式实现后序遍历
func PostorderTraversalRecursive(root *TreeNode) []int {
	result := []int{}
	if root == nil {
		return result
	}
	result = append(result, PostorderTraversalRecursive(root.Left)...)
	result = append(result, PostorderTraversalRecursive(root.Right)...)
	result = append(result, root.Val)
	return result
}

// PreorderTraversalIterative 迭代方式实现前序遍历
func PreorderTraversalIterative(root *TreeNode) []int {
	result := []int{}
	if root == nil {
		return result
	}
	stack := []*TreeNode{root}
	for len(stack) > 0 {
		node := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		result = append(result, node.Val)
		// 先右后左，确保左子树先被访问
		if node.Right != nil {
			stack = append(stack, node.Right)
		}
		if node.Left != nil {
			stack = append(stack, node.Left)
		}
	}
	return result
}

// InorderTraversalIterative 迭代方式实现中序遍历
func InorderTraversalIterative(root *TreeNode) []int {
	result := []int{}
	if root == nil {
		return result
	}
	stack := []*TreeNode{}
	current := root
	for current != nil || len(stack) > 0 {
		// 将所有左子节点入栈
		for current != nil {
			stack = append(stack, current)
			current = current.Left
		}
		// 弹出栈顶节点
		current = stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		// 访问当前节点
		result = append(result, current.Val)
		// 处理右子树
		current = current.Right
	}
	return result
}

// PostorderTraversalIterative 迭代方式实现后序遍历
func PostorderTraversalIterative(root *TreeNode) []int {
	result := []int{}
	if root == nil {
		return result
	}
	stack := []*TreeNode{root}
	// 先进行根→右→左的遍历
	for len(stack) > 0 {
		node := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		result = append(result, node.Val)
		// 先左后右，确保右子树先被访问
		if node.Left != nil {
			stack = append(stack, node.Left)
		}
		if node.Right != nil {
			stack = append(stack, node.Right)
		}
	}
	// 反转结果得到后序遍历（左→右→根）
	for i, j := 0, len(result)-1; i < j; i, j = i+1, j-1 {
		result[i], result[j] = result[j], result[i]
	}
	return result
}

func main() {
	// 创建测试二叉树
	//    1
	//     
	//      2
	//     /
	//    3
	root := &TreeNode{Val: 1}
	root.Right = &TreeNode{Val: 2}
	root.Right.Left = &TreeNode{Val: 3}

	// 测试递归方式
	recursiveResult := PreorderTraversalRecursive(root)
	fmt.Println("递归前序遍历结果:", recursiveResult)

	// 测试迭代方式
	iterativeResult := PreorderTraversalIterative(root)
	fmt.Println("迭代前序遍历结果:", iterativeResult)

	// 测试中序遍历 - 递归方式
	inorderRecursiveResult := InorderTraversalRecursive(root)
	fmt.Println("递归中序遍历结果:", inorderRecursiveResult)

	// 测试中序遍历 - 迭代方式
	inorderIterativeResult := InorderTraversalIterative(root)
	fmt.Println("迭代中序遍历结果:", inorderIterativeResult)

	// 测试后序遍历 - 递归方式
	postorderRecursiveResult := PostorderTraversalRecursive(root)
	fmt.Println("递归后序遍历结果:", postorderRecursiveResult)

	// 测试后序遍历 - 迭代方式
	postorderIterativeResult := PostorderTraversalIterative(root)
	fmt.Println("迭代后序遍历结果:", postorderIterativeResult)
}