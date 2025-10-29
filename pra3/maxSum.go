package main

func GetSum(t *Node) int {
	var maxi int
	GetLargest(t, &maxi)
	return maxi
}

func GetLargest(t *Node, maxi *int) int {
	if t == nil {
		return 0
	}

	lh := max(0, GetLargest(t.Left, maxi))
	rh := max(0, GetLargest(t.Right, maxi))
	*maxi = max(*maxi, (lh + rh + t.Val))
	return t.Val + max(lh, rh)
}