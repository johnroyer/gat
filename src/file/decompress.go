package file

import (
	"bufio"
	"bytes"
	"io"
	"os"
)

type CompressedFileReader interface {
	GetHeader() []byte
	ReadTo(writer io.Writer) error
}

// Gzip file reader
type GzipReader struct{}

func (GzipReader) GetHeader() []byte {
	return []byte{0x1F, 0x8B}
}

func (GzipReader) ReadTo(writer io.Writer) error {
	return nil
}

// if file type is unknow, use default reader
type DefaultFileReader struct{}

func (DefaultFileReader) GetHeader() []byte {
	return nil
}

func (DefaultFileReader) ReadTo(writer io.Writer) error {
	return nil
}

// available decompressors
var availableReaders = []CompressedFileReader{
	GzipReader{},
}

func detectFileType(filename string) (CompressedFileReader, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}

	bufferReader := bufio.NewReader(file)
	for _, reader := range availableReaders {
		header := reader.GetHeader()
		fileHeader, err := bufferReader.Peek(len(header))
		if err != nil {
			return nil, err
		}

		if bytes.Equal(fileHeader, header) {
			return reader, nil
		}
	}

	return DefaultFileReader{}, nil
}
