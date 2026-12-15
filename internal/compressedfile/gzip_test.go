package compressedfile

import (
	"bytes"
	"os"
	"testing"
)

func TestReadFromEmptyFile(t *testing.T) {
	file, err := os.Open("testdata/empty")
	if err != nil {
		t.Fatal(err)
	}

	var outputData bytes.Buffer
	fileHandler, _ := NewHandler(file)
	err = fileHandler.CopyTo(&outputData)

	if err != nil {
		t.Error("There should no error while gunzip from empty file, but error occurs: " + err.Error())
	}

	if outputData.Len() != 0 {
		t.Error("There should be no data gunzip from empty file")
	}
}

func TestReadFromGzipHeadaerOnlyFile(t *testing.T) {
	file, err := os.Open("testdata/gzipHeaderOnly.bin")
	if err != nil {
		t.Fatal(err)
	}

	var outputData bytes.Buffer
	fileHandler, _ := NewHandler(file)
	err = fileHandler.CopyTo(&outputData)

	// file is too small to be a gzip file, content should be output as-is
	if err != nil {
		t.Errorf("Expecting no error while reading gzip header only file, but got %v", err)
	}

	expected := []byte{0x1f, 0x8b}
	if !bytes.Equal(outputData.Bytes(), expected) {
		t.Errorf("Expecting content %v but got %v", expected, outputData.Bytes())
	}
}

func TestReadContentFromGzip(t *testing.T) {
	file, err := os.Open("testdata/zipped.gz")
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
