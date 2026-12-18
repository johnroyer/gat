package compressedfile

import (
	"bytes"
	"io"

	"github.com/klauspost/compress/gzip"
)

type gzipReader struct {
	compressedFile
	reader io.Reader
}

func (r gzipReader) matches(fileHeader []byte) bool {
	// minimum file size is 20 bytes
	if len(fileHeader) < 20 {
		return false
	}

	// check header
	if !bytes.HasPrefix(fileHeader, []byte{0x1f, 0x8b}) {
		return false
	}

	// check CM, FLG bytes
	// ref: https://en.wikipedia.org/wiki/Gzip#File_structure
	if fileHeader[2] != 0x08 || (fileHeader[3]&0xe0) != 0 {
		return false
	}

	return true
}

func (r gzipReader) CopyTo(writer io.Writer) error {
	_, err := io.Copy(writer, r.reader)
	return err
}

func (r gzipReader) withReader(reader io.Reader) (compressedFileHandler, error) {
	gzipReader, err := gzip.NewReader(reader)
	if err != nil {
		return nil, err
	}
	r.reader = gzipReader
	return r, nil
}
