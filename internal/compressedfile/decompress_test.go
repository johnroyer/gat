package compressedfile

import (
	"os"
	"testing"
)

func TestDetectingEmptyFile(t *testing.T) {
	file, err := os.Open("testdata/empty")
	if err != nil {
		t.Fatal(err)
	}

	handler, err := detectFileType(file)
	if err != nil {
		t.Fatal(err)
	}

	switch handler.(type) {
	case defaultFileReader:
		return
	default:
		t.Errorf("Expecting DefaultFileReader but got %T", handler)
	}
}

func TestFileTypeDetectorWithPlainText(t *testing.T) {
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

func TestFileTypeDetectorWithGzipHeaderOnly(t *testing.T) {
	file, err := os.Open("testdata/gzipHeaderOnly.bin")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()

	handler, err := detectFileType(file)
	if err != nil {
		t.Errorf("Error detecting file with only gzip header")
		return
	}

	switch handler.(type) {
	case defaultFileReader:
		return
	default:
		t.Errorf("Expecteing DefaultHandler but got %T", handler)
	}
}

func TestFileTypeDetectorWithGzipHeader(t *testing.T) {
	file, err := os.Open("testdata/gzipHeader.bin")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()

	// gzip decompressor will check compressed file here
	_, err = detectFileType(file)
	if err != nil {
		return
	} else {
		t.Errorf("gzip2Reader should got an error but nothing got")
	}
}

func TestFileTypeDetectorWithGzip(t *testing.T) {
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

func TestFileTypeDetectingWithBzip2HeaderOnly(t *testing.T) {
	file, err := os.Open("testdata/bzip2HeaderOnly.bin")
	if err != nil {
		t.Fatal(err)
	}

	handler, err := detectFileType(file)
	if err != nil {
		t.Error("Error detecing bzip2 header only file", err)
	}

	// file size is too small to be a bzip2 file
	switch handler.(type) {
	case defaultFileReader:
		return
	default:
		t.Errorf("Expecting DefaultFileReader but got %T", handler)
	}
}

func TestFileTypeDetectingWithBzip2Header(t *testing.T) {
	file, err := os.Open("testdata/bzip2Header.bin")
	if err != nil {
		t.Fatal(err)
	}

	// TODO: header match bzip2, but not a bzip2 compressed file
	handler, err := detectFileType(file)
	if err != nil {
		t.Error("Not bzip2 compressed file but detected as bzip2", err)
	}

	switch handler.(type) {
	case bzip2Reader:
		return
	default:
		t.Errorf("Expecting Bzip2Reader but got %T", handler)
	}
}

func TestFileTypeDetectingWithBzip2(t *testing.T) {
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

func TestFileTypeDetectingWithZstdHeaderOnly(t *testing.T) {
	file, err := os.Open("testdata/zstdHeaderOnly.bin")
	if err != nil {
		t.Fatal(err)
	}

	handler, err := detectFileType(file)
	if err != nil {
		t.Error("Error detecting zstd header only file: ", err)
	}

	// file is too small to be a zstd compressed file
	switch handler.(type) {
	case defaultFileReader:
		return
	default:
		t.Errorf("Expecting DefaultReader but got %T", handler)
	}
}

func TestFileTypeDetectingWithZstdHeader(t *testing.T) {
	file, err := os.Open("testdata/zstdHeader.bin")
	if err != nil {
		t.Fatal(err)
	}

	handler, err := detectFileType(file)
	if err != nil {
		t.Error("Error detecting file with zstd header: ", err)
	}

	// TODO: header matched, but not a zstd compressed file
	switch handler.(type) {
	case zstdReader:
		return
	default:
		t.Errorf("Expecting zstdReader but got %T", handler)
	}
}

func TestFileTypeDetectingWithZstd(t *testing.T) {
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
