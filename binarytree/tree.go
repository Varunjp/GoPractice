package main

import "fmt"

type Node struct {
	Val   int
	Left  *Node
	Right *Node
}

func NewNode(data int) *Node {
	return &Node{Val: data, Left: nil, Right: nil}
}

// root,left,right
func PreOrder(n *Node) {
	if n == nil {
		return
	}
	fmt.Println(n.Val)
	PreOrder(n.Left)
	PreOrder(n.Right)
}

// left,root,right
func InOrder(n *Node) {
	if n == nil {
		return 
	}
	InOrder(n.Left)
	fmt.Println(n.Val)
	InOrder(n.Right)
}

// left,right,root
func PostOrder(n *Node) {
	if n == nil {
		return
	}
	PostOrder(n.Left)
	PostOrder(n.Right)
	fmt.Println(n.Val)
}

func LevelOrderTraversal(n *Node) [][]int{
	result := make([][]int,0)
	if n == nil {
		return result
	}
	queue := &Queue{}
	queue.Enqueue(n)
	for !queue.IsEmpty() {
		size := queue.Size()
		row := make([]int,0)
		for i:=0;i<size;i++{
			t,_ := queue.Dequeue()
			if t.Left != nil {
				queue.Enqueue(t.Left)
			}
			if t.Right != nil {
				queue.Enqueue(t.Right)
			}
			row = append(row, t.Val)
		}
		result = append(result, row)
	}
	return result
}

type Queue struct {
	Items   []*Node
}

func (q *Queue) Enqueue(head *Node) {
	q.Items = append(q.Items, head)
}

func (q *Queue) Dequeue()(*Node,bool) {
	if q.IsEmpty() {
		return nil,false 
	}
	t := q.Items[0]
	q.Items = q.Items[1:]
	return t,true 
}

func (q *Queue) Size()int {
	return len(q.Items)
}

func (q *Queue) IsEmpty()bool {
	return len(q.Items) == 0
}