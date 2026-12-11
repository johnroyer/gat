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

	hasFailed := false

	for i, filename := range os.Args {
		if i == 0 {
			continue
		}

		err := printFile(filename)
		if err != nil {
			hasFailed = true
		}
	}

	if hasFailed == true {
		os.Exit(1)
	}
}

func printFile(filename string) error {
	file, err := os.Open(filename)
	if err != nil {
		println("failed ot open file:" + filename)
		return err
	}
	defer file.Close()

	fileHandler, typeCheckError := compressedfile.NewHandler(file)
	if typeCheckError != nil {
		println("failed to read file: " + filename)
		return err
	}
	if fileHandler == nil {
		println("failed to read file: " + filename)
		return err
	}
	err = fileHandler.CopyTo(os.Stdout)
	if err != nil {
		println("failed to read file: " + filename)
		return err
	}

	return nil
}
