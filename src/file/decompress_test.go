package file

import "testing"

func TestFileTypeDetecterWithPlainText(t *testing.T) {
	targetFile := "testdata/plain.txt"

	fileHandler, err := detectFileType(targetFile)
	if err != nil {
		t.Errorf("Error detecting plain text: %v", err)
	}

	switch fileHandler.(type) {
	case DefaultFileReader:
		return
	default:
		t.Errorf("Expecting DefaultFileReader but got %T", fileHandler)
	}
}
