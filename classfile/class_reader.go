package classfile

import (
	"encoding/binary"

	"github.com/mawen12/my-jvm/vmutils"
)

type ClassReader struct {
	vmutils.BytesReader
	cf *ClassFile
}

func newClassReader(data []byte) ClassReader {
	// Multibyte data items are always stored in big-endian order, where the high bytes come first.
	br := vmutils.NewBytesReader(data, binary.BigEndian)
	return ClassReader{
		BytesReader: br,
	}
}

func (reader *ClassReader) readUint16s() []uint16 {
	n := reader.ReadUint16()
	s := make([]uint16, n)
	for i := range s {
		s[i] = reader.ReadUint16()
	}
	return s
}

func (reader *ClassReader) readTable(fn interface{}) interface{} {
	n := reader.ReadUint16()

	return n
}
