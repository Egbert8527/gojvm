package classfile

// AttributeInfo 是所有属性类型的接口。
type AttributeInfo interface {
	readInfo(reader *ClassReader)
}

func readAttributes(reader *ClassReader, cp ConstantPool) []AttributeInfo {
	count := reader.readUint16()
	attrs := make([]AttributeInfo, count)
	for i := range attrs {
		attrs[i] = readAttribute(reader, cp)
	}
	return attrs
}

func readAttribute(reader *ClassReader, cp ConstantPool) AttributeInfo {
	attrNameIndex := reader.readUint16()
	attrName := cp.getUtf8(attrNameIndex)
	attrLen := reader.readUint32()
	attrInfo := newAttributeInfo(attrName, attrLen, cp)
	attrInfo.readInfo(reader)
	return attrInfo
}

func newAttributeInfo(attrName string, attrLen uint32, cp ConstantPool) AttributeInfo {
	switch attrName {
	case "Code":
		return &CodeAttribute{cp: cp}
	case "ConstantValue":
		return &ConstantValueAttribute{}
	case "Deprecated":
		return &DeprecatedAttribute{}
	case "Exceptions":
		return &ExceptionsAttribute{}
	case "LineNumberTable":
		return &LineNumberTableAttribute{}
	case "LocalVariableTable":
		return &LocalVariableTableAttribute{}
	case "SourceFile":
		return &SourceFileAttribute{cp: cp}
	case "Synthetic":
		return &SyntheticAttribute{}
	default:
		return &UnparsedAttribute{name: attrName, length: attrLen}
	}
}

// CodeAttribute 是方法的 Code 属性，包含字节码和异常表。
type CodeAttribute struct {
	cp             ConstantPool
	MaxStack       uint16
	MaxLocals      uint16
	Code           []byte
	ExceptionTable []*ExceptionTableEntry
	Attributes     []AttributeInfo
}

// ExceptionTableEntry 表示异常处理表中的一条记录。
type ExceptionTableEntry struct {
	StartPC   uint16
	EndPC     uint16
	HandlerPC uint16
	CatchType uint16
}

func (a *CodeAttribute) readInfo(reader *ClassReader) {
	a.MaxStack = reader.readUint16()
	a.MaxLocals = reader.readUint16()
	codeLength := reader.readUint32()
	a.Code = reader.readBytes(codeLength)
	a.ExceptionTable = readExceptionTable(reader)
	a.Attributes = readAttributes(reader, a.cp)
}

func readExceptionTable(reader *ClassReader) []*ExceptionTableEntry {
	count := reader.readUint16()
	table := make([]*ExceptionTableEntry, count)
	for i := range table {
		table[i] = &ExceptionTableEntry{
			StartPC:   reader.readUint16(),
			EndPC:     reader.readUint16(),
			HandlerPC: reader.readUint16(),
			CatchType: reader.readUint16(),
		}
	}
	return table
}

// ConstantValueAttribute 表示字段的常量值属性。
type ConstantValueAttribute struct {
	ConstantValueIndex uint16
}

func (a *ConstantValueAttribute) readInfo(reader *ClassReader) {
	a.ConstantValueIndex = reader.readUint16()
}

// DeprecatedAttribute 标记已废弃的类/字段/方法。
type DeprecatedAttribute struct{}

func (a *DeprecatedAttribute) readInfo(_ *ClassReader) {}

// ExceptionsAttribute 声明方法可能抛出的受检异常。
type ExceptionsAttribute struct {
	ExceptionIndexTable []uint16
}

func (a *ExceptionsAttribute) readInfo(reader *ClassReader) {
	a.ExceptionIndexTable = reader.readUint16s()
}

// LineNumberTableAttribute 存储字节码偏移量到源码行号的映射。
type LineNumberTableAttribute struct {
	LineNumberTable []*LineNumberTableEntry
}

type LineNumberTableEntry struct {
	StartPC    uint16
	LineNumber uint16
}

func (a *LineNumberTableAttribute) readInfo(reader *ClassReader) {
	count := reader.readUint16()
	a.LineNumberTable = make([]*LineNumberTableEntry, count)
	for i := range a.LineNumberTable {
		a.LineNumberTable[i] = &LineNumberTableEntry{
			StartPC:    reader.readUint16(),
			LineNumber: reader.readUint16(),
		}
	}
}

// LocalVariableTableAttribute 存储局部变量表调试信息。
type LocalVariableTableAttribute struct {
	LocalVariableTable []*LocalVariableTableEntry
}

type LocalVariableTableEntry struct {
	StartPC         uint16
	Length          uint16
	NameIndex       uint16
	DescriptorIndex uint16
	Index           uint16
}

func (a *LocalVariableTableAttribute) readInfo(reader *ClassReader) {
	count := reader.readUint16()
	a.LocalVariableTable = make([]*LocalVariableTableEntry, count)
	for i := range a.LocalVariableTable {
		a.LocalVariableTable[i] = &LocalVariableTableEntry{
			StartPC:         reader.readUint16(),
			Length:          reader.readUint16(),
			NameIndex:       reader.readUint16(),
			DescriptorIndex: reader.readUint16(),
			Index:           reader.readUint16(),
		}
	}
}

// SourceFileAttribute 存储源文件名。
type SourceFileAttribute struct {
	cp              ConstantPool
	SourceFileIndex uint16
}

func (a *SourceFileAttribute) readInfo(reader *ClassReader) {
	a.SourceFileIndex = reader.readUint16()
}

func (a *SourceFileAttribute) FileName() string {
	return a.cp.getUtf8(a.SourceFileIndex)
}

// SyntheticAttribute 标记编译器生成的成员。
type SyntheticAttribute struct{}

func (a *SyntheticAttribute) readInfo(_ *ClassReader) {}

// UnparsedAttribute 是暂不解析的属性的占位符，直接跳过数据。
type UnparsedAttribute struct {
	name   string
	length uint32
	info   []byte
}

func (a *UnparsedAttribute) readInfo(reader *ClassReader) {
	a.info = reader.readBytes(a.length)
}
