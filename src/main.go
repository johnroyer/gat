package main

import (
	"bufio"
	"gat/src/reader"
	"io"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		print(`Uage:
    gat [FILE]...
`)
	}

	for i, filename := range os.Args {
		if i == 0 {
			continue
		}

		file, err := os.Open(filename)
		if err != nil {
			continue
		}
		defer file.Close()
		bufferReader := bufio.NewReader(file)

		fileType, err := reader.GetFileType(bufferReader)
		if err != nil {
			continue
		}

		switch fileType {
		case "gzip":
			_ = reader.ReadGz(bufferReader, os.Stdout)
		default:
			_, _ = io.Copy(os.Stdout, bufferReader)
		}
	}
}
