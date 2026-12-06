package compressedfile

import (
	"bufio"
	"bytes"
	"errors"
	"io"

	"github.com/klauspost/compress/gzip"
)

// public compressedfile reader interface

type CompressedFileReader interface {
	CopyTo(writer io.Writer) error
}

func NewHandler(reader io.Reader) (CompressedFileReader, error) {
	fileHandler, err := detectFileType(reader)
	if err != nil {
		return nil, err
	}
	return fileHandler, nil
}

type compressedFileHandler interface {
	CompressedFileReader
	getHeader() []byte
	withReader(reader io.Reader) compressedFileHandler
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
	reader io.Reader
}

func (r gzipReader) CopyTo(writer io.Writer) error {
	_, err := io.Copy(writer, r.reader)
	return err
}

func (r gzipReader) withReader(reader io.Reader) compressedFileHandler {
	gzipReader, err := gzip.NewReader(reader)
	if err != nil {
		panic(err)
	}
	r.reader = gzipReader
	return r
}

// if compressedfile type is unknow, use default reader
type defaultFileReader struct {
	fileHeader
	reader io.Reader
}

func (r defaultFileReader) CopyTo(writer io.Writer) error {
	buffer := make([]byte, 1024*1024)
	for {
		size, err := r.reader.Read(buffer)
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}

		if size > 0 {
			_, err := writer.Write(buffer[:size])
			if err != nil {
				return err
			}
		}
	}
}

func (r defaultFileReader) withReader(buffReader io.Reader) compressedFileHandler {
	r.reader = buffReader
	return r
}

// available decompressors
var availableReaders = []compressedFileHandler{
	gzipReader{fileHeader{header: []byte{0x1f, 0x8b}}, nil},
	defaultFileReader{fileHeader{header: nil}, nil},
}

func detectFileType(reader io.Reader) (compressedFileHandler, error) {
	bufferReader := bufio.NewReader(reader)
	for _, handler := range availableReaders {
		supportedHeader := handler.getHeader()
		if supportedHeader == nil {
			// default handler
			return handler.withReader(bufferReader), nil
		}

		header, err := bufferReader.Peek(len(supportedHeader))
		if errors.Is(err, io.EOF) {
			// empty file
			defaultFileHandler := defaultFileReader{fileHeader{header: nil}, bufferReader}
			return defaultFileHandler, nil
		}
		if err != nil {
			return nil, err
		}

		if bytes.Equal(header, supportedHeader) {
			handler = handler.withReader(bufferReader)
			return handler, nil
		}
	}

	return defaultFileReader{}, nil
}
