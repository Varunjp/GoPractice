package main

type Custom struct {
	node *Node
	num  int
}

type CStack struct {
	Items []*Custom
}

func (s *CStack) Push(data *Custom) {
	s.Items = append(s.Items, data)
}

func (s *CStack) Pop() (*Custom, bool) {
	if s.IsEmpty() {
		return nil, false
	}

	t := s.Items[len(s.Items)-1]
	s.Items = s.Items[:len(s.Items)-1]
	return t, true
}

func (s *CStack) IsEmpty() bool {
	return len(s.Items) == 0
}

func (s *CStack) Top() *Custom {
	if s.IsEmpty() {
		return nil
	}
	t := s.Items[len(s.Items)-1]
	return t
}