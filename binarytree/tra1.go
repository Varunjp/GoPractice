package main

import "math"

func IsBalancedBinaryTree(n *Node) bool {
	return heightN(n) != -1
}

func heightN(n *Node) int {
	if n == nil {
		return 0
	}

	lh := heightN(n.Left)
	if lh == -1 {
		return -1
	}
	rh := heightN(n.Right)
	if rh == -1 {
		return -1
	}

	if math.Abs(float64(lh - rh)) > 1 {
		return -1
	}

	return max(lh, rh) + 1
}

func DiameterofTree(n *Node) int {
	var diameter int
	Heightcheck(n,&diameter)
	return diameter
}

func Heightcheck (n *Node,dia *int) int{
	if n == nil {
		return 0
	}
	lh := Heightcheck(n.Left,dia)
	rh := Heightcheck(n.Right,dia)
	*dia = max(*dia,lh+rh)
	return 1 + max(lh,rh)
}