package main

import (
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

		println(filename)
	}
}
