package main

func HeightOfTree(t *Node) int {
	if t == nil {
		return 0
	}

	lh := HeightOfTree(t.Left)
	rh := HeightOfTree(t.Right)

	return 1 + max(lh, rh)
}