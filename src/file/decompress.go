package file

import (
	"bufio"
	"io"
	"os"
)

type CompressedFileReader interface {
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

// available decompressors
var availableReaders = []Decompressor{
	GzipDecompressor{},
}

func detectFileType(filename string) (Decompressor, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}

	bufferReader := bufio.NewReader(file)

	// TODO: get available decompressor and check file type
}
