package compressedfile

import "testing"

func TestFileTypeDetecterWithPlainText(t *testing.T) {
	targetFile := "testdata/plain.txt"

	fileHandler, err := detectFileType(targetFile)
	if err != nil {
		t.Error("Error detecting plain text: %v", err)
	}

	switch fileHandler.(type) {
	case defaultFileReader:
		return
	default:
		t.Error("Expecting DefaultFileReader but got %T", fileHandler)
	}
}

func TestFileTypeDetecterWithGzip(t *testing.T) {
	targetFile := "testdata/zipped.gz"

	fileHandler, err := detectFileType(targetFile)
	if err != nil {
		t.Error("Error detecting plain text: %v", err)
	}

	switch fileHandler.(type) {
	case gzipReader:
		return
	default:
		t.Error("Expecting GzipReader but got %T", fileHandler)
	}
}
