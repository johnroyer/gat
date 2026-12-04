package file

import (
	"bufio"
	"io"
	"os"
)

type CompressedFileReader interface {
	GetHeader() []byte
	ReadTo(writer io.Writer) error
}

type GzipReader struct{}

func (GzipReader) GetHeader() []byte {
	return []byte{0x1F, 0x8B}
}

func (GzipReader) ReadTo(writer io.Writer) error {
	return nil
}

// available decompressors
var availableReaders = []CompressedFileReader{
	GzipReader{},
}

func detectFileType(filename string) (Decompressor, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}

	bufferReader := bufio.NewReader(file)

	// TODO: get available decompressor and check file type
}
