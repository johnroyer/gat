package main

import (
	"gat/src/compressedfile"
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

		fileHandler, err := compressedfile.NewHandler(filename)
		if err != nil {
			println("failed to open or read file: " + filename)
			continue
		}
		fileHandler.CopyTo(os.Stdout)
	}
}
