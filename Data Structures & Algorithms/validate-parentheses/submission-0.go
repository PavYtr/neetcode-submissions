type stack[T any] struct {
	items []T
}

func (s *stack[T])Push(item T) {
	s.items = append(s.items, item)
}

func (s *stack[T])Pop() (T, bool){
	var zero T
	if len(s.items) == 0 {
		return zero, false
	} 
	
	item := s.items[len(s.items) - 1]
	s.items = s.items[:len(s.items) - 1]
	return item, true
}

func (s *stack[T])isEmpty() bool {
	if len(s.items) != 0 {
		return false
	}
	return true
}

func isValid(s string) bool {
    var st stack[byte]
	pairs := map[byte]byte{
		')': '(',
		']': '[',
		'}': '{',
	}
	for i := range s {
		if s[i] == '(' || s[i] == '{' || s[i] == '['{
			st.Push(s[i])
		} else {
			open, ok := st.Pop()
			if !ok || open != pairs[s[i]]{
				return false
			}
			
		}
	}
	return st.isEmpty()
}
