package compressedfile

import (
	"bytes"
	"os"
	"testing"
)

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
