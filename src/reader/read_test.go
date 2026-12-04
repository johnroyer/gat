package reader_test

import (
	"bufio"
	"bytes"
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

func TestGetFileTypeBzip2(t *testing.T) {
	targetFile := "testdata/zipped.bz2"

	file, _ := os.Open(targetFile)
	defer file.Close()

	bufferReader := bufio.NewReader(file)

	expected := "bzip2"
	actual, err := reader.GetFileType(bufferReader)

	if err != nil {
		t.Error("Unexpected error while readding file: " + err.Error())
	}

	if expected != actual {
		t.Error("Expected file type: bzip2, actual: " + actual)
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

func TestReadFromGzipFile(t *testing.T) {
	targetFile := "testdata/zipped.gz"

	file, _ := os.Open(targetFile)
	defer file.Close()

	bufferReader := bufio.NewReader(file)
	var content bytes.Buffer

	err := reader.ReadGz(bufferReader, &content)
	if err != nil {
		t.Error("unexpected error while reading Gzip file: " + err.Error())
	}

	bytes.Compare(content.Bytes(), []byte("hello"))
}

func TestReadFromBzip2File(t *testing.T) {
	targetFile := "testdata/zipped.bz2"

	file, _ := os.Open(targetFile)
	defer file.Close()

	bufferReader := bufio.NewReader(file)
	var content bytes.Buffer

	err := reader.ReadBzip2(bufferReader, &content)
	if err != nil {
		t.Error("unexpected error while reading Bzip2 file: " + err.Error())
	}

	bytes.Compare(content.Bytes(), []byte("hello"))
}
