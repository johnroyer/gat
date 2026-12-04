package file

import "io"

var KnownFileHeaders = map[string][]byte{
	"gzip":  {0x1F, 0x8B},
	"bzip2": {0x42, 0x5A}, // 'BZ' in bytes
}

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
