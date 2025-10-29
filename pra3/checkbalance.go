package main

import "math"

func IsBalancedTree(t *Node) bool {
	return HeightCheck(t) != -1
}

func HeightCheck(t *Node) int {
	if t == nil {
		return 0
	}
	lh := HeightCheck(t.Left)
	if lh == -1 {
		return -1
	}
	rh := HeightCheck(t.Right)
	if rh == -1 {
		return -1
	}
	if math.Abs(float64(lh) - float64(rh)) > 1 {
		return -1 
	}
	return 1 + max(lh,rh)
}