import (
	"strings"
	"strconv"
)

type Stack struct {
	stack []string
}

func NewStack() Stack {
	return Stack{
		stack: make([]string, 0, 0),
	}
}

func (s *Stack) Push(b string) {
	s.stack = append(s.stack, b)
}

func (s *Stack) Pop() {
	if (len(s.stack) != 0) {
		s.stack = s.stack[:(len(s.stack) - 1)]
	}
}

func (s *Stack) Top() string {
	return s.stack[len(s.stack) - 1]
}

func evalRPN(tokens []string) int {
	st := NewStack()
	for _, val := range tokens {
		switch val {
			case "+":
				first := st.Top()
				st.Pop()
				second := st.Top()
				st.Pop()
				f, err := strconv.Atoi(first)
				if err != nil {
					panic("a")
				}
				s, err := strconv.Atoi(second)
				if err != nil {
					panic("a")
				}
				st.Push(strconv.Itoa(f + s))
			case "-":
				first := st.Top()
				st.Pop()
				second := st.Top()
				st.Pop()
				f, err := strconv.Atoi(first)
				if err != nil {
					panic("a")
				}
				s, err := strconv.Atoi(second)
				if err != nil {
					panic("a")
				}
				st.Push(strconv.Itoa(s - f))
			case "*":
				first := st.Top()
				st.Pop()
				second := st.Top()
				st.Pop()
				f, err := strconv.Atoi(first)
				if err != nil {
					panic("a")
				}
				s, err := strconv.Atoi(second)
				if err != nil {
					panic("a")
				}
				st.Push(strconv.Itoa(f * s))
			case "/":
				first := st.Top()
				st.Pop()
				second := st.Top()
				st.Pop()
				f, err := strconv.Atoi(first)
				if err != nil {
					panic("a")
				}
				s, err := strconv.Atoi(second)
				if err != nil {
					panic("a")
				}
				st.Push(strconv.Itoa(s / f))
			default:
				st.Push(val)
		}
	}
	ret, err := strconv.Atoi(st.Top())
	if err != nil {
		panic(1)
	}
	return ret
}
