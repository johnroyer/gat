package compressedfile

import (
	"bufio"
	"bytes"
	"io"
	"os"
)

// public compressedfile reader interface

type CompressedFileReader interface {
	CopyTo(writer io.Writer) error
}

func NewHandler(filename string) (CompressedFileReader, error) {
	fileHandler, err := detectFileType(filename)
	if err != nil {
		return nil, err
	}
	return fileHandler, nil
}

type compressedFileHandler interface {
	CompressedFileReader
	getHeader() []byte
}

type fileHeader struct {
	header []byte
}

func (handler fileHeader) getHeader() []byte {
	return handler.header
}

// Gzip compressedfile reader
type GzipReader struct {
	fileHeader
}

func (GzipReader) CopyTo(writer io.Writer) error {
	return nil
}

// if compressedfile type is unknow, use default reader
type DefaultFileReader struct {
	fileHeader
}

func (DefaultFileReader) CopyTo(writer io.Writer) error {
	return nil
}

// available decompressors
var availableReaders = []compressedFileHandler{
	GzipReader{fileHeader{header: []byte{0x1f, 0x8b}}},
	DefaultFileReader{fileHeader{header: nil}},
}

func detectFileType(filename string) (compressedFileHandler, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}

	bufferReader := bufio.NewReader(file)
	for _, handler := range availableReaders {
		header := handler.getHeader()
		fileHeader, err := bufferReader.Peek(len(header))
		if err != nil {
			return nil, err
		}

		if bytes.Equal(fileHeader, header) {
			return handler, nil
		}
	}

	return DefaultFileReader{}, nil
}
