package compressedfile

import (
	"io"

	"github.com/klauspost/compress/gzip"
)

type zstdReader struct {
	fileHeader
	reader io.Reader
}

func (r zstdReader) CopyTo(writer io.Writer) error {
	_, err := io.Copy(writer, r.reader)
	return err
}

func (r zstdReader) withReader(reader io.Reader) compressedFileHandler {
	gzipReader, err := gzip.NewReader(reader)
	if err != nil {
		panic(err)
	}
	r.reader = gzipReader
	return r
}
