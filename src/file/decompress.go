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

// Gzip file reader
type GzipReader struct {
}

func (GzipReader) CopyTo(writer io.Writer) error {
	return nil
}

// if file type is unknow, use default reader
type DefaultFileReader struct {
}

func (DefaultFileReader) CopyTo(writer io.Writer) error {
	return nil
}

// available decompressors
var availableReaders = []compressedFileReader{}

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
