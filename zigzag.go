package main

import "fmt"

type Node struct {
	Val   int
	Left  *Node
	Right *Node
}

/*

               5

		  3           7

       1     4     6     8

=> 5 7 3 1 4 6 8

*/

func main() {
	queue := make([]*Node, 0)
	stack := make([]*Node, 0)

	root := &Node{Val: 5,
		Left: &Node{
			Val: 3,
			Left: &Node{
				Val: 1,
			},
			Right: &Node{
				Val: 4,
			},
		},
		Right: &Node{
			Val: 7,
			Left: &Node{
				Val: 6,
			},
			Right: &Node{
				Val: 8,
			},
		},
	}
	queue = append(queue, root)
	var curr *Node

	for {
		for len(queue) != 0 {
			curr, queue = queue[0], queue[1:]
			fmt.Println(curr.Val)
			if curr.Right != nil {
				stack = append(stack, curr.Right)
				fmt.Println(curr.Right.Val)
			}
			if curr.Left != nil {
				stack = append(stack, curr.Left)
				fmt.Println(curr.Left.Val)
			}
		}

		for len(stack) != 0 {
			curr, stack = stack[len(stack)-1], stack[:len(stack)-1]
			if curr.Left != nil {
				queue = append(queue, curr.Left)
			}
			if curr.Right != nil {
				queue = append(queue, curr.Right)
			}
		}

		if len(stack) == 0 && len(queue) == 0 {
			break
		}
	}
}
