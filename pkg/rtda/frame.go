package rtda

// Frame 是 JVM 栈帧，表示一次方法调用的执行上下文。
// 包含局部变量表、操作数栈，以及指向所属线程的引用。
type Frame struct {
	lower        *Frame // 链表：下方的栈帧
	localVars    LocalVars
	operandStack *OperandStack
	thread       *Thread
	// nextPC 是下一条要执行的指令地址（在解释器 Execute 后更新）
	nextPC int
}

func newFrame(thread *Thread, maxLocals, maxStack uint) *Frame {
	return &Frame{
		thread:       thread,
		localVars:    NewLocalVars(maxLocals),
		operandStack: NewOperandStack(maxStack),
	}
}

// Thread 返回该帧所属的线程。
func (f *Frame) Thread() *Thread {
	return f.thread
}

// LocalVars 返回局部变量表。
func (f *Frame) LocalVars() LocalVars {
	return f.localVars
}

// OperandStack 返回操作数栈。
func (f *Frame) OperandStack() *OperandStack {
	return f.operandStack
}

// NextPC 返回下一条指令的 PC 值。
func (f *Frame) NextPC() int {
	return f.nextPC
}

// SetNextPC 设置下一条指令的 PC 值（由解释器在执行控制转移指令后调用）。
func (f *Frame) SetNextPC(nextPC int) {
	f.nextPC = nextPC
}
