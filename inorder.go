package main

import "fmt"

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

func inorderTraversal(root *TreeNode) []int {
	result := make([]int, 0)
	stack := make([]*TreeNode, 0)
	curr := root

	for curr != nil || len(stack) > 0 {
		for curr != nil {
			stack = append(stack, curr)
			curr = curr.Left
		}

		curr = stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		result = append(result, curr.Val)

		curr = curr.Right
	}

	return result
}

func main() {
	fmt.Println(inorderTraversal(
		&TreeNode{Val: 2,
			Right: &TreeNode{
				Val: 3,
			}, Left: &TreeNode{Val: 1},
		},
	))
}
