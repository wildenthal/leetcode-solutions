/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */

func addTwoNumbers(l1 *ListNode, l2 *ListNode) *ListNode {
	val := l1.Val + l2.Val

	var next *ListNode
	if l1.Next != nil && l2.Next != nil {
		next = addTwoNumbers(l1.Next, l2.Next)
	} else if l1.Next != nil {
		next = l1.Next
	} else if l2.Next != nil {
		next = l2.Next
	}

	if val >= 10 {
		val = val - 10
		one := &ListNode{
			Val: 1,
		}
		if next != nil {
			next = addTwoNumbers(next, one)
		} else {
			next = one
		}
	}

	return &ListNode{
		Val:  val,
		Next: next,
	}
}
