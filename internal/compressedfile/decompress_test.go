package compressedfile

import (
	"bytes"
	"os"
	"testing"
)

func TestDetecingEmptyFile(t *testing.T) {
	file, err := os.Open("testdata/empty")
	if err != nil {
		t.Fatal(err)
	}

	handler, err := detectFileType(file)
	if err != nil {
		t.Error(err)
	}

	switch handler.(type) {
	case defaultFileReader:
		return
	default:
		t.Errorf("Expecting DefaultFileReader but got %T", handler)
	}
}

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
		t.Errorf("Error detecting gzip text: %v", err)
	}

	switch fileHandler.(type) {
	case gzipReader:
		return
	default:
		t.Errorf("Expecting GzipReader but got %T", fileHandler)
	}
}

func TestFileTypeDetectWithBzip2(t *testing.T) {
	targetFile := "testdata/zipped.bz2"

	file, err := os.Open(targetFile)
	if err != nil {
		t.Fatal(err)
	}
	fileHandler, err := detectFileType(file)
	if err != nil {
		t.Errorf("Error detecting bzip2 text: %v", err)
	}

	switch fileHandler.(type) {
	case bzip2Reader:
		return
	default:
		t.Errorf("Expecting Bzip2Reader but got %T", fileHandler)
	}
}

func TestFileTypeDetectWithZstd(t *testing.T) {
	targetFile := "testdata/zipped.zst"

	file, err := os.Open(targetFile)
	if err != nil {
		t.Fatal(err)
	}
	fileHandler, err := detectFileType(file)
	if err != nil {
		t.Errorf("Error detecting zstd text: %v", err)
	}

	switch fileHandler.(type) {
	case zstdReader:
		return
	default:
		t.Errorf("Expecting ZstdReader but got %T", fileHandler)
	}
}

func TestReadFromEmptyFile(t *testing.T) {
	targetFile := "testdata/empty"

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
