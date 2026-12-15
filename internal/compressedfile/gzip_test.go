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
