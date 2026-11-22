package main

import (
	"os"
	"strconv"
)

func main() {
	println("arg length: " + strconv.Itoa(len(os.Args)))
}
