package main

func IterativePreOrder(n *Node) []int {
	result := make([]int, 0)
	if n == nil {
		return result
	}
	st := &Stack{}
	st.Push(n)
	for !st.IsEmpty() {
		t, _ := st.Pop()
		result = append(result, t.Val)
		if t.Right != nil {
			st.Push(t.Right)
		}
		if t.Left != nil {
			st.Push(t.Left)
		}
	}
	return result
}

func ItreativeInorder(n *Node) []int {
	result := make([]int, 0)
	st := &Stack{}
	if n == nil {
		return result
	}

	for true {
		if n != nil {
			st.Push(n)
			n = n.Left
		} else {
			if st.IsEmpty() {
				break
			}
			t, _ := st.Pop()
			result = append(result, t.Val)
			n = t.Right
		}
	}
	return result
}

func ItreativePostOrder(n *Node) []int {
	result := make([]int, 0)
	if n == nil {
		return result
	}
	st1 := &Stack{}
	st2 := &Stack{}
	st1.Push(n)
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
		result = append(result, t.Val)
	}
	return result
}

func ItreativePostOneStack(n *Node) []int {
	result := make([]int, 0)
	if n == nil {
		return result
	}
	st := &Stack{}
	cur := n
	for cur != nil || !st.IsEmpty() {
		if cur != nil {
			st.Push(cur)
			cur = cur.Left
		} else {
			temp := st.Top().Right
			if temp == nil {
				t1, _ := st.Pop()
				result = append(result, t1.Val)
				for !st.IsEmpty() && t1 == st.Top().Right {
					t1, _ = st.Pop()
					result = append(result, t1.Val)
				}
			} else {
				cur = temp
			}
		}
	}
	return result
}

func InorderPostOrderPreOrder(n *Node) ([]int, []int, []int) {
	preOrder := make([]int, 0)
	postOrder := make([]int, 0)
	InOrder := make([]int, 0)

	if n == nil {
		return preOrder, postOrder, InOrder
	}

	cs := &CStack{}
	cs.Push(&Custom{node: n, num: 1})
	for !cs.IsEmpty() {
		temp, _ := cs.Pop()

		if temp.num == 1 {
			preOrder = append(preOrder, temp.node.Val)
			temp.num++
			cs.Push(temp)
			if temp.node.Left != nil {
				cs.Push(&Custom{node: temp.node.Left, num: 1})
			}
		} else if temp.num == 2 {
			InOrder = append(InOrder, temp.node.Val)
			temp.num++
			cs.Push(temp)
			if temp.node.Right != nil {
				cs.Push(&Custom{node: temp.node.Right, num: 1})
			}
		} else {
			postOrder = append(postOrder, temp.node.Val)
		}
	}
	return preOrder, postOrder, InOrder
}

func HeightOfTree(n *Node) int {
	if n == nil {
		return 0
	}

	lh := HeightOfTree(n.Left)
	rh := HeightOfTree(n.Right)

	return 1 + max(lh, rh)
}