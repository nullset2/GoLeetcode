package main

import "fmt"

type ListNode struct {
	Val  int
	Next *ListNode
}

func remove(slice []*ListNode, s int) []*ListNode {
	return append(slice[:s], slice[s+1:]...)
}

func removeNthFromEnd(head *ListNode, n int) *ListNode {
	curr := head
	list := make([]*ListNode, 0)

	for curr != nil {
		list = append(list, curr)
		curr = curr.Next
	}

	if len(list)-n >= 0 {
		list = remove(list, len(list)-n)
	}

	var x *ListNode
	var curr2 *ListNode

	for _, m := range list {
		new := &ListNode{Val: m.Val}
		if x == nil {
			x = new
			curr2 = x
		} else {
			curr2.Next = new
			curr2 = curr2.Next
		}
	}

	return x

}

func main() {
	t := &ListNode{
		Val: 1,
		Next: &ListNode{
			Val: 2,
			Next: &ListNode{
				Val: 3,
				Next: &ListNode{
					Val: 4,
					Next: &ListNode{
						Val:  5,
						Next: nil,
					},
				},
			},
		},
	}
	fmt.Println(removeNthFromEnd(t, 2))

}
