package compressedfile

import "io"

type bzip2Reader struct {
	fileHeader
	reader io.Reader
}
