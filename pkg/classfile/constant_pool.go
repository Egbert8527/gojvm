package classfile

import "fmt"

// ConstantPool 是常量池，索引从 1 开始（索引 0 无效）。
type ConstantPool []ConstantInfo

func readConstantPool(reader *ClassReader) ConstantPool {
	cpCount := int(reader.readUint16())
	cp := make(ConstantPool, cpCount)
	// 常量池索引从 1 开始；long/double 类型占用两个槽位
	for i := 1; i < cpCount; i++ {
		cp[i] = readConstantInfo(reader, cp)
		switch cp[i].(type) {
		case *ConstantLongInfo, *ConstantDoubleInfo:
			i++ // long/double 占两个索引
		}
	}
	return cp
}

// getConstantInfo 按索引获取常量，越界时 panic。
func (cp ConstantPool) getConstantInfo(index uint16) ConstantInfo {
	if cpInfo := cp[index]; cpInfo != nil {
		return cpInfo
	}
	panic(fmt.Errorf("invalid constant pool index: %d", index))
}

// getNameAndType 返回 NameAndType 常量的 name 和 descriptor。
func (cp ConstantPool) getNameAndType(index uint16) (string, string) {
	ntInfo := cp.getConstantInfo(index).(*ConstantNameAndTypeInfo)
	name := cp.getUtf8(ntInfo.NameIndex)
	descriptor := cp.getUtf8(ntInfo.DescriptorIndex)
	return name, descriptor
}

// getClassName 返回 Class 常量的类名。
func (cp ConstantPool) getClassName(index uint16) string {
	classInfo := cp.getConstantInfo(index).(*ConstantClassInfo)
	return cp.getUtf8(classInfo.NameIndex)
}

// getUtf8 返回 Utf8 常量的字符串值。
func (cp ConstantPool) getUtf8(index uint16) string {
	utf8Info := cp.getConstantInfo(index).(*ConstantUtf8Info)
	return utf8Info.str
}

// ConstantInfo 是所有常量类型的接口。
type ConstantInfo interface {
	readInfo(reader *ClassReader)
}

// 常量池 tag 值
const (
	ConstTagUtf8               = 1
	ConstTagInteger            = 3
	ConstTagFloat              = 4
	ConstTagLong               = 5
	ConstTagDouble             = 6
	ConstTagClass              = 7
	ConstTagString             = 8
	ConstTagFieldref           = 9
	ConstTagMethodref          = 10
	ConstTagInterfaceMethodref = 11
	ConstTagNameAndType        = 12
	ConstTagMethodHandle       = 15
	ConstTagMethodType         = 16
	ConstTagInvokeDynamic      = 18
)

func readConstantInfo(reader *ClassReader, cp ConstantPool) ConstantInfo {
	tag := reader.readUint8()
	c := newConstantInfo(tag, cp)
	c.readInfo(reader)
	return c
}

func newConstantInfo(tag uint8, cp ConstantPool) ConstantInfo {
	switch tag {
	case ConstTagInteger:
		return &ConstantIntegerInfo{}
	case ConstTagFloat:
		return &ConstantFloatInfo{}
	case ConstTagLong:
		return &ConstantLongInfo{}
	case ConstTagDouble:
		return &ConstantDoubleInfo{}
	case ConstTagUtf8:
		return &ConstantUtf8Info{}
	case ConstTagString:
		return &ConstantStringInfo{cp: cp}
	case ConstTagClass:
		return &ConstantClassInfo{cp: cp}
	case ConstTagFieldref:
		return &ConstantMemberrefInfo{cp: cp}
	case ConstTagMethodref:
		return &ConstantMemberrefInfo{cp: cp}
	case ConstTagInterfaceMethodref:
		return &ConstantMemberrefInfo{cp: cp}
	case ConstTagNameAndType:
		return &ConstantNameAndTypeInfo{}
	case ConstTagMethodHandle:
		return &ConstantMethodHandleInfo{}
	case ConstTagMethodType:
		return &ConstantMethodTypeInfo{}
	case ConstTagInvokeDynamic:
		return &ConstantInvokeDynamicInfo{}
	default:
		panic(fmt.Errorf("unsupported constant tag: %d", tag))
	}
}

// --- 各类常量类型定义（占位，Phase 1 逐步实现细节）---

type ConstantIntegerInfo struct{ Val int32 }
type ConstantFloatInfo struct{ Val float32 }
type ConstantLongInfo struct{ Val int64 }
type ConstantDoubleInfo struct{ Val float64 }

type ConstantUtf8Info struct{ str string }
type ConstantStringInfo struct {
	cp    ConstantPool
	Index uint16
}
type ConstantClassInfo struct {
	cp        ConstantPool
	NameIndex uint16
}
type ConstantMemberrefInfo struct {
	cp               ConstantPool
	ClassIndex       uint16
	NameAndTypeIndex uint16
}
type ConstantNameAndTypeInfo struct {
	NameIndex       uint16
	DescriptorIndex uint16
}
type ConstantMethodHandleInfo struct {
	ReferenceKind  uint8
	ReferenceIndex uint16
}
type ConstantMethodTypeInfo struct{ DescriptorIndex uint16 }
type ConstantInvokeDynamicInfo struct {
	BootstrapMethodAttrIndex uint16
	NameAndTypeIndex         uint16
}

func (c *ConstantIntegerInfo) readInfo(r *ClassReader) {
	c.Val = int32(r.readUint32())
}
func (c *ConstantFloatInfo) readInfo(r *ClassReader) {
	c.Val = float32(r.readUint32())
}
func (c *ConstantLongInfo) readInfo(r *ClassReader) {
	hi := uint64(r.readUint32())
	lo := uint64(r.readUint32())
	c.Val = int64(hi<<32 | lo)
}
func (c *ConstantDoubleInfo) readInfo(r *ClassReader) {
	hi := uint64(r.readUint32())
	lo := uint64(r.readUint32())
	c.Val = float64(hi<<32 | lo)
}
func (c *ConstantUtf8Info) readInfo(r *ClassReader) {
	length := uint32(r.readUint16())
	bytes := r.readBytes(length)
	c.str = string(bytes)
}
func (c *ConstantStringInfo) readInfo(r *ClassReader) { c.Index = r.readUint16() }
func (c *ConstantClassInfo) readInfo(r *ClassReader)  { c.NameIndex = r.readUint16() }
func (c *ConstantNameAndTypeInfo) readInfo(r *ClassReader) {
	c.NameIndex = r.readUint16()
	c.DescriptorIndex = r.readUint16()
}
func (c *ConstantMemberrefInfo) readInfo(r *ClassReader) {
	c.ClassIndex = r.readUint16()
	c.NameAndTypeIndex = r.readUint16()
}
func (c *ConstantMethodHandleInfo) readInfo(r *ClassReader) {
	c.ReferenceKind = r.readUint8()
	c.ReferenceIndex = r.readUint16()
}
func (c *ConstantMethodTypeInfo) readInfo(r *ClassReader) { c.DescriptorIndex = r.readUint16() }
func (c *ConstantInvokeDynamicInfo) readInfo(r *ClassReader) {
	c.BootstrapMethodAttrIndex = r.readUint16()
	c.NameAndTypeIndex = r.readUint16()
}
