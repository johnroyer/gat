package file

import (
	"bufio"
	"bytes"
	"io"
	"os"
)

// public file reader interface

type FileReader interface {
	CopyTo(writer io.Writer) error
}

type fileReader struct {
	filename string
}

func (filename *fileReader) CopyTo(writer io.Writer) error {
	// read file content to writer
}

func NewReader(filename string) (FileReader, error) {
	// TODO: return FileReader
}

// custom file reader

type compressedFileReader interface {
	GetHeader() []byte
	CopyTo(writer io.Writer) error
}

// Gzip file reader
type GzipReader struct{}

func (GzipReader) GetHeader() []byte {
	return []byte{0x1F, 0x8B}
}

func (GzipReader) CopyTo(writer io.Writer) error {
	return nil
}

// if file type is unknow, use default reader
type DefaultFileReader struct{}

func (DefaultFileReader) GetHeader() []byte {
	return nil
}

func (DefaultFileReader) CopyTo(writer io.Writer) error {
	return nil
}

// available decompressors
var availableReaders = []compressedFileReader{
	GzipReader{},
}

func detectFileType(filename string) (compressedFileReader, error) {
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
