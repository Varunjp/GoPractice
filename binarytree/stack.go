package main

type Stack struct {
	Items []*Node
}

func (s *Stack) Push(data *Node) {
	s.Items = append(s.Items, data)
}

func (s *Stack) Pop() (*Node, bool) {
	if s.IsEmpty() {
		return nil, false
	}

	t := s.Items[len(s.Items)-1]
	s.Items = s.Items[:len(s.Items)-1]
	return t, true
}

func (s *Stack) IsEmpty() bool {
	return len(s.Items) == 0
}

func (s *Stack) Top() *Node {
	if s.IsEmpty() {
		return nil
	}
	t := s.Items[len(s.Items)-1]
	return t
}