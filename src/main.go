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

		printFile(filename)
	}
}

func printFile(filename string) {
	file, err := os.Open(filename)
	if err != nil {
		println("failed ot open file:" + filename)
	}
	defer file.Close()

	fileHandler, typeCheckError := compressedfile.NewHandler(file)
	if typeCheckError != nil {
		println("failed to read file: " + filename)
	}
	if fileHandler == nil {
		println("failed to read file: " + filename)
	}
	err = fileHandler.CopyTo(os.Stdout)
	if err != nil {
		println("failed to read file: " + filename)
	}
}
