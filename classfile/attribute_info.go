package classfile

type AttributeInfo struct {
	AttributeNameIndex uint16
	Info               []byte
}

func readAttributes(reader *ClassReader) []AttributeInfo {
	n := reader.ReadUint16()
	s := make([]AttributeInfo, n)
	for i := range n {
		s[i] = readAttribute(reader)
	}
	return s
}

func readAttribute(reader *ClassReader) AttributeInfo {
	attributeNameIndex := reader.ReadUint16()
	attrLen := reader.ReadUint32()
	attrName := reader.cf.GetRawUTF8(attributeNameIndex)

	switch attrName {

	}

	return AttributeInfo{
		AttributeNameIndex: reader.ReadUint16(),
		Info:               reader.ReadBytes(int(reader.ReadUint32())),
	}
}

// https://docs.oracle.com/javase/specs/jvms/se8/html/jvms-4.html#jvms-4.7
const (
	ConstantValue                        = "ConstantValue"
	Code                                 = "Code"
	Exceptions                           = "Exceptions"
	SourceFile                           = "SourceFile"
	LineNumberTable                      = "LineNumberTable"
	LocalVariableTable                   = "LocalVariableTable"
	InnerClasses                         = "InnerClasses"
	Synthetic                            = "Synthetic"
	Deprecated                           = "Deprecated"
	EnclosingMethod                      = "EnclosingMethod"
	Signature                            = "Signature"
	SourceDebugExtension                 = "SourceDebugExtension"
	LocalVariableTypeTable               = "LocalVariableTypeTable"
	RuntimeVisibleAnnotations            = "RuntimeVisibleAnnotations"
	RuntimeInvisibleAnnotations          = "RuntimeInvisibleAnnotations"
	RuntimeVisibleParameterAnnotations   = "RuntimeVisibleParameterAnnotations"
	RuntimeInvisibleParameterAnnotations = "RuntimeInvisibleParameterAnnotations"
	AnnotationDefault                    = "AnnotationDefault"
	StackMapTable                        = "StackMapTable"
	BootstrapMethods                     = "BootstrapMethods"
	RuntimeVisibleTypeAnnotations        = "RuntimeVisibleTypeAnnotations"
	RuntimeInvisibleTypeAnnotations      = "RuntimeInvisibleTypeAnnotations"
	MethodParameters                     = "MethodParameters"
)
