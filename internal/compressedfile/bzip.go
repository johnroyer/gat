package compressedfile

import (
	"bytes"
	"io"

	"compress/bzip2"
)

type bzip2Reader struct {
	compressedFile
	reader io.Reader
}

func (r bzip2Reader) matches(fileHeader []byte) bool {
	// file smaller than 14 bytes
	if len(fileHeader) < 14 {
		return false
	}

	// check magic bytes
	if !bytes.HasPrefix(fileHeader, []byte("BZh")) {
		return false
	}

	// check block size, must between '1' - '9'
	// ref: https://en.wikipedia.org/wiki/Bzip2#File_format
	if fileHeader[3] < '1' || fileHeader[3] > '9' {
		return false
	}

	return true
}

func (r bzip2Reader) CopyTo(writer io.Writer) error {
	_, err := io.Copy(writer, r.reader)
	return err
}

func (r bzip2Reader) withReader(reader io.Reader) (compressedFileHandler, error) {
	bzip2Reader := bzip2.NewReader(reader)

	r.reader = bzip2Reader
	return r, nil
}
