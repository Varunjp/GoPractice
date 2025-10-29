package main

func MaxDiameter(t *Node) int {
	var res int
	GetDiameter(t, &res)
	return res
}

func GetDiameter(t *Node, maxi *int) int {
	if t == nil {
		return 0
	}

	lh := GetDiameter(t.Left, maxi)
	rh := GetDiameter(t.Right, maxi)

	*maxi = max(*maxi, (lh + rh))
	return 1 + max(lh, rh)
}