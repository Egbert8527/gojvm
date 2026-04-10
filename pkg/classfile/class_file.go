package classfile

import "fmt"

// ClassFile 表示一个解析后的 .class 文件结构。
// 对应 JVM 规范 §4.1 ClassFile structure。
type ClassFile struct {
	// magic 固定为 0xCAFEBABE
	Magic uint32
	// 次版本号
	MinorVersion uint16
	// 主版本号（如 52 对应 Java 8）
	MajorVersion uint16
	// 常量池（索引从 1 开始）
	ConstantPool ConstantPool
	// 访问标志
	AccessFlags uint16
	// 当前类在常量池中的索引
	ThisClass uint16
	// 父类在常量池中的索引（java.lang.Object 为 0）
	SuperClass uint16
	// 接口索引列表
	Interfaces []uint16
	// 字段表
	Fields []*MemberInfo
	// 方法表
	Methods []*MemberInfo
	// 属性表
	Attributes []AttributeInfo
}

// Parse 从字节数组解析 ClassFile。
func Parse(classData []byte) (cf *ClassFile, err error) {
	defer func() {
		if r := recover(); r != nil {
			var ok bool
			err, ok = r.(error)
			if !ok {
				err = fmt.Errorf("classfile parse error: %v", r)
			}
		}
	}()

	cr := &ClassReader{data: classData}
	cf = &ClassFile{}
	cf.read(cr)
	return
}

func (cf *ClassFile) read(reader *ClassReader) {
	cf.Magic = reader.readUint32()
	cf.MinorVersion = reader.readUint16()
	cf.MajorVersion = reader.readUint16()
	cf.ConstantPool = readConstantPool(reader)
	cf.AccessFlags = reader.readUint16()
	cf.ThisClass = reader.readUint16()
	cf.SuperClass = reader.readUint16()
	cf.Interfaces = reader.readUint16s()
	cf.Fields = readMembers(reader, cf.ConstantPool)
	cf.Methods = readMembers(reader, cf.ConstantPool)
	cf.Attributes = readAttributes(reader, cf.ConstantPool)
}

// ClassName 返回当前类的全限定名（如 "java/lang/Object"）。
func (cf *ClassFile) ClassName() string {
	return cf.ConstantPool.getClassName(cf.ThisClass)
}

// SuperClassName 返回父类的全限定名。
func (cf *ClassFile) SuperClassName() string {
	if cf.SuperClass > 0 {
		return cf.ConstantPool.getClassName(cf.SuperClass)
	}
	return ""
}

// InterfaceNames 返回所有接口的全限定名列表。
func (cf *ClassFile) InterfaceNames() []string {
	names := make([]string, len(cf.Interfaces))
	for i, idx := range cf.Interfaces {
		names[i] = cf.ConstantPool.getClassName(idx)
	}
	return names
}
