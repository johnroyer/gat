package compressedfile

import (
	"os"
	"testing"
)

func TestFileTypeDetecterWithPlainText(t *testing.T) {
	targetFile := "testdata/plain.txt"

	file, err := os.Open(targetFile)
	if err != nil {
		t.Fatal(err)
	}

	fileHandler, err := detectFileType(file)
	if err != nil {
		t.Errorf("Error detecting plain text: %v", err)
	}

	switch fileHandler.(type) {
	case defaultFileReader:
		return
	default:
		t.Errorf("Expecting DefaultFileReader but got %T", fileHandler)
	}
}

func TestFileTypeDetecterWithGzip(t *testing.T) {
	targetFile := "testdata/zipped.gz"

	file, err := os.Open(targetFile)
	if err != nil {
		t.Fatal(err)
	}
	fileHandler, err := detectFileType(file)
	if err != nil {
		t.Errorf("Error detecting plain text: %v", err)
	}

	switch fileHandler.(type) {
	case gzipReader:
		return
	default:
		t.Errorf("Expecting GzipReader but got %T", fileHandler)
	}
}
