package main

func main() {

}

type Tree struct {
	Val   int
	Left  *Tree
	Right *Tree
}

// Max sum

func MaxSum(tnode *Tree) int {
	var res int
	MaxPath(tnode, &res)
	return res
}

func MaxPath(tnode *Tree, maximum *int) int {
	if tnode == nil {
		return 0
	}

	left := max(0, MaxPath(tnode.Left, maximum), *maximum)
	right := max(0, MaxPath(tnode.Right, maximum), *maximum)
	*maximum = max(*maximum, left+right+tnode.Val)
	return max(left, right) + tnode.Val
}