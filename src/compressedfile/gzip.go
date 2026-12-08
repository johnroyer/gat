package compressedfile

import (
	"io"

	"github.com/klauspost/compress/gzip"
)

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
