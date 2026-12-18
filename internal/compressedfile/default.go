package compressedfile

import "io"

type defaultFileReader struct {
	compressedFile
	reader io.Reader
}

func (r defaultFileReader) matches(fileHeader []byte) bool {
	// always output original file content
	return true
}

func (r defaultFileReader) CopyTo(writer io.Writer) error {
	_, err := io.Copy(writer, r.reader)
	return err
}

func (r defaultFileReader) withReader(buffReader io.Reader) (compressedFileHandler, error) {
	r.reader = buffReader
	return r, nil
}
