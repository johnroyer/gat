package compressedfile

import (
	"bufio"
	"bytes"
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
	getHeader() []byte
	getMinimumFileSize() int
	withReader(reader io.Reader) (compressedFileHandler, error)
}

type compressedFile struct {
	header          []byte
	minimumFileSize int // in bytes
}

func (handler compressedFile) getHeader() []byte {
	return handler.header
}

func (handler compressedFile) getMinimumFileSize() int {
	return handler.minimumFileSize
}

// available decompressors
var availableReaders = []compressedFileHandler{
	gzipReader{
		compressedFile{
			header:          []byte{0x1f, 0x8b},
			minimumFileSize: 30, // `gzip -n`
		},
		nil,
	},
	bzip2Reader{
		compressedFile{
			header:          []byte{0x42, 0x5a, 0x68},
			minimumFileSize: 14,
		},
		nil,
	},
	zstdReader{
		compressedFile{
			header:          []byte{0x28, 0xb5, 0x2f, 0xfd},
			minimumFileSize: 9, // `zstd --no-check`
		},
		nil,
	},
	defaultFileReader{
		compressedFile{
			header:          nil,
			minimumFileSize: 0,
		},
		nil,
	},
}

func detectFileType(reader io.Reader) (compressedFileHandler, error) {
	bufferReader := bufio.NewReader(reader)
	for _, handler := range availableReaders {
		supportedHeader := handler.getHeader()
		if supportedHeader == nil {
			// default handler
			return handler.withReader(bufferReader)
		}

		header, err := bufferReader.Peek(len(supportedHeader))
		if errors.Is(err, io.EOF) {
			// empty file
			defaultFileHandler := defaultFileReader{compressedFile{header: nil}, bufferReader}
			return defaultFileHandler, nil
		}
		if err != nil {
			return nil, err
		}

		if bytes.Equal(header, supportedHeader) {
			return handler.withReader(bufferReader)
		}
	}

	return defaultFileReader{}, nil
}
