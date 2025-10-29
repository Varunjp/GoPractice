package main

type Stack struct {
	Items []*Node
}

func (s *Stack) Push(node *Node) {
	s.Items = append(s.Items, node)
}

func (s *Stack) IsEmpty() bool {
	return len(s.Items) == 0
}

func (s *Stack) Pop() (*Node, bool) {
	if s.IsEmpty() {
		return nil, false
	}

	val := s.Items[len(s.Items)-1]
	s.Items = s.Items[:len(s.Items)-1]
	return val, true
}

func (s *Stack) Top() *Node {
	if s.IsEmpty() {
		return nil
	}
	val := s.Items[len(s.Items)-1]
	return val
}