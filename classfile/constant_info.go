package classfile

import (
	"fmt"
	"math"
)

// https://docs.oracle.com/javase/specs/jvms/se8/html/jvms-4.html#jvms-4.4

const (
	Constant_Utf8               = 1
	Constant_Integer            = 3
	Constant_Float              = 4
	Constant_Long               = 5
	Constant_Double             = 6
	Constant_Class              = 7
	Constant_String             = 8
	Constant_Fieldref           = 9
	Constant_Methodref          = 10
	Constant_InterfaceMethodref = 11
	Constant_NameAndType        = 12
	Constant_MethodHandle       = 15
	Constant_MethodType         = 16
	Constant_InvokeDynamic      = 18
)

func readConstantInfo(reader *ClassReader) ConstantInfo {
	tag := reader.ReadUint8()
	switch tag {
	case Constant_Utf8:
		return readConstantUtf8Info(reader)
	case Constant_Integer:
		return readConstantIntegerInfo(reader)
	case Constant_Float:
		return readConstantFloatInfo(reader)
	case Constant_Long:
		return readConstantLongInfo(reader)
	case Constant_Double:
		return readConstantDoubleInfo(reader)
	case Constant_Class:
		return readConstantClassInfo(reader)
	case Constant_String:
		return readConstantStringInfo(reader)
	case Constant_Fieldref:
		return readConstantFieldrefInfo(reader)
	case Constant_Methodref:
		return readConstantMethodrefInfo(reader)
	case Constant_InterfaceMethodref:
		return readConstantInterfaceMethodrefInfo(reader)
	case Constant_NameAndType:
		return readConstantNameAndTypeInfo(reader)
	case Constant_MethodHandle:
		return readConstantMethodHandleInfo(reader)
	case Constant_MethodType:
		return readConstantMethodTypeInfo(reader)
	case Constant_InvokeDynamic:
		return readConstantInvokeDynamicInfo(reader)
	default:
		panic(fmt.Errorf("invalid constant pool tag: %d", tag))
	}
}

type ConstantInfo interface {
}

type ConstantUtf8Info struct {
	Content []byte
}

type ConstantIntegerInfo struct {
	Content int32
}

type ConstantFloatInfo struct {
	Content float32
}

type ConstantLongInfo struct {
	Content int64
}

type ConstantDoubleInfo struct {
	Content float64
}

type ConstantClassInfo struct {
	NameIndex uint16
}

type ConstantStringInfo struct {
	StringIndex uint16
}

type ConstantFieldrefInfo struct {
	ClassIndex       uint16
	NameAndTypeIndex uint16
}

type ConstantMethodrefInfo struct {
	ClassIndex       uint16
	NameAndTypeIndex uint16
}

type ConstantInterfaceMethodrefInfo struct {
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

type ConstantMethodTypeInfo struct {
	DescriptorIndex uint16
}

type ConstantInvokeDynamicInfo struct {
	BootstrapMethodAttrIndex uint16
	NameAndTypeIndex         uint16
}

// https://docs.oracle.com/javase/specs/jvms/se8/html/jvms-4.html#jvms-4.4.7
func readConstantUtf8Info(reader *ClassReader) ConstantUtf8Info {
	length := int(reader.ReadUint16())
	return ConstantUtf8Info{
		Content: reader.ReadBytes(length),
	}
}

// https://docs.oracle.com/javase/specs/jvms/se8/html/jvms-4.html#jvms-4.4.4
func readConstantIntegerInfo(reader *ClassReader) ConstantIntegerInfo {
	return ConstantIntegerInfo{
		Content: int32(reader.ReadUint32()),
	}
}

func readConstantFloatInfo(reader *ClassReader) ConstantFloatInfo {
	return ConstantFloatInfo{
		Content: math.Float32frombits(reader.ReadUint32()),
	}
}

// https://docs.oracle.com/javase/specs/jvms/se8/html/jvms-4.html#jvms-4.4.5
func readConstantLongInfo(reader *ClassReader) ConstantLongInfo {
	return ConstantLongInfo{
		Content: int64(reader.ReadUint64()),
	}
}

func readConstantDoubleInfo(reader *ClassReader) ConstantDoubleInfo {
	return ConstantDoubleInfo{
		Content: math.Float64frombits(reader.ReadUint64()),
	}
}

// https://docs.oracle.com/javase/specs/jvms/se8/html/jvms-4.html#jvms-4.4.1
func readConstantClassInfo(reader *ClassReader) ConstantClassInfo {
	return ConstantClassInfo{
		NameIndex: reader.ReadUint16(),
	}
}

// https://docs.oracle.com/javase/specs/jvms/se8/html/jvms-4.html#jvms-4.4.3
func readConstantStringInfo(reader *ClassReader) ConstantStringInfo {
	return ConstantStringInfo{
		StringIndex: reader.ReadUint16(),
	}
}

// https://docs.oracle.com/javase/specs/jvms/se8/html/jvms-4.html#jvms-4.4.2
func readConstantFieldrefInfo(reader *ClassReader) ConstantFieldrefInfo {
	return ConstantFieldrefInfo{
		ClassIndex:       reader.ReadUint16(),
		NameAndTypeIndex: reader.ReadUint16(),
	}
}

func readConstantMethodrefInfo(reader *ClassReader) ConstantMethodrefInfo {
	return ConstantMethodrefInfo{
		ClassIndex:       reader.ReadUint16(),
		NameAndTypeIndex: reader.ReadUint16(),
	}
}

func readConstantInterfaceMethodrefInfo(reader *ClassReader) ConstantInterfaceMethodrefInfo {
	return ConstantInterfaceMethodrefInfo{
		ClassIndex:       reader.ReadUint16(),
		NameAndTypeIndex: reader.ReadUint16(),
	}
}

// https://docs.oracle.com/javase/specs/jvms/se8/html/jvms-4.html#jvms-4.4.6
func readConstantNameAndTypeInfo(reader *ClassReader) ConstantNameAndTypeInfo {
	return ConstantNameAndTypeInfo{
		NameIndex:       reader.ReadUint16(),
		DescriptorIndex: reader.ReadUint16(),
	}
}

// https://docs.oracle.com/javase/specs/jvms/se8/html/jvms-4.html#jvms-4.4.8
func readConstantMethodHandleInfo(reader *ClassReader) ConstantMethodHandleInfo {
	return ConstantMethodHandleInfo{
		ReferenceKind:  reader.ReadUint8(),
		ReferenceIndex: reader.ReadUint16(),
	}
}

// https://docs.oracle.com/javase/specs/jvms/se8/html/jvms-4.html#jvms-4.4.9
func readConstantMethodTypeInfo(reader *ClassReader) ConstantMethodTypeInfo {
	return ConstantMethodTypeInfo{
		DescriptorIndex: reader.ReadUint16(),
	}
}

// https://docs.oracle.com/javase/specs/jvms/se8/html/jvms-4.html#jvms-4.4.10
func readConstantInvokeDynamicInfo(reader *ClassReader) ConstantInvokeDynamicInfo {
	return ConstantInvokeDynamicInfo{
		BootstrapMethodAttrIndex: reader.ReadUint16(),
		NameAndTypeIndex:         reader.ReadUint16(),
	}
}
