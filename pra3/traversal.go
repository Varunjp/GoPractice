package main

func ItreativePreOrder(t *Node) []int {
	res := make([]int, 0)
	if t == nil {
		return res
	}

	st := &Stack{}
	st.Push(t)
	for !st.IsEmpty() {
		t, _ := st.Pop()
		res = append(res, t.Val)
		if t.Right != nil {
			st.Push(t.Right)
		}
		if t.Left != nil {
			st.Push(t.Left)
		}
	}
	return res
}

func IterativeInOrder(t *Node) []int {
	res := make([]int, 0)
	if t == nil {
		return res
	}
	st := &Stack{}
	for {
		if t != nil {
			st.Push(t)
			t = t.Left
		} else {
			if st.IsEmpty() {
				break
			}
			temp, _ := st.Pop()
			res = append(res, temp.Val)
			t = temp.Right
		}
	}
	return res
}

func IterativePostorder(t *Node) []int {
	res := make([]int, 0)
	if t == nil {
		return res
	}
	st1 := &Stack{}
	st2 := &Stack{}

	st1.Push(t)
	for !st1.IsEmpty() {
		t, _ := st1.Pop()
		st2.Push(t)
		if t.Left != nil {
			st1.Push(t.Left)
		}
		if t.Right != nil {
			st1.Push(t.Right)
		}

	}

	for !st2.IsEmpty() {
		t, _ := st2.Pop()
		res = append(res, t.Val)
	}
	return res
}

func OneStackPostOrder(t *Node) []int {
	res := make([]int, 0)
	if t == nil {
		return res
	}
	st := &Stack{}
	cur := t
	for cur != nil || !st.IsEmpty() {
		if cur != nil {
			st.Push(cur)
			cur = cur.Left
		} else {
			temp := st.Top().Right
			if temp == nil {
				temp, _ = st.Pop()
				res = append(res, temp.Val)
				for !st.IsEmpty() && temp == st.Top().Right {
					temp, _ = st.Pop()
					res = append(res, temp.Val)
				}
			} else {
				cur = temp
			}
		}
	}
	return res
}

func AllInOne(t *Node) ([]int, []int, []int) {
	pre := make([]int, 0)
	inor := make([]int, 0)
	post := make([]int, 0)

	st := &CStack{}
	st.Push(t)

	for !st.IsEmpty() {
		t := st.Top()
		if t.num == 1 {
			pre = append(pre, t.node.Val)
			t.num++
			if t.node.Left != nil {
				st.Push(t.node.Left)
			}
		} else if t.num == 2 {
			inor = append(inor, t.node.Val)
			t.num++
			if t.node.Right != nil {
				st.Push(t.node.Right)
			}
		} else {
			tmp, _ := st.Pop()
			post = append(post, tmp.node.Val)
		}
	}
	return pre, inor, post
}