package compressedfile

import (
	"bytes"
	"os"
	"testing"
)

func TestFileHeaderMatcher(t *testing.T) {
	header := make([]byte, 8)

	handler := defaultFileReader{
		compressedFile{
			header:          nil,
			minimumFileSize: 0,
		},
		nil,
	}

	if handler.matches(header) != true {
		t.Errorf("matches() on DefaultReader should always return true, but got false")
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
