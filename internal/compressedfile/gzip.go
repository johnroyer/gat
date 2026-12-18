package compressedfile

import (
	"io"

	"github.com/klauspost/compress/gzip"
)

type gzipReader struct {
	compressedFile
	reader io.Reader
}

func (r gzipReader) matches(fileHeader []byte) bool {
	// TODO
	return false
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
