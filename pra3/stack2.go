package main

type cNode struct {
	node *Node
	num  int
}

type CStack struct {
	Items []*cNode
}

func (cs *CStack) Push(t *Node) {
	cn := &cNode{node: t, num: 1}
	cs.Items = append(cs.Items, cn)
}

func (cs *CStack) IsEmpty() bool {
	return len(cs.Items) == 0
}

func (cs *CStack) Pop() (*cNode, bool) {
	if cs.IsEmpty() {
		return nil, false
	}
	val := cs.Items[len(cs.Items)-1]
	cs.Items = cs.Items[:len(cs.Items)-1]
	return val, true
}

func (cs *CStack) Top() *cNode {
	if cs.IsEmpty() {
		return nil
	}
	val := cs.Items[len(cs.Items)-1]
	return val
}