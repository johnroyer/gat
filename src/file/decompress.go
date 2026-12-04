package file

import "io"

type Decompressor interface {
	header() []byte
	ReadTo(writer io.Writer) error
}

type GzipDecompressor struct{}

func (GzipDecompressor) header() []byte {
	return []byte{0x1F, 0x8B}
}

func (GzipDecompressor) ReadTo(writer io.Writer) error {
	return nil
}
