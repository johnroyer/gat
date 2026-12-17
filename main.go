package main

import (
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
			fmt.Fprintf(os.Stderr, "%s", err.Error())
		}
	}

	if hasFailed == true {
		os.Exit(1)
	}
}

func printFile(filename string) error {
	file, err := os.Open(filename)
	if err != nil {
		return fmt.Errorf("failed to open file: %s\n", filename)
	}
	defer file.Close()

	fileHandler, typeCheckError := compressedfile.NewHandler(file)
	if typeCheckError != nil {
		return fmt.Errorf("failed to read file: %s\n", filename)
	}
	if fileHandler == nil {
		return fmt.Errorf("failed to read file: %s\n", filename)

	}

	err = fileHandler.CopyTo(os.Stdout)
	if err != nil {
		return fmt.Errorf("error occurs reading %s: %s\n", filename, err.Error())
	}

	return nil
}
