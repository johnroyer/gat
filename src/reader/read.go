package reader

import (
	"bufio"
	"bytes"
	"os"
)

var KnownFileHeaders = map[string][]byte{
	"gzip": {0x1F, 0x8B},
}

func GetFileType(filename string) (string, error) {
	file, err := os.Open(filename)
	if err != nil {
		return "", err
	}
	defer file.Close()

	reader := bufio.NewReader(file)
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
