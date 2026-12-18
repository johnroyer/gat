package compressedfile

import (
	"io"

	"github.com/klauspost/compress/zstd"
)

type zstdReader struct {
	compressedFile
	decoder *zstd.Decoder
}

func (r zstdReader) matches(fileHeader []byte) bool {
	// TODO
	return false
}

func (r zstdReader) CopyTo(writer io.Writer) error {
	defer r.decoder.Close()
	_, err := io.Copy(writer, r.decoder)
	return err
}

func (r zstdReader) withReader(reader io.Reader) (compressedFileHandler, error) {
	decoder, err := zstd.NewReader(reader)
	if err != nil {
		return nil, err
	}
	r.decoder = decoder
	return r, nil
}
