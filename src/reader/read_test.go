package reader_test

import (
	"bufio"
	"gat/src/reader"
	"os"
	"testing"
)

func TestGetFileTypePlainText(t *testing.T) {
	targetFile := "testdata/plain.txt"

	file, _ := os.Open(targetFile)
	defer file.Close()

	bufferReader := bufio.NewReader(file)

	expected := "unknown"
	actual, err := reader.GetFileType(bufferReader)

	if err != nil {
		t.Error("Unexpected error while reading file: " + err.Error())
	}

	if expected != actual {
		t.Error("Expected file type: unknown, actual: " + actual)
	}
}

func TestGetFileTypeGzip(t *testing.T) {
	targetFile := "testdata/zipped.gz"

	file, _ := os.Open(targetFile)
	defer file.Close()

	bufferReader := bufio.NewReader(file)

	expected := "gzip"
	actual, err := reader.GetFileType(bufferReader)

	if err != nil {
		t.Error("Unexpected error while readding file: " + err.Error())
	}

	if expected != actual {
		t.Error("Expected file type: gzip, actual: " + actual)
	}
}

func TestGetFileTypeBineryUnknown(t *testing.T) {
	targetFile := "testdata/binary.bin"

	file, _ := os.Open(targetFile)
	defer file.Close()

	bufferReader := bufio.NewReader(file)

	expected := "unknown"
	actual, err := reader.GetFileType(bufferReader)

	if err != nil {
		t.Error("Unexpected error while reading file: " + err.Error())
	}

	if expected != actual {
		t.Error("Expected file type: unknown, actual: " + actual)
	}
}

func TestGetFileTypeEmptyFile(t *testing.T) {
	targetFile := "testdata/empty.bin"

	file, _ := os.Open(targetFile)
	defer file.Close()

	bufferReader := bufio.NewReader(file)

	expected := "unknown"
	actual, err := reader.GetFileType(bufferReader)

	if err != nil {
		t.Error("Unexpected error while reading file: " + err.Error())
	}

	if expected != actual {
		t.Error("Expected file type: unknown, actual: " + actual)
	}
}
