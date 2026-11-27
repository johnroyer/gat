package main

import (
	"bufio"
	"gat/src/reader"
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
		buffferReader := bufio.NewReader(file)

		println(reader.GetFileType(buffferReader))
	}
}
