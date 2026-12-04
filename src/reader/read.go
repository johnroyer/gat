package reader

import (
	"bufio"
	"bytes"
	"compress/bzip2"
	"io"

	"github.com/klauspost/compress/gzip"
)

var KnownFileHeaders = map[string][]byte{
	"gzip":  {0x1F, 0x8B},
	"bzip2": {0x42, 0x5A}, // 'BZ' in bytes
}

func GetFileType(reader *bufio.Reader) (string, error) {
	for fileType, headerBytes := range KnownFileHeaders {
		headerLength := len(headerBytes)

		fileHeader, err := reader.Peek(headerLength)
		if err != nil {
			continue
		}
		if bytes.Equal(headerBytes, fileHeader) {
			return fileType, nil
		}
	}

	return "unknown", nil
}

func ReadGz(reader io.Reader, writer io.Writer) error {
	gzReader, err := gzip.NewReader(reader)
	if err != nil {
		return err
	}

	buffer := make([]byte, 32*1024)
	for {
		n, readError := gzReader.Read(buffer)

		if n > 0 {
			if _, writeError := writer.Write(buffer[:n]); writeError != nil {
				return writeError
			}
		}

		if readError != nil {
			if readError == io.EOF {
				return nil
			}
			return readError
		}
	}
}

func ReadBzip2(reader io.Reader, writer bufio.Writer) error {
	bzipReader := bzip2.NewReader(reader)

	buffer := make([]byte, 32*1024)
	for {
		n, readError := bzipReader.Read(buffer)

		if n > 0 {
			if _, writeError := writer.Write(buffer[:n]); writeError != nil {
				return writeError
			}
		}

		if readError != nil {
			if readError == io.EOF {
				return nil
			}
			return readError
		}
	}
}
