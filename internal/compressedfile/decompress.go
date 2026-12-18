package compressedfile

import (
	"bufio"
	"errors"
	"io"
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
	matches([]byte) bool
	withReader(reader io.Reader) (compressedFileHandler, error)
}

type compressedFile struct {
}

// available decompressors
var availableReaders = []compressedFileHandler{
	gzipReader{
		compressedFile{},
		nil,
	},
	bzip2Reader{
		compressedFile{},
		nil,
	},
	zstdReader{
		compressedFile{},
		nil,
	},
	defaultFileReader{
		compressedFile{},
		nil,
	},
}

func detectFileType(reader io.Reader) (compressedFileHandler, error) {
	bufferReader := bufio.NewReader(reader)
	read, err := bufferReader.Peek(32)

	if err == nil || errors.Is(err, io.EOF) {
		if len(read) == 0 {
			// empty file
			defaultFileHandler := defaultFileReader{compressedFile{}, bufferReader}
			return defaultFileHandler, nil
		}

		if len(read) > 0 {
			for _, handler := range availableReaders {
				if handler.matches(read) {
					return handler.withReader(bufferReader)
				}
			}
		}
	}

	return defaultFileReader{}.withReader(bufferReader)
}
