// Package base 定义字节码指令的核心接口和读取工具。
package base

import "github.com/hedongyang/gojvm/pkg/rtda"

// Instruction 是所有字节码指令的统一接口。
type Instruction interface {
	// FetchOperands 从字节码流中读取指令操作数。
	FetchOperands(reader *BytecodeReader)
	// Execute 在给定栈帧上执行指令逻辑。
	Execute(frame *rtda.Frame)
}

// NoOperandsInstruction 是无操作数指令的基类（nop, iadd, return 等）。
type NoOperandsInstruction struct{}

func (i *NoOperandsInstruction) FetchOperands(_ *BytecodeReader) {}

// BranchInstruction 是含分支偏移量的跳转指令基类（goto, if* 等）。
type BranchInstruction struct {
	Offset int
}

func (i *BranchInstruction) FetchOperands(reader *BytecodeReader) {
	i.Offset = int(reader.ReadInt16())
}

// Index8Instruction 是操作数为 uint8 索引的指令基类（iload, istore 等）。
type Index8Instruction struct {
	Index uint
}

func (i *Index8Instruction) FetchOperands(reader *BytecodeReader) {
	i.Index = uint(reader.ReadUint8())
}

// Index16Instruction 是操作数为 uint16 索引的指令基类（getstatic, invokevirtual 等）。
type Index16Instruction struct {
	Index uint
}

func (i *Index16Instruction) FetchOperands(reader *BytecodeReader) {
	i.Index = uint(reader.ReadUint16())
}

// Branch 将当前帧的下一个 PC 修改为分支目标地址。
func Branch(frame *rtda.Frame, offset int) {
	pc := frame.Thread().PC()
	nextPC := pc + offset
	frame.SetNextPC(nextPC)
}
