package main

import (
	"flag"
	"fmt"
)

func main() {

	argumentos := flag.Args()

	fmt.Printf("%s", argumentos)
}
