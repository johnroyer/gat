package compressedfile

import (
	"io"

	"compress/bzip2"
)

type bzip2Reader struct {
	compressedFile
	reader io.Reader
}

func (r bzip2Reader) matches(fileHeader []byte) bool {
	// TODO
	return false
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
