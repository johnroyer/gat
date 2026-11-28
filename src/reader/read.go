package reader

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"io"
	"os"

	"github.com/klauspost/compress/gzip"
)

var KnownFileHeaders = map[string][]byte{
	"gzip": {0x1F, 0x8B},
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

func ReadGz(reader *bufio.Reader) error {
	gzReader, err := gzip.NewReader(reader)
	if err != nil {
		println(err.Error())
	}

	if _, err := io.Copy(os.Stdout, gzReader); err != nil {
		return err
	}
	return nil
}
