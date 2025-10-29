package main

func LevelOrder(t *Node) [][]int {
	res := make([][]int, 0)
	if t == nil {
		return res
	}
	q := &Queue{}
	q.Enqueue(t)
	for !q.IsEmpty() {
		size := q.Size()
		row := make([]int, 0)
		for i := 0; i < size; i++ {
			t, _ := q.Dequeue()
			row = append(row, t.Val)
			if t.Left != nil {
				q.Enqueue(t.Left)
			}
			if t.Right != nil {
				q.Enqueue(t.Right)
			}
		}
		res = append(res, row)
	}
	return res
}