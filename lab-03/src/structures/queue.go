package structures

type Queue struct{ items []int }

func (q *Queue) Add(value int) {
	q.items = append(q.items, value)
}

func (q *Queue) Peek() (int, error) {
	if q.IsEmpty() {
		return 0, ErrEmpty
	}
	return q.items[0], nil
}

func (q *Queue) Take() (int, error) {
	value, err := q.Peek()
	if err != nil {
		return 0, err
	}
	q.items = q.items[1:]
	if q.IsEmpty() {
		q.items = nil
	}
	return value, nil
}

func (q *Queue) IsEmpty() bool { return q.Size() == 0 }
func (q *Queue) Size() int     { return len(q.items) }
