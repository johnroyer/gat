package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/johnroyer/gat/internal/compressedfile"
)

func main() {
	if len(os.Args) < 2 {
		print(`Usage:
    gat [FILE]...
`)
		os.Exit(1)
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
		println("failed to open file:" + filename)
		return err
	}
	defer file.Close()

	fileHandler, typeCheckError := compressedfile.NewHandler(file)
	if typeCheckError != nil {
		println("failed to read file: " + filename)
		return typeCheckError
	}
	if fileHandler == nil {
		println("failed to read file: " + filename)
		return errors.New("failed to detect file type")
	}

	err = fileHandler.CopyTo(os.Stdout)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to read file: %s", err.Error())
		return err
	}

	return nil
}
