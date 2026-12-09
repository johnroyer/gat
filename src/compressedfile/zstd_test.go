package compressedfile

import (
	"bytes"
	"os"
	"testing"
)

func TestReadContentFromZstd(t *testing.T) {
	targetFile := "testdata/zipped.zst"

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
