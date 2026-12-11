package compressedfile

import "io"

type defaultFileReader struct {
	fileHeader
	reader io.Reader
}

func (r defaultFileReader) CopyTo(writer io.Writer) error {
	_, err := io.Copy(writer, r.reader)
	return err
}

func (r defaultFileReader) withReader(buffReader io.Reader) (compressedFileHandler, error) {
	r.reader = buffReader
	return r, nil
}
