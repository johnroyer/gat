package compressedfile

import (
	"bytes"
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

func TestReadContentFromPlainText(t *testing.T) {
	targetFile := "testdata/plain.txt"

	file, err := os.Open(targetFile)
	if err != nil {
		t.Fatal(err)
	}

	var outputData bytes.Buffer
	fileHandler, _ := NewHandler(file)
	fileHandler.CopyTo(&outputData)

	if outputData.String() != "hello" {
		t.Errorf("Expecting content \"hello\" but got %s", outputData.String())
	}
}

func TestReadFromEmptyFile(t *testing.T) {
	targetFile := "testdata/empty.bin"

	file, err := os.Open(targetFile)
	if err != nil {
		t.Fatal(err)
	}

	var outputData bytes.Buffer
	fileHandler, _ := NewHandler(file)
	fileHandler.CopyTo(&outputData)

	if outputData.Len() != 0 {
		t.Errorf("Expecting 0 bytes from reading empty file but got %d", outputData.Len())
	}
}
