package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/johnroyer/gat/internal/compressedfile"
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
		fmt.Fprintf(os.Stderr, "failed to open file: %s\n", filename)
		return err
	}
	defer file.Close()

	fileHandler, typeCheckError := compressedfile.NewHandler(file)
	if typeCheckError != nil {
		println("failed to read file: " + filename)
		fmt.Fprintf(os.Stderr, "failed to read file: %s\n", filename)
		return typeCheckError
	}
	if fileHandler == nil {
		println("failed to read file: " + filename)
		fmt.Fprintf(os.Stderr, "failed to read file: %s\n", filename)
		return errors.New("failed to detect file type")
	}

	err = fileHandler.CopyTo(os.Stdout)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error occurs reading %s: %s\n", filename, err.Error())
		return err
	}

	return nil
}
