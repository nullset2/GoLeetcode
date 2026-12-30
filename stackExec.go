package main

import "fmt"

type ListNode struct {
	Val  int
	Next *ListNode
}

func isPalindrome(head *ListNode) bool {
	stack := make([]int, 0)
	current := head

	for current != nil {
		if len(stack) == 0 {
			stack = append(stack, current.Val)
		} else if len(stack) > 0 && stack[len(stack)-1] == current.Val {
			stack = stack[:len(stack)-1]
		} else {
			stack = append(stack, current.Val)
		}
		current = current.Next
	}

	if len(stack) != 0 {
		return false
	}

	return true
}

func main() {
	l := &ListNode{
		Val: 1,
		Next: &ListNode{
			Val: 2,
			Next: &ListNode{
				Val: 2,
				Next: &ListNode{
					Val:  1,
					Next: nil,
				},
			},
		},
	}

	fmt.Println(isPalindrome(l))
}
