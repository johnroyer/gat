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

	for _, filename := range os.Args {
		println(filename)
	}
}
