package file

import "io"

type Decompressor interface {
	header() []byte
	ReadTo(reader io.Reader, writer io.Writer) error
}

type GzipDecompressor struct{}

func (GzipDecompressor) header() []byte {
	return []byte{0x1F, 0x8B}
}

func (GzipDecompressor) ReadTo(reader io.Reader, writer io.Writer) error {
	return nil
}
