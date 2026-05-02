package ejercicios

import "fmt"

type ListNode struct {
	Val  int
	Next *ListNode
}

func AddTwoNumbersExec() {

	n3_l1 := &ListNode{Val: 3, Next: nil}
	n2_l1 := &ListNode{Val: 4, Next: n3_l1}
	n1_l1 := &ListNode{Val: 2, Next: n2_l1}

	n3_l2 := &ListNode{Val: 4, Next: nil}
	n2_l2 := &ListNode{Val: 6, Next: n3_l2}
	n1_l2 := &ListNode{Val: 5, Next: n2_l2}

	n := addTwoNumbers(n1_l1, n1_l2)
	for n != nil {
		fmt.Println("Node: ", n.Val)
		next := n.Next
		n = next

	}

}

func addTwoNumbers(l1 *ListNode, l2 *ListNode) *ListNode {
	n1 := l1
	n2 := l2

	head := &ListNode{Val: 0, Next: nil}
	n := head

	carry := 0

	for {

		v, v1, v2 := 0, 0, 0

		//Esto por si las listas tienen diferentes tamaños y algun nodo está en nil
		if n1 != nil {
			v1 = n1.Val
		}

		if n2 != nil {
			v2 = n2.Val
		}

		v += v1 + v2 + carry
		carry = 0

		//Si el valor es mayor a 9, le asignamos el residuo y le heredamos 1 al siguiente
		if v > 9 {
			v -= 10
			carry = 1
		}

		next := &ListNode{
			Val:  v,
			Next: nil,
		}

		n.Next = next
		n = next

		if n1 != nil {
			n1 = n1.Next
		}

		if n2 != nil {
			n2 = n2.Next
		}

		if n1 == nil && n2 == nil {
			if carry >= 1 {
				extra := &ListNode{
					Val:  carry,
					Next: nil,
				}
				n.Next = extra
			}
			break
		}

	}
	return head.Next
}
