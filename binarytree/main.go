package main

import "fmt"

func main() {
	tn := NewNode(1)

	tn.Left = NewNode(2)
	tn.Right = NewNode(3)

	fmt.Println(LevelOrderTraversal(tn))
	fmt.Println(IterativePreOrder(tn))
	fmt.Println(ItreativeInorder(tn))
	fmt.Println(ItreativePostOrder(tn))
	fmt.Println(ItreativePostOneStack(tn))
	fmt.Println("All travel in one go")
	preOrder,postOrder,InOrder := InorderPostOrderPreOrder(tn)
	fmt.Println("PreOrder :",preOrder," PostOrder :",postOrder," Inorder :",InOrder)
	fmt.Println(HeightOfTree(tn))
}