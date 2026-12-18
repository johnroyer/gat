package compressedfile

import (
	"bytes"
	"io"

	"github.com/klauspost/compress/zstd"
)

type zstdReader struct {
	compressedFile
	decoder *zstd.Decoder
}

func (r zstdReader) matches(fileHeader []byte) bool {
	// zstd --no-check
	if len(fileHeader) < 9 {
		return false
	}

	if !bytes.HasPrefix(fileHeader, []byte{0x28, 0xb5, 0x2f, 0xfd}) {
		return false
	}

	return true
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
