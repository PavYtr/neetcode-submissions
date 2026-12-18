type MinStack struct {
	stack []int
	mnStack []int
}

func Constructor() MinStack {
	return MinStack{
		stack: make([]int, 0, 0),
		mnStack: make([]int, 0, 0),
	}
}

func (this *MinStack) Push(val int) {
	this.stack = append(this.stack, val)
	if len(this.mnStack) == 0 {
		this.mnStack = append(this.mnStack, val)
	} else {
		this.mnStack = append(this.mnStack, min(this.mnStack[len(this.mnStack) - 1], val))
	}
}

func (this *MinStack) Pop() {
	this.stack = this.stack[:(len(this.stack) - 1)]
	this.mnStack = this.mnStack[:(len(this.mnStack) - 1)]
}

func (this *MinStack) Top() int {
	return this.stack[len(this.stack) - 1]
}

func (this *MinStack) GetMin() int {
	return this.mnStack[len(this.mnStack) - 1]
}
