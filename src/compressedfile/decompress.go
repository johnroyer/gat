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
	withReader(buffReader *bufio.Reader) compressedFileHandler
}

type fileHeader struct {
	header []byte
}

func (handler fileHeader) getHeader() []byte {
	return handler.header
}

// Gzip compressedfile reader
type gzipReader struct {
	fileHeader
	reader *bufio.Reader
}

func (r gzipReader) CopyTo(writer io.Writer) error {
	return nil
}

func (r gzipReader) withReader(buffReader *bufio.Reader) compressedFileHandler {
	r.reader = buffReader
	return r
}

// if compressedfile type is unknow, use default reader
type defaultFileReader struct {
	fileHeader
	reader *bufio.Reader
}

func (defaultFileReader) CopyTo(writer io.Writer) error {
	return nil
}

func (r defaultFileReader) withReader(buffReader *bufio.Reader) compressedFileHandler {
	r.reader = buffReader
	return r
}

// available decompressors
var availableReaders = []compressedFileHandler{
	gzipReader{fileHeader{header: []byte{0x1f, 0x8b}}, nil},
	defaultFileReader{fileHeader{header: nil}, nil},
}

func detectFileType(filename string) (compressedFileHandler, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	bufferReader := bufio.NewReader(file)
	for _, handler := range availableReaders {
		header := handler.getHeader()
		fileHeader, err := bufferReader.Peek(len(header))
		if err != nil {
			return nil, err
		}

		if bytes.Equal(fileHeader, header) {
			handler = handler.withReader(bufferReader)
			return handler, nil
		}
	}

	return defaultFileReader{}, nil
}
