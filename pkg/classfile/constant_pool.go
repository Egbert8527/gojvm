package classfile

import (
	"fmt"
	"strings"
)

// ConstantPool 是常量池，索引从 1 开始（索引 0 无效）。
type ConstantPool []ConstantInfo

// String 返回 javap 风格的常量池文本。
func (cp ConstantPool) String() string {
	var b strings.Builder
	fmt.Fprintln(&b, "Constant pool:")
	for i := 1; i < len(cp); i++ {
		c := cp[i]
		if c == nil {
			continue // long/double 占位
		}
		switch v := c.(type) {
		case *ConstantUtf8Info:
			fmt.Fprintf(&b, "  #%d = %-18s %s\n", i, "Utf8", v.str)
		case *ConstantIntegerInfo:
			fmt.Fprintf(&b, "  #%d = %-18s %d\n", i, "Integer", v.Val)
		case *ConstantFloatInfo:
			fmt.Fprintf(&b, "  #%d = %-18s %f\n", i, "Float", v.Val)
		case *ConstantLongInfo:
			fmt.Fprintf(&b, "  #%d = %-18s %d\n", i, "Long", v.Val)
		case *ConstantDoubleInfo:
			fmt.Fprintf(&b, "  #%d = %-18s %f\n", i, "Double", v.Val)
		case *ConstantStringInfo:
			fmt.Fprintf(&b, "  #%d = %-18s %-14s // %s\n", i, "String",
				fmt.Sprintf("#%d", v.Index),
				cp.getUtf8(v.Index))
		case *ConstantClassInfo:
			fmt.Fprintf(&b, "  #%d = %-18s %-14s // %s\n", i, "Class",
				fmt.Sprintf("#%d", v.NameIndex),
				cp.getUtf8(v.NameIndex))
		case *ConstantMemberrefInfo:
			var typeName string
			switch v.tag {
			case ConstTagFieldref:
				typeName = "Fieldref"
			case ConstTagMethodref:
				typeName = "Methodref"
			case ConstTagInterfaceMethodref:
				typeName = "InterfaceMethodref"
			default:
				typeName = "Memberref"
			}
			class := cp.getClassName(v.ClassIndex)
			name, desc := cp.getNameAndType(v.NameAndTypeIndex)
			fmt.Fprintf(&b, "  #%d = %-18s %-14s // %s.%s:%s\n", i, typeName,
				fmt.Sprintf("#%d.#%d", v.ClassIndex, v.NameAndTypeIndex),
				class, javapName(name), desc)
		case *ConstantNameAndTypeInfo:
			name := cp.getUtf8(v.NameIndex)
			desc := cp.getUtf8(v.DescriptorIndex)
			fmt.Fprintf(&b, "  #%d = %-18s %-14s // %s:%s\n", i, "NameAndType",
				fmt.Sprintf("#%d:#%d", v.NameIndex, v.DescriptorIndex),
				javapName(name), desc)
		case *ConstantMethodHandleInfo:
			fmt.Fprintf(&b, "  #%d = %-18s %d:%d\n", i, "MethodHandle",
				v.ReferenceKind, v.ReferenceIndex)
		case *ConstantMethodTypeInfo:
			fmt.Fprintf(&b, "  #%d = %-18s #%d\n", i, "MethodType", v.DescriptorIndex)
		case *ConstantInvokeDynamicInfo:
			fmt.Fprintf(&b, "  #%d = %-18s %d:%d\n", i, "InvokeDynamic",
				v.BootstrapMethodAttrIndex, v.NameAndTypeIndex)
		}
	}
	return b.String()
}

// javapName 对包含非标准标识符字符的名称加引号（如 <init>）。
func javapName(name string) string {
	for _, c := range name {
		if c == '<' || c == '>' || c == '-' || c == ' ' {
			return fmt.Sprintf("%q", name)
		}
	}
	return name
}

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
		return &ConstantMemberrefInfo{cp: cp, tag: tag}
	case ConstTagMethodref:
		return &ConstantMemberrefInfo{cp: cp, tag: tag}
	case ConstTagInterfaceMethodref:
		return &ConstantMemberrefInfo{cp: cp, tag: tag}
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

// --- 各类常量类型定义 ---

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
	tag              uint8 // 原始 tag：Fieldref / Methodref / InterfaceMethodref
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
