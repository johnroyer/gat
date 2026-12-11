package compressedfile

import "io"

type defaultFileReader struct {
	fileHeader
	reader io.Reader
}

func (r defaultFileReader) CopyTo(writer io.Writer) error {
	buffer := make([]byte, 1024*1024)
	for {
		size, err := r.reader.Read(buffer)
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}

		if size > 0 {
			_, err := writer.Write(buffer[:size])
			if err != nil {
				return err
			}
		}
	}
}

func (r defaultFileReader) withReader(buffReader io.Reader) (compressedFileHandler, error) {
	r.reader = buffReader
	return r, nil
}
