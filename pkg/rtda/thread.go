package rtda

import "fmt"

const maxStackSize = 512

// Stack 是 JVM 线程栈，由若干 Frame 组成。
type Stack struct {
	maxSize uint
	size    uint
	top     *Frame
}

func newStack(maxSize uint) *Stack {
	return &Stack{maxSize: maxSize}
}

// push 将新帧压栈。
func (s *Stack) push(frame *Frame) {
	if s.size >= s.maxSize {
		panic(fmt.Errorf("java.lang.StackOverflowError"))
	}
	frame.lower = s.top
	s.top = frame
	s.size++
}

// pop 弹出栈顶帧。
func (s *Stack) pop() *Frame {
	if s.top == nil {
		panic("jvm stack is empty!")
	}
	top := s.top
	s.top = top.lower
	top.lower = nil
	s.size--
	return top
}

// peek 返回当前栈顶帧（不弹出）。
func (s *Stack) peek() *Frame {
	if s.top == nil {
		panic("jvm stack is empty!")
	}
	return s.top
}

// Thread 代表一个 JVM 执行线程，包含 PC 寄存器和 JVM 栈。
type Thread struct {
	pc    int
	stack *Stack
}

// NewThread 创建一个新线程。
func NewThread() *Thread {
	return &Thread{stack: newStack(maxStackSize)}
}

// PC 返回当前程序计数器的值。
func (t *Thread) PC() int {
	return t.pc
}

// SetPC 设置程序计数器的值。
func (t *Thread) SetPC(pc int) {
	t.pc = pc
}

// PushFrame 将栈帧压入线程栈。
func (t *Thread) PushFrame(frame *Frame) {
	t.stack.push(frame)
}

// PopFrame 从线程栈弹出栈帧。
func (t *Thread) PopFrame() *Frame {
	return t.stack.pop()
}

// CurrentFrame 返回当前正在执行的栈帧。
func (t *Thread) CurrentFrame() *Frame {
	return t.stack.peek()
}

// IsStackEmpty 返回线程栈是否为空（用于解释器循环终止判断）。
func (t *Thread) IsStackEmpty() bool {
	return t.stack.size == 0
}

// NewFrame 创建一个新栈帧（Phase 3 后关联到具体 Method）。
func (t *Thread) NewFrame(maxLocals, maxStack uint) *Frame {
	return newFrame(t, maxLocals, maxStack)
}
