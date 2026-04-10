package rtda

import "math"

// Slot 是局部变量表和操作数栈中的基本存储单元。
// int/float/ref 占 1 个 slot，long/double 占 2 个 slot（低位在前）。
type Slot struct {
	num int32
	ref interface{} // Phase 3 替换为 *heap.Object
}

// LocalVars 是局部变量表，大小在方法调用时确定（Code 属性中的 max_locals）。
type LocalVars []Slot

// NewLocalVars 创建指定大小的局部变量表。
func NewLocalVars(maxLocals uint) LocalVars {
	if maxLocals > 0 {
		return make(LocalVars, maxLocals)
	}
	return nil
}

func (lv LocalVars) SetInt(index uint, val int32) {
	lv[index].num = val
}
func (lv LocalVars) GetInt(index uint) int32 {
	return lv[index].num
}

func (lv LocalVars) SetFloat(index uint, val float32) {
	bits := math.Float32bits(val)
	lv[index].num = int32(bits)
}
func (lv LocalVars) GetFloat(index uint) float32 {
	bits := uint32(lv[index].num)
	return math.Float32frombits(bits)
}

// long/double 占 2 个 slot（高 32 位在 index，低 32 位在 index+1）
func (lv LocalVars) SetLong(index uint, val int64) {
	lv[index].num = int32(val >> 32)
	lv[index+1].num = int32(val)
}
func (lv LocalVars) GetLong(index uint) int64 {
	hi := int64(lv[index].num)
	lo := int64(uint32(lv[index+1].num))
	return hi<<32 | lo
}

func (lv LocalVars) SetDouble(index uint, val float64) {
	bits := math.Float64bits(val)
	lv.SetLong(index, int64(bits))
}
func (lv LocalVars) GetDouble(index uint) float64 {
	bits := uint64(lv.GetLong(index))
	return math.Float64frombits(bits)
}

func (lv LocalVars) SetRef(index uint, ref interface{}) {
	lv[index].ref = ref
}
func (lv LocalVars) GetRef(index uint) interface{} {
	return lv[index].ref
}
