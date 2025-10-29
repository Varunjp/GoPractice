package main

import "fmt"

func main() {
	var tree *Node 
	tree = tree.Insert(5)
	tree.Insert(1)
	tree.Insert(9)
	tree.Insert(2)
	tree.Insert(8)
	tree.Insert(3)
	tree.Insert(7)
	tree.Insert(4)
	tree.Insert(6)

	tree.Inorder()
	fmt.Println()
	tree.PreOrder()
	fmt.Println()
	tree.PostOrder()

	// tree.Delete(15)
	// fmt.Println()
	// tree.Inorder()

}

type Node struct {
	Val   int
	Left  *Node
	Right *Node
}

func (n *Node) Insert(value int) *Node {
	if n == nil {
		return &Node{Val: value}
	}

	if value < n.Val {
		n.Left = n.Left.Insert(value)
	} else if value > n.Val {
		n.Right = n.Right.Insert(value)
	}

	return n
}

func (n *Node) Search(value int) bool {

	if n == nil {
		return false
	}

	if n.Val > value {
		return n.Left.Search(value)
	} else if n.Val < value {
		return n.Right.Search(value)
	}

	return true
}

func (n *Node) Inorder() {
	if n == nil {
		return
	}
	n.Left.Inorder()
	fmt.Print(n.Val," ")
	n.Right.Inorder()
}

func (n *Node) PreOrder() {
	if n == nil {
		return 
	}
	fmt.Print(n.Val," ")
	n.Left.PreOrder()
	n.Right.PreOrder()
}

func (n *Node) PostOrder() {
	if n == nil {
		return 
	}
	n.Left.PostOrder()
	n.Right.PostOrder()
	fmt.Print(n.Val," ")
}

func (n *Node) MinValueNode() *Node {
	current := n 
	for current != nil && current.Left != nil {
		current = current.Left
	}
	return current
}

func (n *Node) Delete(value int) *Node {

	if n == nil {
		return n
	}

	if value < n.Val {
		n.Left = n.Left.Delete(value)
	}else if value > n.Val {
		n.Right = n.Right.Delete(value)
	}else {

		if n.Left == nil {
			return n.Right
		}else if n.Right == nil {
			return n.Left
		}

		temp := n.Right.MinValueNode()
		n.Val = temp.Val
		n.Right = n.Right.Delete(temp.Val)
	}
	return n 
}