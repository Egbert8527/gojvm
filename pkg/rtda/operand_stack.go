package rtda

import "math"

// OperandStack 是操作数栈，大小在方法调用时确定（Code 属性中的 max_stack）。
type OperandStack struct {
	size  uint
	slots []Slot
}

// NewOperandStack 创建指定容量的操作数栈。
func NewOperandStack(maxStack uint) *OperandStack {
	if maxStack > 0 {
		return &OperandStack{slots: make([]Slot, maxStack)}
	}
	return &OperandStack{}
}

func (s *OperandStack) PushInt(val int32) {
	s.slots[s.size].num = val
	s.size++
}
func (s *OperandStack) PopInt() int32 {
	s.size--
	return s.slots[s.size].num
}

func (s *OperandStack) PushFloat(val float32) {
	bits := math.Float32bits(val)
	s.slots[s.size].num = int32(bits)
	s.size++
}
func (s *OperandStack) PopFloat() float32 {
	s.size--
	bits := uint32(s.slots[s.size].num)
	return math.Float32frombits(bits)
}

func (s *OperandStack) PushLong(val int64) {
	s.slots[s.size].num = int32(val >> 32)
	s.slots[s.size+1].num = int32(val)
	s.size += 2
}
func (s *OperandStack) PopLong() int64 {
	s.size -= 2
	hi := int64(s.slots[s.size].num)
	lo := int64(uint32(s.slots[s.size+1].num))
	return hi<<32 | lo
}

func (s *OperandStack) PushDouble(val float64) {
	bits := math.Float64bits(val)
	s.PushLong(int64(bits))
}
func (s *OperandStack) PopDouble() float64 {
	bits := uint64(s.PopLong())
	return math.Float64frombits(bits)
}

func (s *OperandStack) PushRef(ref interface{}) {
	s.slots[s.size].ref = ref
	s.size++
}
func (s *OperandStack) PopRef() interface{} {
	s.size--
	ref := s.slots[s.size].ref
	s.slots[s.size].ref = nil // 避免内存泄漏
	return ref
}

// PushSlot / PopSlot 用于 dup 等需要整体复制 slot 的指令。
func (s *OperandStack) PushSlot(slot Slot) {
	s.slots[s.size] = slot
	s.size++
}
func (s *OperandStack) PopSlot() Slot {
	s.size--
	return s.slots[s.size]
}

// IsEmpty 返回操作数栈是否为空。
func (s *OperandStack) IsEmpty() bool {
	return s.size == 0
}
