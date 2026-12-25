package structures

type Stack struct{ items []int }

func (s *Stack) Add(value int) {
	s.items = append(s.items, value)
}

func (s *Stack) Peek() (int, error) {
	if s.IsEmpty() {
		return 0, ErrEmpty
	}
	return s.items[s.Size()-1], nil
}

func (s *Stack) Take() (int, error) {
	value, err := s.Peek()
	if err != nil {
		return 0, err
	}
	s.items = s.items[:s.Size()-1]
	if s.IsEmpty() {
		s.items = nil
	}
	return value, nil
}

func (s *Stack) IsEmpty() bool { return s.Size() == 0 }
func (s *Stack) Size() int     { return len(s.items) }
