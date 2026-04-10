package classfile

// MemberInfo 表示字段或方法的公共结构（FieldInfo / MethodInfo 共用）。
type MemberInfo struct {
	cp          ConstantPool
	AccessFlags uint16
	NameIndex   uint16
	DescIndex   uint16
	Attributes  []AttributeInfo
}

func readMembers(reader *ClassReader, cp ConstantPool) []*MemberInfo {
	count := reader.readUint16()
	members := make([]*MemberInfo, count)
	for i := range members {
		members[i] = readMember(reader, cp)
	}
	return members
}

func readMember(reader *ClassReader, cp ConstantPool) *MemberInfo {
	return &MemberInfo{
		cp:          cp,
		AccessFlags: reader.readUint16(),
		NameIndex:   reader.readUint16(),
		DescIndex:   reader.readUint16(),
		Attributes:  readAttributes(reader, cp),
	}
}

// Name 返回字段或方法的简单名称。
func (m *MemberInfo) Name() string {
	return m.cp.getUtf8(m.NameIndex)
}

// Descriptor 返回字段或方法的描述符（如 "(Ljava/lang/String;)V"）。
func (m *MemberInfo) Descriptor() string {
	return m.cp.getUtf8(m.DescIndex)
}

// CodeAttribute 返回方法的 Code 属性（字段返回 nil）。
func (m *MemberInfo) CodeAttribute() *CodeAttribute {
	for _, attrInfo := range m.Attributes {
		if code, ok := attrInfo.(*CodeAttribute); ok {
			return code
		}
	}
	return nil
}
