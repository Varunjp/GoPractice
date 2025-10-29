package main

import "fmt"

type Node struct {
	Val   int
	Left  *Node
	Right *Node
}


func (n *Node) Insert(data int) *Node {
	if n == nil {
		return &Node{Val: data}
	}

	if data < n.Val {
		n.Left = n.Left.Insert(data)
	}else if data > n.Val{
		n.Right = n.Right.Insert(data)
	}

	return n 
}

func PreOrder(t *Node) {
	if t == nil {
		return
	}
	fmt.Print(t.Val," ")
	PreOrder(t.Left)
	PreOrder(t.Right)
}

func Inorder(t *Node) {
	if t == nil {
		return 
	}
	Inorder(t.Left)
	fmt.Print(t.Val," ")
	Inorder(t.Right)
}

func Postorder(t *Node) {
	if t == nil {
		return 
	}

	Postorder(t.Left)
	Postorder(t.Right)
	fmt.Print(t.Val," ")
}