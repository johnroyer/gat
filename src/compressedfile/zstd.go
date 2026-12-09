package compressedfile

import (
	"io"

	"github.com/klauspost/compress/zstd"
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
	zstdReader, err := zstd.NewReader(reader)
	if err != nil {
		panic(err)
	}
	r.reader = zstdReader
	return r
}
