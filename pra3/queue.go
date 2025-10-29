package main

type Queue struct {
	Items []*Node
}

func (q *Queue) Enqueue(t *Node) {
	q.Items = append(q.Items, t)
}

func (q *Queue) IsEmpty() bool {
	return len(q.Items) == 0
}

func (q *Queue) Size() int {
	return len(q.Items)
}

func (q *Queue) Dequeue() (*Node, bool) {
	if q.IsEmpty() {
		return nil, false
	}

	val := q.Items[0]
	q.Items = q.Items[1:]
	return val, true
}