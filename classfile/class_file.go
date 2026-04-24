package classfile

import (
	"fmt"
)

/*
https://docs.oracle.com/javase/specs/jvms/se8/html/jvms-4.html#jvms-4.1

	ClassFile {
		u4 magic;
		u2 minjor_version;
		u2 major_version;
		u2 constant_pool_count;
		cp_info costant_pool[constant_pool_count-1];
		u2 access_flags;
		u2 this_class;
		u2 super_class;
		u2 interfaces_count;
		u2 interfaces[interfaces_count];
		u2 fields_count;
		field_info fields[fields_count];
		u2 methods_count;
		method_info methods[methods_count];
		u2 attributes_count;
		attribute_info attributes[attributes_count];
	}

	cp_info {
		u1 tag;
		u1 info[];
	}

	field_info {
		u2 access_flags;
		u2 name_index;
		u2 descriptor_index;
		u2 attributes_count;
		attribute_info attributes[attributes_count];
	}

	method_info {
		u2 access_flags;
		u2 name_index;
		u2 descriptor_index;
		u2 attributes_count;
		attribute_info attributes[attributes_count];
	}

	attribute_info {
		u2 attribute_name_index;
		u4 attribute_length;
		u1 info[attribute_length]
	}
*/
type ClassFile struct {
	Magic            uint32 // 0xCAFEBABE
	MinorVersion     uint16
	MajorVersion     uint16
	ConstantPoolInfo []ConstantInfo
	AccessFlags      uint16
	ThisClass        uint16
	SuperClass       uint16
	Interfaces       []uint16
	Fields           []FieldInfo
	Methods          []MethodInfo
	Attributes       []AttributeInfo
}

func (cf *ClassFile) read(reader *ClassReader) {
	cf.readAndCheckMagic(reader)
	cf.readAndCheckVersions(reader)
	cf.ConstantPoolInfo = readConstantPool(reader)
	cf.AccessFlags = reader.ReadUint16()
	cf.ThisClass = reader.ReadUint16()
	cf.SuperClass = reader.ReadUint16()
	cf.Interfaces = reader.readUint16s()
	cf.Fields = readFields(reader)
	cf.Methods = readMethods(reader)
	cf.Attributes = readAttributes(reader)
}

func (cf *ClassFile) readAndCheckMagic(reader *ClassReader) {
	magin := reader.ReadUint32()
	if magin != 0xCAFEBABE {
		panic("Bad magic!")
	}
}

func (cf *ClassFile) readAndCheckVersions(reader *ClassReader) {
	cf.MinorVersion = reader.ReadUint16()
	cf.MajorVersion = reader.ReadUint16()

	switch cf.MajorVersion {
	case 45:
		return
	case 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57:
		if cf.MinorVersion == 0 {
			return
		}
	}

	panic("java.lang.UnsupportedClassVersionError!")
}

func (cf *ClassFile) getConstantInfo(cpIndex uint16) ConstantInfo {
	cpInfo := cf.ConstantPoolInfo[cpIndex]
	if cpInfo == nil {
		panic(fmt.Errorf("invalid constant pool index: %d", cpIndex))
	}
	return cpInfo
}

func (cf *ClassFile) GetUTF8(cpIndex uint16) string {
	if cpIndex == 0 {
		return ""
	}
	info := cf.getConstantInfo(cpIndex).(ConstantUtf8Info)
	return string(info.Content)
}

func readConstantPool(reader *ClassReader) []ConstantInfo {
	cpCount := int(reader.ReadUint16())
	cp := make([]ConstantInfo, cpCount)
	// The constant_pool table is indexed from 1 to constant_pool_count - 1.
	for i := 1; i < cpCount; i++ {
		cp[i] = readConstantInfo(reader)

		// The CONSTANT_Long_info and CONSTANT_Double_info represent 8-byte numeric (long and double) constants:
		// All 8-byte constants take up two entries in the constant_pool table of the class file
		switch cp[i].(type) {
		case ConstantLongInfo, ConstantDoubleInfo:
			i++
		}
	}

	return cp
}

func readFields(reader *ClassReader) []FieldInfo {
	n := reader.ReadUint16()
	s := make([]FieldInfo, n)
	for i := range s {
		s[i] = readFieldInfo(reader)
	}
	return s
}

func readMethods(reader *ClassReader) []MethodInfo {
	n := reader.ReadUint16()
	s := make([]MethodInfo, n)
	for i := range s {
		s[i] = readMethodInfo(reader)
	}
	return s
}
