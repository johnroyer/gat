package compressedfile

import (
	"bytes"
	"os"
	"testing"
)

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

func TestReadContentFromKnownTypeFile(t *testing.T) {
	targetFile := "testdata/binary.bin"

	file, err := os.Open(targetFile)
	if err != nil {
		t.Fatal(err)
	}

	var outputData bytes.Buffer
	fileHandler, _ := NewHandler(file)
	fileHandler.CopyTo(&outputData)
	expected := []byte{0xff, 0x08}

	if bytes.Compare(outputData.Bytes(), expected) != 0 {
		t.Errorf("Expecting context \"FF08\", but got %s", &outputData)
	}
}
