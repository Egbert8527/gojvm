package base

// BytecodeReader 是字节码流读取器，用于在 FetchOperands 阶段读取指令操作数。
type BytecodeReader struct {
	code []byte
	pc   int
}

// Reset 用新的字节码和 PC 值重置读取器（解释器主循环中每条指令前调用）。
func (r *BytecodeReader) Reset(code []byte, pc int) {
	r.code = code
	r.pc = pc
}

// PC 返回当前 PC 值。
func (r *BytecodeReader) PC() int {
	return r.pc
}

func (r *BytecodeReader) ReadUint8() uint8 {
	i := r.code[r.pc]
	r.pc++
	return i
}

func (r *BytecodeReader) ReadInt8() int8 {
	return int8(r.ReadUint8())
}

func (r *BytecodeReader) ReadUint16() uint16 {
	b1 := uint16(r.ReadUint8())
	b2 := uint16(r.ReadUint8())
	return b1<<8 | b2
}

func (r *BytecodeReader) ReadInt16() int16 {
	return int16(r.ReadUint16())
}

func (r *BytecodeReader) ReadInt32() int32 {
	b1 := int32(r.ReadUint8())
	b2 := int32(r.ReadUint8())
	b3 := int32(r.ReadUint8())
	b4 := int32(r.ReadUint8())
	return b1<<24 | b2<<16 | b3<<8 | b4
}

// ReadInt32s 读取 n 个 int32。
func (r *BytecodeReader) ReadInt32s(n int32) []int32 {
	ints := make([]int32, n)
	for i := range ints {
		ints[i] = r.ReadInt32()
	}
	return ints
}

// SkipPadding 跳过对齐填充字节（tableswitch/lookupswitch 使用）。
func (r *BytecodeReader) SkipPadding() {
	for r.pc%4 != 0 {
		r.ReadUint8()
	}
}
