package main

import (
	"fmt"
)

func main() {
	var tree *Node

	tree = tree.Insert(8)
	tree.Insert(10)
	tree.Insert(5)
	tree.Insert(3)
	tree.Insert(7)
	tree.Insert(9)
	tree.Insert(11)
	tree.Insert(13)

	fmt.Println(LevelOrder(tree))
	PreOrder(tree)
	fmt.Println()
	Inorder(tree)
	fmt.Println()
	Postorder(tree)
	fmt.Println()
	fmt.Println(AllInOne(tree))


	fmt.Println("Height of tree is :")
	fmt.Println(HeightOfTree(tree))

	fmt.Println("Is balanced tree :",IsBalancedTree(tree))
	fmt.Println("Maximum diameter :",MaxDiameter(tree))

	fmt.Println("Max sum :",GetSum(tree))
}


